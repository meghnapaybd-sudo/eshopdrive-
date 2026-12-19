package ecomdrive_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"app/ecomdrive"
)

func mockClient() (*ecomdrive.Client, *ecomdrive.Mock) {
	mock := ecomdrive.NewMock()
	c := ecomdrive.New("http://mock.local/api/external", "mock-key", "mock-business")
	c.HTTP = &http.Client{Transport: mock.Transport()}
	c.Sleep = func(time.Duration) {}
	return c, mock
}

func TestProductsCRUDAndStock(t *testing.T) {
	c, _ := mockClient()
	ctx := context.Background()

	list, err := c.ListProducts(ctx, ecomdrive.ListProductsParams{Limit: 10})
	if err != nil || list.Pagination.Total < 4 {
		t.Fatalf("list: %v total=%d", err, list.Pagination.Total)
	}
	if _, err := c.CreateProduct(ctx, ecomdrive.CreateProductInput{
		SKU: "NEW-001", Name: "New Item", Price: 100, StockQty: 5}); err != nil {
		t.Fatalf("create: %v", err)
	}
	// Duplicate SKU → flat error shape.
	_, err = c.CreateProduct(ctx, ecomdrive.CreateProductInput{SKU: "NEW-001", Name: "Dup", Price: 1})
	var apiErr *ecomdrive.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "DUPLICATE_SKU" || apiErr.Status != 409 {
		t.Fatalf("duplicate: %v", err)
	}
	price := 150.0
	upd, err := c.UpdateProducts(ctx, []ecomdrive.ProductUpdate{{SKU: "NEW-001", Price: &price}, {SKU: "NOPE", Price: &price}})
	if err != nil || upd.Updated != 1 || upd.Skipped != 1 {
		t.Fatalf("update: %v %+v", err, upd)
	}
	stock, err := c.SyncStock(ctx, []ecomdrive.StockLevel{{SKU: "NEW-001", Quantity: 42}})
	if err != nil || stock.Updated != 1 {
		t.Fatalf("stock: %v %+v", err, stock)
	}
	p, err := c.GetProduct(ctx, "NEW-001")
	if err != nil || p.Price != 150 || p.StockQty != 42 {
		t.Fatalf("get: %v %+v", err, p)
	}
}

func TestOrdersAndIdempotency(t *testing.T) {
	c, _ := mockClient()
	ctx := context.Background()
	in := ecomdrive.DirectOrderInput{
		Customer: ecomdrive.Customer{Name: "Demo", Phone: "01712345678", Address: "Dhaka"},
		Products: []ecomdrive.OrderItem{{SKU: "SHIRT-001", Quantity: 1}},
		Delivery: ecomdrive.Delivery{MethodID: "dm-steadfast", Charge: 60},
	}
	first, err := c.CreateOrder(ctx, in, "test-key-12345678")
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	second, err := c.CreateOrder(ctx, in, "test-key-12345678")
	if err != nil {
		t.Fatalf("replay order: %v", err)
	}
	if !second.IdempotentReplay || string(first.Data) != string(second.Data) {
		t.Fatalf("expected idempotent replay, got replay=%v", second.IdempotentReplay)
	}
	// Web + incomplete orders.
	charge := 60.0
	if _, err := c.CreateWebOrder(ctx, ecomdrive.WebOrderInput{
		Customer: ecomdrive.Customer{Phone: "01712345678"}, DeliveryCharge: &charge}, "web-key-12345678"); err != nil {
		t.Fatalf("web order: %v", err)
	}
	if _, err := c.CreateIncompleteOrder(ctx, ecomdrive.IncompleteOrderInput{
		Customer: ecomdrive.Customer{Phone: "01712345678"},
		Products: []ecomdrive.OrderItem{{SKU: "SHIRT-001", Quantity: 1}}}, "inc-key-12345678"); err != nil {
		t.Fatalf("incomplete order: %v", err)
	}
	// Insufficient stock → nested error-object shape with sku.
	in.Products = []ecomdrive.OrderItem{{SKU: "SHIRT-001", Quantity: 99999}}
	_, err = c.CreateOrder(ctx, in, "")
	var apiErr *ecomdrive.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "INSUFFICIENT_STOCK" || apiErr.SKU != "SHIRT-001" {
		t.Fatalf("stock error shape: %v", err)
	}
}

func TestTrackingKPIAndLocations(t *testing.T) {
	c, _ := mockClient()
	ctx := context.Background()
	raw, err := c.TrackOrder(ctx, "INV-DEMO-001", "01712345678")
	if err != nil || !strings.Contains(string(raw), "SteadFast") {
		t.Fatalf("tracking: %v %s", err, raw)
	}
	if _, err := c.JourneyLookup(ctx, map[string]string{"ecomInvoiceNumber": "INV-DEMO-001"}, []string{"customer", "items"}); err != nil {
		t.Fatalf("journey: %v", err)
	}
	if _, err := c.CustomerLatest(ctx, "01712345678", 5); err != nil {
		t.Fatalf("customer: %v", err)
	}
	if _, err := c.OrderChanges(ctx, "", nil); err != nil {
		t.Fatalf("changes: %v", err)
	}
	kpi, err := c.KPISummary(ctx, "2026-12-01", "2026-12-19")
	if err != nil || kpi.TotalOrders == 0 {
		t.Fatalf("kpi: %v %+v", err, kpi)
	}
	if _, err := c.RevenueKPI(ctx, "2026-12-01", "2026-12-19"); err != nil {
		t.Fatalf("revenue: %v", err)
	}
	methods, err := c.DeliveryMethods(ctx)
	if err != nil || len(methods) < 5 {
		t.Fatalf("methods: %v", err)
	}
	if _, err := c.OrderSources(ctx); err != nil {
		t.Fatalf("sources: %v", err)
	}
	for name, fn := range map[string]func() error{
		"pathao cities":   func() error { _, e := c.PathaoCities(ctx); return e },
		"pathao zones":    func() error { _, e := c.PathaoZones(ctx, "1"); return e },
		"pathao areas":    func() error { _, e := c.PathaoAreas(ctx, "10"); return e },
		"redx districts":  func() error { _, e := c.RedxDistricts(ctx); return e },
		"redx areas":      func() error { _, e := c.RedxAreas(ctx, "Dhaka", "dm-redx"); return e },
		"carrybee cities": func() error { _, e := c.CarrybeeCities(ctx, "dm-carrybee"); return e },
		"carrybee zones":  func() error { _, e := c.CarrybeeZones(ctx, "1", "dm-carrybee"); return e },
		"carrybee areas":  func() error { _, e := c.CarrybeeAreas(ctx, "1", "10", "dm-carrybee"); return e },
		"paperfly dist":   func() error { _, e := c.PaperflyDistricts(ctx); return e },
		"paperfly thanas": func() error { _, e := c.PaperflyThanas(ctx, "Dhaka"); return e },
	} {
		if err := fn(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

func TestOTPAndAutocall(t *testing.T) {
	c, _ := mockClient()
	ctx := context.Background()
	res, err := c.SendOTP(ctx, "01712345678", "(Shop) Your OTP code is 123456")
	if err != nil || !res.Sent || res.PhoneMasked != "017****5678" {
		t.Fatalf("otp: %v %+v", err, res)
	}
	if _, err := c.VerifyWooOrder(ctx, "int-1", map[string]any{"externalOrderId": "1001"}); err != nil {
		t.Fatalf("verify: %v", err)
	}
}

func TestRetryOn429(t *testing.T) {
	c, mock := mockClient()
	mock.FailNext = 2
	if _, err := c.ListProducts(context.Background(), ecomdrive.ListProductsParams{}); err != nil {
		t.Fatalf("expected success after retries: %v", err)
	}
	mock.FailNext = 10
	_, err := c.ListProducts(context.Background(), ecomdrive.ListProductsParams{})
	var apiErr *ecomdrive.APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 429 {
		t.Fatalf("expected 429 after retries exhausted: %v", err)
	}
}

func TestAuthHeadersRequired(t *testing.T) {
	mock := ecomdrive.NewMock()
	c := ecomdrive.New("http://mock.local/api/external", "", "")
	c.HTTP = &http.Client{Transport: mock.Transport()}
	c.Sleep = func(time.Duration) {}
	_, err := c.ListProducts(context.Background(), ecomdrive.ListProductsParams{})
	var apiErr *ecomdrive.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "INVALID_API_KEY" {
		t.Fatalf("expected INVALID_API_KEY: %v", err)
	}
}
