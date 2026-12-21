package service

import (
	"context"
	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/shop"
	"time"
)

const shopOrder = shop.OrderType

func (s *PaymentService) Shop() shop.Store {
	return shop.Store{DB: s.entClient, Key: s.configService.encryptionKey}
}

// Shop checkouts use the existing plan_id field for the product reference
// during WeChat OAuth. No subscription plan is attached to the order.
func (s *PaymentService) reserveShop(ctx context.Context, db *ent.Client, order *ent.PaymentOrder, req CreateOrderRequest, sel *payment.InstanceSelection) error {
	store := s.Shop()
	store.DB = db
	currency := payment.DefaultPaymentCurrency
	if sel != nil {
		currency = paymentProviderConfigCurrency(sel.ProviderKey, sel.Config)
	}
	return store.Reserve(ctx, order.ID, req.PlanID, req.Amount, currency)
}

func (s *PaymentService) deliverShop(ctx context.Context, oid int64) error {
	delivered, err := s.Shop().Deliver(ctx, oid)
	if err != nil {
		// Preserve paid_at for the normal admin RetryFulfillment action.
		n, _ := s.entClient.PaymentOrder.Update().Where(paymentorder.IDEQ(oid), paymentorder.StatusEQ(OrderStatusPaid), paymentorder.PaidAtNotNil()).SetStatus(OrderStatusFailed).SetFailedAt(time.Now()).SetFailedReason("商品交付失败，请核查库存并重试").Save(ctx)
		if n > 0 {
			s.writeAuditLog(ctx, oid, "FULFILLMENT_FAILED", "system", map[string]any{"type": shopOrder})
		}
		return err
	}
	if delivered {
		s.writeAuditLog(ctx, oid, "SHOP_DELIVERED", "system", map[string]any{"type": shopOrder})
	}
	return nil
}
