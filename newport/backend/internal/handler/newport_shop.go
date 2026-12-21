package handler

import (
	errs "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/shop"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func shopResponse(c *gin.Context, data any, err error) {
	c.Header("Cache-Control", "private, no-store")
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, data)
}

func (h *PaymentHandler) RegisterShop(user, admin *gin.RouterGroup) {
	user.GET("/shop/products", h.products(false))
	user.GET("/shop/orders", h.sales(false))
	user.POST("/shop/orders/:id/reveal", h.reveal)
	admin.GET("/shop/products", h.products(true))
	admin.GET("/shop/orders", h.sales(true))
	admin.POST("/shop/products", h.saveProduct)
	admin.POST("/shop/stock", h.importStock)
}

func (h *PaymentHandler) products(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := h.paymentService.Shop().Products(c.Request.Context(), admin)
		shopResponse(c, data, err)
	}
}

func (h *PaymentHandler) sales(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		sub, ok := requireAuth(c)
		if !ok {
			return
		}
		before, _ := strconv.ParseInt(c.Query("before"), 10, 64)
		data, err := h.paymentService.Shop().Sales(c.Request.Context(), sub.UserID, admin, before)
		shopResponse(c, data, err)
	}
}

func (h *PaymentHandler) saveProduct(c *gin.Context) {
	var p shop.Product
	if c.ShouldBindJSON(&p) != nil {
		response.ErrorFrom(c, errs.BadRequest("SHOP_PRODUCT", "商品信息不正确"))
		return
	}
	n, err := h.paymentService.Shop().Save(c.Request.Context(), p)
	shopResponse(c, gin.H{"id": n}, err)
}

func (h *PaymentHandler) importStock(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	var body struct {
		ID    int64    `json:"id"`
		Items []string `json:"items"`
	}
	if c.ShouldBindJSON(&body) != nil {
		response.ErrorFrom(c, errs.BadRequest("SHOP_BATCH", "请检查导入内容，大小不能超过 1 MB"))
		return
	}
	n, err := h.paymentService.Shop().Import(c.Request.Context(), body.ID, body.Items)
	shopResponse(c, gin.H{"added": n}, err)
}

func (h *PaymentHandler) reveal(c *gin.Context) {
	sub, ok := requireAuth(c)
	if !ok {
		return
	}
	oid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	value, err := h.paymentService.Shop().Reveal(c.Request.Context(), sub.UserID, oid)
	shopResponse(c, gin.H{"content": value}, err)
}
