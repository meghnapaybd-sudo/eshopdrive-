package ecomdrive

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Mock is an in-process fake of the EcomDrive External API with demo data.
// It implements every documented endpoint under /api/external so the whole
// app is testable without a real API key — no network, no real orders/SMS.
type Mock struct {
	mu         sync.Mutex
	products   map[string]*Product
	orders     []mockOrder
	changes    []map[string]any
	idempotent map[string]mockSaved
	seq        int
	// FailNext, when >0, makes the next N requests return 429 (retry tests).
	FailNext int
}

type mockOrder struct {
	Invoice string
	Phone   string
	Name    string
	Status  string
	Total   float64
	Kind    string // web|direct|incomplete
	Items   []OrderItem
	Created time.Time
}

type mockSaved struct {
	Status int
	Body   []byte
}

func NewMock() *Mock {
	m := &Mock{
		products:   map[string]*Product{},
		idempotent: map[string]mockSaved{},
	}
	seed := []Product{
		{SKU: "SHIRT-001", Name: "Cotton T-Shirt", Price: 850, CostPrice: 500, StockQty: 120, IsActive: true, ManageStock: true, Weight: 250},
		{SKU: "MUG-BLUE", Name: "Ceramic Mug (Blue)", Price: 450, CostPrice: 260, StockQty: 64, IsActive: true, ManageStock: true, Weight: 350},
		{SKU: "SHOE-42", Name: "Running Shoe 42", Price: 2450, CostPrice: 1600, StockQty: 18, IsActive: true, ManageStock: true, Weight: 800},
		{SKU: "GIFT-BOX-01", Name: "Gift Box Combo", Price: 1290, CostPrice: 760, StockQty: 30, IsActive: true, ManageStock: true, Weight: 600},
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for i := range seed {
		seed[i].CreatedAt = now
		seed[i].UpdatedAt = now
		p := seed[i]
		m.products[p.SKU] = &p
	}
	m.orders = append(m.orders, mockOrder{
		Invoice: "INV-DEMO-001", Phone: "01712345678", Name: "Demo Customer",
		Status: "Shipped", Total: 910, Kind: "direct",
		Items:   []OrderItem{{SKU: "SHIRT-001", Name: "Cotton T-Shirt", Quantity: 1}},
		Created: time.Now().Add(-26 * time.Hour),
	})
	m.addChange("order.status_changed", "INV-DEMO-001", "Shipped")
	return m
}

// Transport dispatches client requests straight to the mock handler.
func (m *Mock) Transport() http.RoundTripper { return mockTransport{m} }

type mockTransport struct{ m *Mock }

func (t mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := &mockRecorder{header: http.Header{}, status: 200}
	t.m.ServeHTTP(rec, req)
	return &http.Response{
		StatusCode: rec.status,
		Header:     rec.header,
		Body:       &mockBody{strings.NewReader(rec.body.String())},
		Request:    req,
	}, nil
}

type mockBody struct{ *strings.Reader }

func (*mockBody) Close() error { return nil }

type mockRecorder struct {
	header http.Header
	status int
	body   strings.Builder
}

func (r *mockRecorder) Header() http.Header         { return r.header }
func (r *mockRecorder) WriteHeader(status int)      { r.status = status }
func (r *mockRecorder) Write(b []byte) (int, error) { return r.body.Write(b) }

func (m *Mock) addChange(event, invoice, status string) {
	m.changes = append(m.changes, map[string]any{
		"event":      event,
		"occurredAt": time.Now().UTC().Format(time.RFC3339),
		"order":      map[string]any{"ecomInvoiceNumber": invoice, "apiSite": nil},
		"change":     map[string]any{"statusCode": status},
	})
}

func ok(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": true, "data": data, "timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

func fail(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": false, "error": msg, "code": code, "timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

func (m *Mock) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.FailNext > 0 {
		m.FailNext--
		w.Header().Set("Retry-After", "0")
		fail(w, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "Too many requests (mock)")
		return
	}
	if r.Header.Get("X-API-Key") == "" {
		fail(w, http.StatusUnauthorized, "INVALID_API_KEY", "Missing X-API-Key")
		return
	}
	if r.URL.Query().Get("businessId") == "" {
		fail(w, http.StatusBadRequest, "INVALID_PARAMETERS", "businessId is required")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/external")
	var body map[string]any
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	if body == nil {
		body = map[string]any{}
	}

	// Idempotency replay for order creation.
	idemKey := r.Header.Get("X-Idempotency-Key")
	if idemKey != "" && r.Method == http.MethodPost {
		if saved, seen := m.idempotent[path+":"+idemKey]; seen {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Idempotent-Replayed", "true")
			w.WriteHeader(saved.Status)
			_, _ = w.Write(saved.Body)
			return
		}
	}
	respond := func(status int, data any) {
		if idemKey != "" && r.Method == http.MethodPost {
			rec := &mockRecorder{header: http.Header{}, status: status}
			ok(rec, status, data)
			m.idempotent[path+":"+idemKey] = mockSaved{Status: status, Body: []byte(rec.body.String())}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(rec.body.String()))
			return
		}
		ok(w, status, data)
	}

	switch {
	case path == "/products" && r.Method == http.MethodGet:
		m.listProducts(w, r)
	case path == "/products" && r.Method == http.MethodPost:
		m.createProduct(w, body)
	case strings.HasPrefix(path, "/products/") && r.Method == http.MethodGet:
		sku := strings.TrimPrefix(path, "/products/")
		if p, found := m.products[sku]; found {
			ok(w, 200, p)
		} else {
			fail(w, 404, "PRODUCT_NOT_FOUND", "Product not found")
		}
	case path == "/products" && r.Method == http.MethodPatch:
		m.updateProducts(w, body)
	case path == "/products/stock" && r.Method == http.MethodPost:
		m.syncStock(w, body)
	case path == "/web-orders" && r.Method == http.MethodPost:
		m.createOrder(w, body, "web", respond)
	case path == "/incomplete-orders" && r.Method == http.MethodPost:
		m.createOrder(w, body, "incomplete", respond)
	case path == "/orders" && r.Method == http.MethodPost:
		m.createOrder(w, body, "direct", respond)
	case path == "/delivery-methods":
		ok(w, 200, map[string]any{"deliveryMethods": []DeliveryMethod{
			{ID: "dm-steadfast", Name: "Steadfast", Type: "STEADFAST", RequiresLocationData: false, IsDefault: true},
			{ID: "dm-pathao", Name: "Pathao", Type: "PATHAO", RequiresLocationData: true},
			{ID: "dm-redx", Name: "RedX", Type: "REDX", RequiresLocationData: true},
			{ID: "dm-carrybee", Name: "Carrybee", Type: "CARRYBEE", RequiresLocationData: true},
			{ID: "dm-paperfly", Name: "Paperfly", Type: "PAPERFLY", RequiresLocationData: true},
		}})
	case path == "/order-sources":
		ok(w, 200, map[string]any{"sources": []OrderSource{
			{Value: "DIRECT", Label: "Direct"}, {Value: "WEB", Label: "Web"},
			{Value: "FB", Label: "Facebook"}, {Value: "INSTAGRAM", Label: "Instagram"},
			{Value: "TIKTOK", Label: "TikTok"}, {Value: "WHATSAPP", Label: "WhatsApp"},
			{Value: "FBMESSEGER", Label: "Facebook Messenger"},
		}})
	case path == "/orders/tracking":
		m.tracking(w, r)
	case path == "/v1/web-orders/tracking":
		m.journey(w, r)
	case path == "/v1/orders/customer-latest":
		m.customerLatest(w, r)
	case path == "/v1/orders/changes":
		ok(w, 200, map[string]any{
			"changes": m.changes, "nextCursor": nil, "hasMore": false,
			"effectiveSince": r.URL.Query().Get("since"), "historyTruncated": false,
		})
	case path == "/v1/kpis/revenue":
		ok(w, 200, RevenueKPI{Key: "revenue", Value: 128450, Currency: "BDT",
			StartDate: r.URL.Query().Get("startDate"), EndDate: r.URL.Query().Get("endDate"),
			Timezone: "Asia/Dhaka", CalculatedAt: time.Now().UTC().Format(time.RFC3339)})
	case path == "/v1/kpis/summary":
		ok(w, 200, KPISummary{TotalOrders: 142, Revenue: 128450, EstimatedProfit: 31200,
			Currency: "BDT", StartDate: r.URL.Query().Get("startDate"),
			EndDate: r.URL.Query().Get("endDate"), Timezone: "Asia/Dhaka",
			CalculatedAt: time.Now().UTC().Format(time.RFC3339)})
	case path == "/v1/sitedrive/otp/send" && r.Method == http.MethodPost:
		phone, _ := body["phone"].(string)
		msg, _ := body["message"].(string)
		if len(phone) != 11 || msg == "" || len(msg) > 320 {
			fail(w, 400, "INVALID_INPUT", "phone (11 digit) and message (1-320 chars) required")
			return
		}
		ok(w, 200, OTPResult{Sent: true, PhoneMasked: phone[:3] + "****" + phone[7:], SMSCount: 1})
	case strings.HasPrefix(path, "/v1/woocommerce/integrations/") && strings.HasSuffix(path, "/orders/verify"):
		m.seq++
		ok(w, 200, map[string]any{
			"verificationRequestId": fmt.Sprintf("vr-mock-%d", m.seq),
			"externalOrderId":       body["externalOrderId"],
			"webOrderId":            9000 + m.seq,
			"verificationStatus":    "CALL_QUEUED", "autoCallState": "QUEUED",
			"status": "accepted", "createdAt": time.Now().UTC().Format(time.RFC3339),
		})
	case strings.HasPrefix(path, "/pathao/"), strings.HasPrefix(path, "/redx/"),
		strings.HasPrefix(path, "/carrybee/"), strings.HasPrefix(path, "/paperfly/"):
		m.locations(w, path, r)
	default:
		fail(w, 404, "NOT_FOUND", "Unknown mock endpoint: "+r.Method+" "+path)
	}
}

func (m *Mock) listProducts(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 100
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	all := make([]Product, 0, len(m.products))
	for _, p := range m.products {
		all = append(all, *p)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].SKU < all[j].SKU })
	total := len(all)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	ok(w, 200, map[string]any{
		"products":   all[offset:end],
		"pagination": map[string]any{"total": total, "limit": limit, "offset": offset, "hasMore": end < total},
	})
}

func (m *Mock) createProduct(w http.ResponseWriter, body map[string]any) {
	sku, _ := body["sku"].(string)
	name, _ := body["name"].(string)
	if sku == "" || name == "" {
		fail(w, 400, "INVALID_INPUT", "sku and name are required")
		return
	}
	if _, exists := m.products[sku]; exists {
		fail(w, 409, "DUPLICATE_SKU", "SKU already exists")
		return
	}
	p := &Product{SKU: sku, Name: name, IsActive: true, ManageStock: true,
		Price: num(body["price"]), CostPrice: num(body["costPrice"]),
		StockQty: num(body["stockQty"]), Weight: num(body["weight"]),
		CreatedAt: time.Now().UTC().Format(time.RFC3339), UpdatedAt: time.Now().UTC().Format(time.RFC3339)}
	m.products[sku] = p
	ok(w, 201, map[string]any{"id": "prod-" + sku, "sku": sku, "name": name, "price": p.Price,
		"costPrice": p.CostPrice, "stockQty": p.StockQty, "isActive": true, "createdAt": p.CreatedAt})
}

func (m *Mock) updateProducts(w http.ResponseWriter, body map[string]any) {
	rows, _ := body["products"].([]any)
	results := []map[string]any{}
	updated, skipped := 0, 0
	for _, row := range rows {
		rw, _ := row.(map[string]any)
		sku, _ := rw["sku"].(string)
		p, found := m.products[sku]
		if !found {
			skipped++
			results = append(results, map[string]any{"sku": sku, "status": "skipped", "message": "Product not found for this business"})
			continue
		}
		if v, has := rw["name"].(string); has {
			p.Name = v
		}
		if v, has := rw["price"]; has {
			p.Price = num(v)
		}
		if v, has := rw["isActive"].(bool); has {
			p.IsActive = v
		}
		p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		updated++
		results = append(results, map[string]any{"sku": sku, "status": "updated"})
	}
	ok(w, 200, map[string]any{"processed": len(rows), "updated": updated, "skipped": skipped,
		"errors": 0, "detail": "mock", "results": results})
}

func (m *Mock) syncStock(w http.ResponseWriter, body map[string]any) {
	rows, _ := body["levels"].([]any)
	results := []map[string]any{}
	updated, skipped := 0, 0
	for _, row := range rows {
		rw, _ := row.(map[string]any)
		sku, _ := rw["sku"].(string)
		qty := num(rw["quantity"])
		p, found := m.products[sku]
		if !found {
			skipped++
			results = append(results, map[string]any{"sku": sku, "status": "skipped", "message": "Product not found"})
			continue
		}
		prev := p.StockQty
		if prev == qty {
			skipped++
			results = append(results, map[string]any{"sku": sku, "status": "skipped", "message": "Already at quantity", "previousQuantity": prev, "quantity": qty})
			continue
		}
		p.StockQty = qty
		updated++
		results = append(results, map[string]any{"sku": sku, "status": "updated", "previousQuantity": prev, "quantity": qty})
	}
	ok(w, 200, map[string]any{"processed": len(rows), "updated": updated, "skipped": skipped,
		"errors": 0, "detail": "mock", "results": results})
}

func (m *Mock) createOrder(w http.ResponseWriter, body map[string]any, kind string, respond func(int, any)) {
	customer, _ := body["customer"].(map[string]any)
	phone, _ := customer["phone"].(string)
	if len(phone) != 11 {
		fail(w, 400, "INVALID_MOBILE", "customer.phone must be 01XXXXXXXXX")
		return
	}
	items := []OrderItem{}
	subtotal := 0.0
	if rows, isList := body["products"].([]any); isList {
		for _, row := range rows {
			rw, _ := row.(map[string]any)
			sku, _ := rw["sku"].(string)
			qty := num(rw["quantity"])
			if qty == 0 {
				qty = 1
			}
			price := num(rw["price"])
			if p, found := m.products[sku]; found {
				if price == 0 {
					price = p.Price
				}
				if kind == "direct" {
					if p.StockQty < qty {
						// Nested error-object shape, as documented for some errors.
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(422)
						_ = json.NewEncoder(w).Encode(map[string]any{
							"success": false,
							"error":   map[string]any{"code": "INSUFFICIENT_STOCK", "message": "Insufficient stock", "sku": sku},
						})
						return
					}
					p.StockQty -= qty
				}
			} else if kind == "direct" && sku != "" {
				fail(w, 404, "PRODUCT_NOT_FOUND", "Product not found: "+sku)
				return
			}
			items = append(items, OrderItem{SKU: sku, Quantity: qty, Price: &price})
			subtotal += price * qty
		}
	}
	m.seq++
	prefix := map[string]string{"web": "WOO", "direct": "INV", "incomplete": "INC"}[kind]
	invoice := fmt.Sprintf("%s-MOCK-%03d", prefix, m.seq)
	charge := num(body["deliveryCharge"])
	if d, isMap := body["delivery"].(map[string]any); isMap {
		charge = num(d["charge"])
	}
	total := subtotal + charge - num(body["discount"])
	name, _ := customer["name"].(string)
	m.orders = append(m.orders, mockOrder{Invoice: invoice, Phone: phone, Name: name,
		Status: "Pending", Total: total, Kind: kind, Items: items, Created: time.Now()})
	m.addChange("order.created", invoice, "Pending")

	switch kind {
	case "incomplete":
		respond(201, map[string]any{"webOrderId": 8000 + m.seq, "action": "created", "message": "Incomplete order created (mock)"})
	case "web":
		respond(201, map[string]any{"order": map[string]any{
			"id": 8000 + m.seq, "invoiceNumber": invoice, "status": "Pending",
			"customer":   map[string]any{"name": name, "phone": phone},
			"financials": map[string]any{"subtotal": subtotal, "deliveryCharge": charge, "total": total},
			"createdAt":  time.Now().UTC().Format(time.RFC3339),
		}, "merged": false})
	default:
		respond(201, map[string]any{"orderId": fmt.Sprintf("mock-uuid-%d", m.seq),
			"invoiceNumber": invoice, "status": "Pending", "grandTotal": total,
			"createdAt": time.Now().UTC().Format(time.RFC3339)})
	}
}

func (m *Mock) findOrder(invoice, phone string) *mockOrder {
	for i := range m.orders {
		if m.orders[i].Invoice == invoice && (phone == "" || m.orders[i].Phone == phone) {
			return &m.orders[i]
		}
	}
	return nil
}

func (m *Mock) tracking(w http.ResponseWriter, r *http.Request) {
	invoice := r.URL.Query().Get("invoiceNumber")
	phone := r.URL.Query().Get("mobileNumber")
	o := m.findOrder(invoice, phone)
	if o == nil {
		fail(w, 404, "ORDER_NOT_FOUND", "Order not found")
		return
	}
	masked := o.Phone[:3] + "****" + o.Phone[7:]
	ok(w, 200, map[string]any{
		"order": map[string]any{"invoiceNumber": o.Invoice, "statusCode": o.Status,
			"statusLabel": o.Status, "maskedCustomerPhone": masked,
			"createdAt": o.Created.UTC().Format(time.RFC3339), "deliveryMethodName": "Steadfast"},
		"tracking": map[string]any{"courierName": "SteadFast", "trackingId": "SF-" + o.Invoice,
			"courierStatusCode": "in_transit", "courierStatusLabel": "In Transit",
			"lastUpdated": time.Now().UTC().Format(time.RFC3339)},
	})
}

func (m *Mock) journey(w http.ResponseWriter, r *http.Request) {
	invoice := r.URL.Query().Get("ecomInvoiceNumber")
	if invoice == "" {
		invoice = r.URL.Query().Get("webInvoiceNumber")
	}
	o := m.findOrder(invoice, "")
	if o == nil && len(m.orders) > 0 {
		o = &m.orders[len(m.orders)-1]
	}
	ok(w, 200, map[string]any{
		"phase": "COURIER",
		"webOrder": map[string]any{"id": 8001, "webInvoiceNumber": "WOO-MOCK-001",
			"statusCode": "Converted", "statusLabel": "Converted"},
		"approvedOrders": []map[string]any{{"id": 7001, "invoiceNumber": o.Invoice,
			"statusCode": o.Status, "statusLabel": o.Status, "deliveryMethodName": "Steadfast"}},
		"history": []map[string]any{
			{"source": "WEB_ORDER", "entityId": 8001, "statusCode": "Pending", "occurredAt": o.Created.UTC().Format(time.RFC3339)},
			{"source": "APPROVED_ORDER", "entityId": 7001, "statusCode": o.Status, "occurredAt": time.Now().UTC().Format(time.RFC3339)},
		},
	})
}

func (m *Mock) customerLatest(w http.ResponseWriter, r *http.Request) {
	phone := r.URL.Query().Get("mobileNumber")
	orders := []map[string]any{}
	for _, o := range m.orders {
		if o.Phone == phone {
			orders = append(orders, map[string]any{"orderId": o.Invoice, "customerName": o.Name,
				"mobileNumber": o.Phone, "totalAmount": o.Total, "status": o.Status,
				"createdAt": o.Created.UTC().Format(time.RFC3339)})
		}
	}
	ok(w, 200, map[string]any{"orders": orders,
		"stats": map[string]any{"totalOrderCount": len(orders)}, "count": len(orders), "hasMore": false})
}

func (m *Mock) locations(w http.ResponseWriter, path string, r *http.Request) {
	switch path {
	case "/pathao/cities", "/carrybee/cities":
		ok(w, 200, map[string]any{"cities": []map[string]any{{"id": 1, "name": "Dhaka"}, {"id": 2, "name": "Chattogram"}, {"id": 3, "name": "Khulna"}}})
	case "/pathao/zones", "/carrybee/zones":
		ok(w, 200, map[string]any{"zones": []map[string]any{{"id": 10, "name": "Dhanmondi"}, {"id": 11, "name": "Mirpur"}, {"id": 12, "name": "Uttara"}}})
	case "/pathao/areas", "/carrybee/areas", "/redx/areas":
		ok(w, 200, map[string]any{"areas": []map[string]any{{"id": 100, "name": "Dhanmondi 27"}, {"id": 101, "name": "Jigatola"}}})
	case "/redx/districts", "/paperfly/districts":
		ok(w, 200, map[string]any{"districts": []map[string]any{{"id": 1, "name": "Dhaka"}, {"id": 2, "name": "Chattogram"}, {"id": 3, "name": "Sylhet"}}})
	case "/paperfly/thanas":
		ok(w, 200, map[string]any{"thanas": []map[string]any{{"name": "Dhanmondi"}, {"name": "Mohammadpur"}}})
	default:
		fail(w, 404, "NOT_FOUND", "Unknown location endpoint")
	}
}

func num(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case json.Number:
		f, _ := n.Float64()
		return f
	case string:
		f, _ := strconv.ParseFloat(n, 64)
		return f
	}
	return 0
}
