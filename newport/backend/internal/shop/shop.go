// Package shop stores merchandise independently of the gateway's upstream accounts.
package shop

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	sql "entgo.io/ent/dialect/sql"
	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	errs "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const OrderType = "shop"

type Store struct {
	DB  *ent.Client
	Key []byte
}

type Product struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Currency    string `json:"currency"`
	Cents       int64  `json:"cents"`
	Active      bool   `json:"active"`
	Stock       int64  `json:"stock"`
}

type Sale struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Currency  string    `json:"currency"`
	Cents     int64     `json:"cents"`
	Number    string    `json:"number"`
	Status    string    `json:"status"`
	Created   time.Time `json:"created"`
	Delivered bool      `json:"delivered"`
	Paid      bool      `json:"paid"`
}

var (
	unavailable = errs.Conflict("SHOP_UNAVAILABLE", "商品已下架、价格变更或库存不足，请刷新商城")
	missing     = errs.NotFound("SHOP_NOT_FOUND", "未找到对应的商品或交付记录")
	keyError    = errs.InternalServer("SHOP_KEY", "库存加密密钥不可用，请联系管理员")
)

// Query through the supplied Ent client, including when it belongs to the
// payment transaction. Never include stock contents in returned errors.
func query(ctx context.Context, db *ent.Client, stmt string, args []any, scan func(*sql.Rows) error) error {
	var rows sql.Rows
	if err := db.Driver().Query(ctx, stmt, args, &rows); err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := scan(&rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

func id(ctx context.Context, db *ent.Client, stmt string, args ...any) (int64, error) {
	var n int64
	err := query(ctx, db, stmt, args, func(r *sql.Rows) error { return r.Scan(&n) })
	return n, err
}

// A cancelled or expired reservation is reusable. Paid and delivered items
// remain locked, including after a refund. Late payments must re-acquire stock.
const free = `(s.order_id IS NULL OR EXISTS (
 SELECT 1 FROM payment_orders old WHERE old.id=s.order_id
 AND old.paid_at IS NULL AND old.status IN ('EXPIRED','CANCELLED','FAILED')))`

func (s Store) Products(ctx context.Context, admin bool) ([]Product, error) {
	out := []Product{}
	err := query(ctx, s.DB, `SELECT p.id,p.name,p.description,p.currency,p.cents,p.active,
 (SELECT count(*) FROM orbital_stock s WHERE s.product_id=p.id AND `+free+`)
 FROM orbital_products p WHERE p.active OR $1 ORDER BY p.id DESC`, []any{admin}, func(r *sql.Rows) error {
		var p Product
		if err := r.Scan(&p.ID, &p.Name, &p.Description, &p.Currency, &p.Cents, &p.Active, &p.Stock); err != nil {
			return err
		}
		out = append(out, p)
		return nil
	})
	return out, err
}

func (s Store) Save(ctx context.Context, p Product) (int64, error) {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" || len([]rune(p.Name)) > 100 || len([]rune(p.Description)) > 1500 || p.Cents < 1 || p.Cents > 100000000 || (p.Currency != "CNY" && p.Currency != "USD") {
		return 0, errs.BadRequest("SHOP_PRODUCT", "请检查商品名称、说明和价格")
	}
	if p.ID == 0 {
		return id(ctx, s.DB, `INSERT INTO orbital_products(name,description,currency,cents,active) VALUES ($1,$2,$3,$4,$5) RETURNING id`, p.Name, p.Description, p.Currency, p.Cents, p.Active)
	}
	n, err := id(ctx, s.DB, `UPDATE orbital_products SET name=$1,description=$2,currency=$3,cents=$4,active=$5 WHERE id=$6 RETURNING id`, p.Name, p.Description, p.Currency, p.Cents, p.Active, p.ID)
	if err == nil && n == 0 {
		return 0, missing
	}
	return n, err
}

func (s Store) derive(label string) []byte {
	h := hmac.New(sha256.New, s.Key)
	// Persistent domain separator. Changing this would orphan existing encrypted stock.
	h.Write([]byte("orbital/shop/v1/" + label))
	return h.Sum(nil)
}

func (s Store) Import(ctx context.Context, pid int64, items []string) (int, error) {
	if len(s.Key) != 32 {
		return 0, keyError
	}
	if len(items) < 1 || len(items) > 200 {
		return 0, errs.BadRequest("SHOP_BATCH", "每批限 1 到 200 条")
	}
	tx, err := s.DB.Tx(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	n, err := id(ctx, tx.Client(), "SELECT id FROM orbital_products WHERE id=$1 FOR KEY SHARE", pid)
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, missing
	}
	added := 0
	for _, v := range items {
		v = strings.TrimSpace(v)
		if v == "" || len(v) > 4096 || strings.ContainsAny(v, "\n\r") {
			return 0, errs.BadRequest("SHOP_ITEM", "每条发货内容限一行，最长 4096 字节")
		}
		mac := hmac.New(sha256.New, s.derive("fingerprint"))
		mac.Write([]byte(v))
		encrypted, err := payment.Encrypt(v, s.derive("stock"))
		if err != nil {
			return 0, keyError
		}
		n, err = id(ctx, tx.Client(), `INSERT INTO orbital_stock(product_id,fingerprint,encrypted) VALUES ($1,$2,$3)
 ON CONFLICT(fingerprint) DO NOTHING RETURNING id`, pid, hex.EncodeToString(mac.Sum(nil)), encrypted)
		if err != nil {
			return 0, err
		}
		if n != 0 {
			added++
		}
	}
	return added, tx.Commit()
}

func (s Store) Sales(ctx context.Context, uid int64, admin bool, before int64) ([]Sale, error) {
	out := []Sale{}
	err := query(ctx, s.DB, `SELECT o.id,a.name,a.currency,a.cents,o.out_trade_no,o.status,o.created_at,
 a.delivered_at IS NOT NULL,o.paid_at IS NOT NULL FROM orbital_sales a JOIN payment_orders o ON o.id=a.order_id
 WHERE (o.user_id=$1 OR $2) AND ($3::bigint=0 OR o.id<$3) ORDER BY o.id DESC LIMIT 30`, []any{uid, admin, before}, func(r *sql.Rows) error {
		var a Sale
		if err := r.Scan(&a.ID, &a.Name, &a.Currency, &a.Cents, &a.Number, &a.Status, &a.Created, &a.Delivered, &a.Paid); err != nil {
			return err
		}
		out = append(out, a)
		return nil
	})
	return out, err
}

func (s Store) Reveal(ctx context.Context, uid, oid int64) (string, error) {
	var encrypted string
	err := query(ctx, s.DB, `SELECT s.encrypted FROM orbital_stock s JOIN orbital_sales a ON a.order_id=s.order_id
 JOIN payment_orders o ON o.id=a.order_id WHERE o.user_id=$1 AND o.id=$2 AND o.order_type='shop'
 AND o.status='COMPLETED' AND o.paid_at IS NOT NULL AND a.delivered_at IS NOT NULL`, []any{uid, oid}, func(r *sql.Rows) error { return r.Scan(&encrypted) })
	if err != nil {
		return "", err
	}
	if encrypted == "" {
		return "", missing
	}
	return s.decrypt(encrypted)
}

func (s Store) decrypt(encrypted string) (string, error) {
	if len(s.Key) != 32 {
		return "", keyError
	}
	plain, err := payment.Decrypt(encrypted, s.derive("stock"))
	if err != nil || plain == "" {
		return "", keyError
	}
	return plain, nil
}

// Reserve runs inside createOrderInTx. The client amount is only a quote,
// which must match the locked product's integer price and provider currency.
func (s Store) Reserve(ctx context.Context, oid, pid int64, amount float64, currency string) error {
	var p Product
	err := query(ctx, s.DB, `SELECT name,cents,currency FROM orbital_products WHERE id=$1 AND active FOR SHARE`, []any{pid}, func(r *sql.Rows) error { return r.Scan(&p.Name, &p.Cents, &p.Currency) })
	if err != nil {
		return err
	}
	if p.Cents < 1 || amount != float64(p.Cents)/100 || currency != p.Currency {
		return unavailable
	}
	_, err = id(ctx, s.DB, `INSERT INTO orbital_sales(order_id,product_id,name,currency,cents) VALUES ($1,$2,$3,$4,$5) RETURNING order_id`, oid, pid, p.Name, p.Currency, p.Cents)
	if err != nil {
		return err
	}
	return s.allocate(ctx, oid, pid)
}

func (s Store) allocate(ctx context.Context, oid, pid int64) error {
	var encrypted string
	err := query(ctx, s.DB, `WITH item AS (
 SELECT s.id FROM orbital_stock s WHERE s.product_id=$1 AND (s.order_id=$2 OR `+free+`)
 ORDER BY (s.order_id=$2) DESC NULLS LAST,s.id LIMIT 1 FOR UPDATE OF s SKIP LOCKED)
 UPDATE orbital_stock s SET order_id=$2 FROM item WHERE s.id=item.id RETURNING s.encrypted`, []any{pid, oid}, func(r *sql.Rows) error { return r.Scan(&encrypted) })
	if err != nil {
		return err
	}
	if encrypted == "" {
		return unavailable
	}
	_, err = s.decrypt(encrypted)
	return err
}

// Locking the payment row serializes gateway retries, administrator retries
// and refunds. Completion and ownership are committed together.
func (s Store) Deliver(ctx context.Context, oid int64) (bool, error) {
	tx, err := s.DB.Tx(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	db := tx.Client()
	pid, err := id(ctx, db, `SELECT a.product_id FROM payment_orders o JOIN orbital_sales a ON a.order_id=o.id
 WHERE o.id=$1 AND o.order_type='shop' AND o.status IN ('PAID','FAILED','RECHARGING') AND o.paid_at IS NOT NULL
 AND a.delivered_at IS NULL FOR UPDATE OF o`, oid)
	if err != nil || pid == 0 {
		return false, err
	}
	if err = s.copyWithDB(db).allocate(ctx, oid, pid); err != nil {
		return false, err
	}
	_, err = id(ctx, db, `WITH done AS (UPDATE orbital_sales SET delivered_at=now() WHERE order_id=$1 RETURNING order_id)
 UPDATE payment_orders SET status='COMPLETED',completed_at=now(),updated_at=now(),failed_at=NULL,failed_reason=NULL
 WHERE id IN (SELECT order_id FROM done) RETURNING id`, oid)
	if err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func (s Store) copyWithDB(db *ent.Client) Store { s.DB = db; return s }
