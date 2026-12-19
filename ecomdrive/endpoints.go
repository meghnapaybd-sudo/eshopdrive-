package ecomdrive

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// --- Products ---

type Product struct {
	SKU           string  `json:"sku"`
	Name          string  `json:"name"`
	Price         float64 `json:"price"`
	CostPrice     float64 `json:"costPrice"`
	StockQty      float64 `json:"stockQty"`
	Image         *string `json:"image"`
	IsActive      bool    `json:"isActive"`
	Category      *string `json:"category"`
	Brand         *string `json:"brand"`
	Weight        float64 `json:"weight"`
	ManageStock   bool    `json:"manageStock"`
	Featured      bool    `json:"featured"`
	ShippingNote  *string `json:"shippingNote,omitempty"`
	Warranty      *string `json:"warranty,omitempty"`
	StockOutAlert float64 `json:"stockOutAlertQty,omitempty"`
	StockInAlert  float64 `json:"stockInAlertQty,omitempty"`
	CreatedAt     string  `json:"createdAt,omitempty"`
	UpdatedAt     string  `json:"updatedAt,omitempty"`
}

type ProductList struct {
	Products   []Product `json:"products"`
	Pagination struct {
		Total   int  `json:"total"`
		Limit   int  `json:"limit"`
		Offset  int  `json:"offset"`
		HasMore bool `json:"hasMore"`
	} `json:"pagination"`
}

type ListProductsParams struct {
	Active   *bool
	Limit    int
	Offset   int
	Category string
	Brand    string
}

func (c *Client) ListProducts(ctx context.Context, p ListProductsParams) (ProductList, error) {
	q := url.Values{}
	if p.Active != nil {
		q.Set("active", strconv.FormatBool(*p.Active))
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Offset > 0 {
		q.Set("offset", strconv.Itoa(p.Offset))
	}
	if p.Category != "" {
		q.Set("category", p.Category)
	}
	if p.Brand != "" {
		q.Set("brand", p.Brand)
	}
	return decode[ProductList](c.Do(ctx, http.MethodGet, "/products", q, nil, ""))
}

type CreateProductInput struct {
	SKU          string  `json:"sku"`
	Name         string  `json:"name"`
	Price        float64 `json:"price"`
	CostPrice    float64 `json:"costPrice,omitempty"`
	StockQty     float64 `json:"stockQty,omitempty"`
	Image        string  `json:"image,omitempty"`
	IsActive     *bool   `json:"isActive,omitempty"`
	ManageStock  *bool   `json:"manageStock,omitempty"`
	Weight       float64 `json:"weight,omitempty"`
	CategoryID   string  `json:"categoryId,omitempty"`
	BrandID      string  `json:"brandId,omitempty"`
	ShippingNote string  `json:"shippingNote,omitempty"`
	Warranty     string  `json:"warranty,omitempty"`
}

func (c *Client) CreateProduct(ctx context.Context, in CreateProductInput) (json.RawMessage, error) {
	res, err := c.Do(ctx, http.MethodPost, "/products", nil, in, "")
	if err != nil {
		return nil, err
	}
	return res.Data, nil
}

func (c *Client) GetProduct(ctx context.Context, sku string) (Product, error) {
	return decode[Product](c.Do(ctx, http.MethodGet, "/products/"+url.PathEscape(sku), nil, nil, ""))
}

// ProductUpdate is one row of the bulk PATCH. Pointer fields: nil = unchanged.
// stockQty/costPrice/manageStock/rename are refused by the API — use SyncStock.
type ProductUpdate struct {
	SKU           string   `json:"sku"`
	Name          *string  `json:"name,omitempty"`
	Price         *float64 `json:"price,omitempty"`
	Weight        *float64 `json:"weight,omitempty"`
	StockOutAlert *float64 `json:"stockOutAlertQty,omitempty"`
	StockInAlert  *float64 `json:"stockInAlertQty,omitempty"`
	Featured      *bool    `json:"featured,omitempty"`
	IsActive      *bool    `json:"isActive,omitempty"`
	Image         *string  `json:"image,omitempty"`
	ShippingNote  *string  `json:"shippingNote,omitempty"`
	Warranty      *string  `json:"warranty,omitempty"`
	CategoryID    *string  `json:"categoryId,omitempty"`
	BrandID       *string  `json:"brandId,omitempty"`
}

type BulkResult struct {
	Processed int    `json:"processed"`
	Updated   int    `json:"updated"`
	Skipped   int    `json:"skipped"`
	Errors    int    `json:"errors"`
	Detail    string `json:"detail"`
	Results   []struct {
		SKU              string  `json:"sku"`
		Status           string  `json:"status"`
		Message          string  `json:"message,omitempty"`
		PreviousQuantity float64 `json:"previousQuantity,omitempty"`
		Quantity         float64 `json:"quantity,omitempty"`
	} `json:"results"`
}

func (c *Client) UpdateProducts(ctx context.Context, updates []ProductUpdate) (BulkResult, error) {
	body := map[string]any{"products": updates}
	return decode[BulkResult](c.Do(ctx, http.MethodPatch, "/products", nil, body, ""))
}

type StockLevel struct {
	SKU      string  `json:"sku"`
	Quantity float64 `json:"quantity"`
}

// SyncStock sets absolute stock levels (target, not delta), up to 500/call.
func (c *Client) SyncStock(ctx context.Context, levels []StockLevel) (BulkResult, error) {
	body := map[string]any{"levels": levels}
	return decode[BulkResult](c.Do(ctx, http.MethodPost, "/products/stock", nil, body, ""))
}

// --- Orders ---

type Customer struct {
	Name     string   `json:"name,omitempty"`
	Phone    string   `json:"phone"`
	Address  string   `json:"address,omitempty"`
	District string   `json:"district,omitempty"`
	Thana    string   `json:"thana,omitempty"`
	Area     string   `json:"area,omitempty"`
	Email    string   `json:"email,omitempty"`
	Tags     []string `json:"tags,omitempty"`
}

type OrderItem struct {
	SKU        string   `json:"sku,omitempty"`
	Name       string   `json:"name,omitempty"`
	Quantity   float64  `json:"quantity"`
	Price      *float64 `json:"price,omitempty"`
	Variations []string `json:"variations,omitempty"`
}

type WebOrderInput struct {
	Customer                    Customer    `json:"customer"`
	Products                    []OrderItem `json:"products,omitempty"`
	PaymentMethod               string      `json:"paymentMethod,omitempty"`
	CourierID                   string      `json:"courierId,omitempty"`
	Tags                        []string    `json:"tags,omitempty"`
	Source                      string      `json:"source,omitempty"`
	Note                        string      `json:"note,omitempty"`
	ShippingNote                string      `json:"shippingNote,omitempty"`
	DeliveryCharge              *float64    `json:"deliveryCharge,omitempty"`
	Discount                    *float64    `json:"discount,omitempty"`
	Advance                     *float64    `json:"advance,omitempty"`
	AdvancePaymentTransactionID string      `json:"advancePaymentTransactionId,omitempty"`
	AdvancePaymentSource        string      `json:"advancePaymentSource,omitempty"` // BKASH|NAGAD|BANK|OTHER
}

// CreateWebOrder lands in the Web Orders review queue. Only customer.phone is required.
func (c *Client) CreateWebOrder(ctx context.Context, in WebOrderInput, idempotencyKey string) (*Result, error) {
	return c.Do(ctx, http.MethodPost, "/web-orders", nil, in, idempotencyKey)
}

type IncompleteOrderInput struct {
	Customer     Customer       `json:"customer"`
	Products     []OrderItem    `json:"products"`
	SessionID    string         `json:"sessionId,omitempty"`
	SourceURL    string         `json:"sourceUrl,omitempty"`
	TrackingData map[string]any `json:"trackingData,omitempty"`
}

func (c *Client) CreateIncompleteOrder(ctx context.Context, in IncompleteOrderInput, idempotencyKey string) (*Result, error) {
	return c.Do(ctx, http.MethodPost, "/incomplete-orders", nil, in, idempotencyKey)
}

type Delivery struct {
	MethodID     string         `json:"methodId"`
	Charge       float64        `json:"charge"`
	PathaoData   map[string]any `json:"pathaoData,omitempty"`
	RedxData     map[string]any `json:"redxData,omitempty"`
	CarrybeeData map[string]any `json:"carrybeeData,omitempty"`
	PaperflyData map[string]any `json:"paperflyData,omitempty"`
	BahokData    map[string]any `json:"bahokData,omitempty"`
}

type DirectOrderInput struct {
	Customer      Customer    `json:"customer"`
	Products      []OrderItem `json:"products"`
	Delivery      Delivery    `json:"delivery"`
	Source        string      `json:"source,omitempty"`
	Discount      float64     `json:"discount,omitempty"`
	Advance       float64     `json:"advance,omitempty"`
	Note          string      `json:"note,omitempty"`
	InvoiceNumber string      `json:"invoiceNumber,omitempty"`
}

// CreateOrder goes directly to the main Order List (strict validation, stock decrement).
func (c *Client) CreateOrder(ctx context.Context, in DirectOrderInput, idempotencyKey string) (*Result, error) {
	return c.Do(ctx, http.MethodPost, "/orders", nil, in, idempotencyKey)
}

type DeliveryMethod struct {
	ID                   string `json:"id"`
	Name                 string `json:"name"`
	Type                 string `json:"type"` // PATHAO|REDX|STEADFAST|CARRYBEE|PAPERFLY|OTHERS
	RequiresLocationData bool   `json:"requiresLocationData"`
	IsDefault            bool   `json:"isDefault"`
}

func (c *Client) DeliveryMethods(ctx context.Context) ([]DeliveryMethod, error) {
	out, err := decode[struct {
		DeliveryMethods []DeliveryMethod `json:"deliveryMethods"`
	}](c.Do(ctx, http.MethodGet, "/delivery-methods", nil, nil, ""))
	return out.DeliveryMethods, err
}

type OrderSource struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func (c *Client) OrderSources(ctx context.Context) ([]OrderSource, error) {
	out, err := decode[struct {
		Sources []OrderSource `json:"sources"`
	}](c.Do(ctx, http.MethodGet, "/order-sources", nil, nil, ""))
	return out.Sources, err
}

// TrackOrder needs invoice number + customer mobile (safe for customer pages).
func (c *Client) TrackOrder(ctx context.Context, invoiceNumber, mobile string) (json.RawMessage, error) {
	q := url.Values{"invoiceNumber": {invoiceNumber}, "mobileNumber": {mobile}}
	res, err := c.Do(ctx, http.MethodGet, "/orders/tracking", q, nil, "")
	if err != nil {
		return nil, err
	}
	return res.Data, nil
}

// JourneyLookup is server-side only (no mobile check — never expose to shoppers).
// Provide at least one identifier; include may contain customer/items/amounts/print.
func (c *Client) JourneyLookup(ctx context.Context, ids map[string]string, include []string) (json.RawMessage, error) {
	q := url.Values{}
	for k, v := range ids {
		if v != "" {
			q.Set(k, v)
		}
	}
	for _, inc := range include {
		q.Add("include", inc)
	}
	res, err := c.Do(ctx, http.MethodGet, "/v1/web-orders/tracking", q, nil, "")
	if err != nil {
		return nil, err
	}
	return res.Data, nil
}

func (c *Client) CustomerLatest(ctx context.Context, mobile string, limit int) (json.RawMessage, error) {
	q := url.Values{"mobileNumber": {mobile}}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	res, err := c.Do(ctx, http.MethodGet, "/v1/orders/customer-latest", q, nil, "")
	if err != nil {
		return nil, err
	}
	return res.Data, nil
}

// OrderChanges is the polling change feed (7-day lookback, cursor pagination).
func (c *Client) OrderChanges(ctx context.Context, since string, include []string) (json.RawMessage, error) {
	q := url.Values{}
	if since != "" {
		q.Set("since", since)
	}
	for _, inc := range include {
		q.Add("include", inc)
	}
	res, err := c.Do(ctx, http.MethodGet, "/v1/orders/changes", q, nil, "")
	if err != nil {
		return nil, err
	}
	return res.Data, nil
}

// --- KPI ---

type RevenueKPI struct {
	Key          string  `json:"key"`
	Value        float64 `json:"value"`
	Currency     string  `json:"currency"`
	StartDate    string  `json:"startDate"`
	EndDate      string  `json:"endDate"`
	Timezone     string  `json:"timezone"`
	CalculatedAt string  `json:"calculatedAt"`
}

func (c *Client) RevenueKPI(ctx context.Context, start, end string) (RevenueKPI, error) {
	q := url.Values{"startDate": {start}, "endDate": {end}}
	return decode[RevenueKPI](c.Do(ctx, http.MethodGet, "/v1/kpis/revenue", q, nil, ""))
}

type KPISummary struct {
	TotalOrders     int     `json:"totalOrders"`
	Revenue         float64 `json:"revenue"`
	EstimatedProfit float64 `json:"estimatedProfit"`
	Currency        string  `json:"currency"`
	StartDate       string  `json:"startDate"`
	EndDate         string  `json:"endDate"`
	Timezone        string  `json:"timezone"`
	CalculatedAt    string  `json:"calculatedAt"`
}

func (c *Client) KPISummary(ctx context.Context, start, end string) (KPISummary, error) {
	q := url.Values{"startDate": {start}, "endDate": {end}}
	return decode[KPISummary](c.Do(ctx, http.MethodGet, "/v1/kpis/summary", q, nil, ""))
}

// --- SiteDrive OTP SMS ---

type OTPResult struct {
	Sent        bool   `json:"sent"`
	PhoneMasked string `json:"phoneMasked"`
	SMSCount    int    `json:"smsCount"`
}

// SendOTP sends a SiteDrive-generated OTP via the merchant's SMS balance.
// Requires an active SiteDrive integration. Costs real SMS balance in real mode.
func (c *Client) SendOTP(ctx context.Context, phone, message string) (OTPResult, error) {
	body := map[string]any{"phone": phone, "message": message}
	return decode[OTPResult](c.Do(ctx, http.MethodPost, "/v1/sitedrive/otp/send", nil, body, ""))
}

// --- WooCommerce Auto Call ---

// VerifyWooOrder registers an order for AI/human call confirmation.
// (Register Site / Read Status paths exist in docs but are undocumented.)
func (c *Client) VerifyWooOrder(ctx context.Context, integrationID string, payload map[string]any) (json.RawMessage, error) {
	path := "/v1/woocommerce/integrations/" + url.PathEscape(integrationID) + "/orders/verify"
	res, err := c.Do(ctx, http.MethodPost, path, nil, payload, "")
	if err != nil {
		return nil, err
	}
	return res.Data, nil
}

// --- Courier locations ---
// Response schemas are not fully documented; raw JSON is returned.

func (c *Client) locations(ctx context.Context, path string, q url.Values) (json.RawMessage, error) {
	res, err := c.Do(ctx, http.MethodGet, path, q, nil, "")
	if err != nil {
		return nil, err
	}
	return res.Data, nil
}

func (c *Client) PathaoCities(ctx context.Context) (json.RawMessage, error) {
	return c.locations(ctx, "/pathao/cities", nil)
}
func (c *Client) PathaoZones(ctx context.Context, cityID string) (json.RawMessage, error) {
	return c.locations(ctx, "/pathao/zones", url.Values{"cityId": {cityID}})
}
func (c *Client) PathaoAreas(ctx context.Context, zoneID string) (json.RawMessage, error) {
	return c.locations(ctx, "/pathao/areas", url.Values{"zoneId": {zoneID}})
}
func (c *Client) RedxDistricts(ctx context.Context) (json.RawMessage, error) {
	return c.locations(ctx, "/redx/districts", nil)
}
func (c *Client) RedxAreas(ctx context.Context, districtName, deliveryMethodID string) (json.RawMessage, error) {
	return c.locations(ctx, "/redx/areas", url.Values{"districtName": {districtName}, "deliveryMethodId": {deliveryMethodID}})
}
func (c *Client) CarrybeeCities(ctx context.Context, deliveryMethodID string) (json.RawMessage, error) {
	return c.locations(ctx, "/carrybee/cities", url.Values{"deliveryMethodId": {deliveryMethodID}})
}
func (c *Client) CarrybeeZones(ctx context.Context, cityID, deliveryMethodID string) (json.RawMessage, error) {
	return c.locations(ctx, "/carrybee/zones", url.Values{"cityId": {cityID}, "deliveryMethodId": {deliveryMethodID}})
}
func (c *Client) CarrybeeAreas(ctx context.Context, cityID, zoneID, deliveryMethodID string) (json.RawMessage, error) {
	return c.locations(ctx, "/carrybee/areas", url.Values{"cityId": {cityID}, "zoneId": {zoneID}, "deliveryMethodId": {deliveryMethodID}})
}
func (c *Client) PaperflyDistricts(ctx context.Context) (json.RawMessage, error) {
	return c.locations(ctx, "/paperfly/districts", nil)
}
func (c *Client) PaperflyThanas(ctx context.Context, district string) (json.RawMessage, error) {
	return c.locations(ctx, "/paperfly/thanas", url.Values{"district": {district}})
}
