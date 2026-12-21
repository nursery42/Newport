package service

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/shop"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

// Run only in the throwaway Compose network created by scripts/check-fresh.py.
func TestOrbitalShopFlow(t *testing.T) {
	password := os.Getenv("ORBITAL_TEST_DB_PASSWORD")
	if password == "" {
		t.Skip("requires disposable database")
	}
	db, err := ent.Open("postgres", "postgres://sub2api:"+password+"@postgres:5432/sub2api?sslmode=disable")
	require.NoError(t, err)
	defer db.Close()
	ctx := context.Background()
	s := &PaymentService{entClient: db, configService: &PaymentConfigService{entClient: db, encryptionKey: make([]byte, 32)}, registry: payment.NewRegistry()}
	store := s.Shop()
	p := shop.Product{Name: "Test item", Currency: "CNY", Cents: 1250, Active: true}
	p.ID, err = store.Save(ctx, p)
	require.NoError(t, err)
	n, err := store.Import(ctx, p.ID, []string{"demo-a", "demo-a"})
	require.NoError(t, err)
	require.Equal(t, 1, n)
	buy := func(amount float64) (*ent.PaymentOrder, error) {
		req := CreateOrderRequest{UserID: 1, OrderType: shopOrder, PlanID: p.ID, Amount: amount, PaymentType: "alipay", ClientIP: "127.0.0.1", SrcHost: "localhost"}
		return s.createOrderInTx(ctx, req, &User{Email: "test@example.com", Username: "test"}, nil, &PaymentConfig{MaxPendingOrders: 20}, amount, amount, 0, amount, 0, nil)
	}
	_, err = buy(0.01)
	require.Error(t, err)
	var wg sync.WaitGroup
	winners := make(chan *ent.PaymentOrder, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if o, e := buy(12.50); e == nil {
				winners <- o
			} else {
				t.Log(e)
			}
		}()
	}
	wg.Wait()
	require.Len(t, winners, 1)
	first := <-winners
	_, err = store.Reveal(ctx, 1, first.ID)
	require.Error(t, err)
	_, err = db.PaymentOrder.UpdateOneID(first.ID).SetStatus(OrderStatusExpired).Save(ctx)
	require.NoError(t, err)
	next, err := buy(12.50)
	require.NoError(t, err)
	notify := func(o *ent.PaymentOrder, amount float64) error {
		return s.HandlePaymentNotification(ctx, &payment.PaymentNotification{OrderID: o.OutTradeNo, TradeNo: "test-" + o.OutTradeNo, Amount: amount, Status: payment.NotificationStatusSuccess}, "alipay")
	}
	require.Error(t, notify(next, 12.49))
	require.NoError(t, notify(next, 12.50))
	require.NoError(t, notify(next, 12.50))
	_, err = store.Reveal(ctx, 2, next.ID)
	require.Error(t, err)
	value, err := store.Reveal(ctx, 1, next.ID)
	require.NoError(t, err)
	require.Equal(t, "demo-a", value)
	require.Error(t, notify(first, 12.50))
	_, err = store.Import(ctx, p.ID, []string{"demo-b"})
	require.NoError(t, err)
	require.NoError(t, s.RetryFulfillment(ctx, first.ID))
	value, err = store.Reveal(ctx, 1, first.ID)
	require.NoError(t, err)
	require.Equal(t, "demo-b", value)
	sales, err := store.Sales(ctx, 1, false, 0)
	require.NoError(t, err)
	require.Len(t, sales, 2)
	products, err := store.Products(ctx, false)
	require.NoError(t, err)
	require.Zero(t, products[0].Stock)
	_, err = db.PaymentOrder.UpdateOneID(first.ID).SetStatus(OrderStatusRefunded).Save(ctx)
	require.NoError(t, err)
	_, err = store.Reveal(ctx, 1, first.ID)
	require.Error(t, err)
}
