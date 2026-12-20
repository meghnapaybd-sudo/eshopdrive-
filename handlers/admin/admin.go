// Package admin is eshopdrive's small server-rendered admin UI.
// Mobile responsive, no JS build step. The EcomDrive API key is only ever
// used server-side; settings shows it masked.
package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/ecomdrive"
	"app/services"
)

func svc(r *web.Request) *services.Services { return services.From(r.Context()) }

func layout(r *web.Request, title, body string) *web.Response {
	mode := "MOCK / DEMO"
	modeClass := "mock"
	if svc(r).Settings().Real() {
		mode = "REAL API"
		modeClass = "real"
	}
	nav := []struct{ href, label string }{
		{"/", "Dashboard"}, {"/products", "Products"}, {"/orders/new", "New Order"},
		{"/tracking", "Tracking"}, {"/customer", "Customer"}, {"/delivery", "Delivery"},
		{"/changes", "Change Feed"}, {"/events", "Webhook Events"}, {"/otp", "OTP SMS"},
		{"/autocall", "Auto Call"}, {"/settings", "Settings"},
	}
	var links strings.Builder
	for _, n := range nav {
		links.WriteString(fmt.Sprintf(`<a href="%s">%s</a>`, n.href, n.label))
	}
	page := `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + html.EscapeString(title) + ` · eshopdrive</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;background:#f4f6f8;color:#17202a}
header{background:#0f3d2e;color:#fff;padding:12px 16px;display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between}
header .brand{font-weight:700;font-size:20px}.badge{padding:3px 10px;border-radius:999px;font-size:12px;font-weight:700}
.badge.mock{background:#f5b041;color:#17202a}.badge.real{background:#2ecc71;color:#0b2e1f}
nav{background:#14532d;padding:8px 12px;display:flex;flex-wrap:wrap;gap:4px}
nav a{color:#d5f5e3;text-decoration:none;padding:6px 10px;border-radius:6px;font-size:14px}
nav a:hover{background:#1e6b45;color:#fff}
main{max-width:980px;margin:0 auto;padding:16px}
.card{background:#fff;border:1px solid #dfe6ea;border-radius:10px;padding:16px;margin-bottom:16px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:12px}
.stat{font-size:28px;font-weight:700}.muted{color:#5d6d7e;font-size:13px}
table{width:100%;border-collapse:collapse;font-size:14px}th,td{padding:8px;border-bottom:1px solid #e5eaed;text-align:left}
.tablewrap{overflow-x:auto}
label{display:block;font-size:13px;font-weight:600;margin:10px 0 4px}
input,select,textarea{width:100%;padding:9px;border:1px solid #b8c4cc;border-radius:7px;font-size:15px}
button{background:#0f7a4d;color:#fff;border:0;padding:10px 18px;border-radius:7px;font-size:15px;font-weight:600;cursor:pointer;margin-top:14px}
button:hover{background:#0b5f3c}
pre{background:#0d1b16;color:#a9dfbf;padding:12px;border-radius:8px;overflow-x:auto;font-size:13px;white-space:pre-wrap;word-break:break-word}
.err{background:#fdedec;border:1px solid #f5b7b1;color:#922b21;padding:12px;border-radius:8px;margin-bottom:14px}
.ok{background:#eafaf1;border:1px solid #a9dfbf;color:#14532d;padding:12px;border-radius:8px;margin-bottom:14px}
h1{font-size:22px;margin:4px 0 14px}h2{font-size:17px;margin:0 0 10px}
</style></head><body>
<header><span class="brand">eshopdrive</span><span style="display:flex;gap:10px;align-items:center"><span class="badge ` + modeClass + `">` + mode + `</span><form method="POST" action="/logout" style="margin:0">` + csrf(r) + `<button type="submit" style="margin:0;padding:6px 14px;background:#922b21">Logout</button></form></span></header>
<nav>` + links.String() + `</nav>
<main>` + body + `</main></body></html>`
	return web.HTML(page)
}

func csrf(r *web.Request) string {
	if r.HasSession() {
		return `<input type="hidden" name="_token" value="` + html.EscapeString(r.Session().Token()) + `">`
	}
	return ""
}

func errBox(err error) string {
	if err == nil {
		return ""
	}
	return `<div class="err">` + html.EscapeString(err.Error()) + `</div>`
}

func pretty(raw json.RawMessage) string {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return html.EscapeString(string(raw))
	}
	b, _ := json.MarshalIndent(v, "", "  ")
	return html.EscapeString(string(b))
}

func resultCard(title string, raw json.RawMessage, err error) string {
	if err != nil {
		return errBox(err)
	}
	return `<div class="card"><h2>` + html.EscapeString(title) + `</h2><pre>` + pretty(raw) + `</pre></div>`
}

func clientOrErr(r *web.Request) (*ecomdrive.Client, error) { return svc(r).Client() }

func ctx(r *web.Request) context.Context { return r.Context() }

// Dashboard shows the KPI summary (last 30 days) + mode guidance.
func Dashboard(r *web.Request) *web.Response {
	var b strings.Builder
	b.WriteString(`<h1>Dashboard</h1>`)
	set := svc(r).Settings()
	if !set.Real() {
		b.WriteString(`<div class="ok">Demo (mock) mode — সব data নমুনা, কোনো real order/SMS যাচ্ছে না। Real API চালু করতে <a href="/settings">Settings</a>-এ নিজের API key + businessId বসাও।</div>`)
	}
	c, err := clientOrErr(r)
	if err != nil {
		b.WriteString(errBox(err))
		return layout(r, "Dashboard", b.String())
	}
	end := time.Now()
	start := end.AddDate(0, 0, -29)
	kpi, err := c.KPISummary(ctx(r), start.Format("2006-01-02"), end.Format("2006-01-02"))
	if err != nil {
		b.WriteString(errBox(err))
	} else {
		b.WriteString(fmt.Sprintf(`<div class="grid">
<div class="card"><div class="muted">Total Orders (30d)</div><div class="stat">%d</div></div>
<div class="card"><div class="muted">Revenue (BDT)</div><div class="stat">%.0f</div></div>
<div class="card"><div class="muted">Estimated Profit (BDT)</div><div class="stat">%.0f</div></div>
</div><p class="muted">%s → %s · %s · calculated %s</p>`,
			kpi.TotalOrders, kpi.Revenue, kpi.EstimatedProfit, kpi.StartDate, kpi.EndDate, kpi.Timezone, kpi.CalculatedAt))
	}
	rev, err := c.RevenueKPI(ctx(r), start.Format("2006-01-02"), end.Format("2006-01-02"))
	if err == nil {
		b.WriteString(fmt.Sprintf(`<div class="card"><h2>Revenue KPI</h2><div class="stat">%.0f %s</div></div>`, rev.Value, rev.Currency))
	}
	return layout(r, "Dashboard", b.String())
}

type settingsForm struct {
	Mode           string `json:"mode"`
	APIKey         string `json:"api_key"`
	BusinessID     string `json:"business_id"`
	BaseURL        string `json:"base_url"`
	WebhookSecret  string `json:"webhook_secret"`
	AutocallSecret string `json:"autocall_secret"`
}

func Settings(r *web.Request) *web.Response {
	set := svc(r).Settings()
	msg := ""
	if r.URL.Query().Get("saved") == "1" {
		msg = `<div class="ok">Settings saved.</div>`
	}
	selMock, selReal := "", ""
	if set.Mode == "real" {
		selReal = " selected"
	} else {
		selMock = " selected"
	}
	body := `<h1>Settings</h1>` + msg + `
<div class="card"><form method="POST" action="/settings">` + csrf(r) + `
<label>Mode</label><select name="mode">
<option value="mock"` + selMock + `>Mock / Demo (no real API calls)</option>
<option value="real"` + selReal + `>Real EcomDrive API</option></select>
<label>API Key (X-API-Key) — current: ` + html.EscapeString(set.MaskedKey()) + `</label>
<input name="api_key" type="password" autocomplete="off" placeholder="Leave blank to keep existing">
<label>Business ID</label>
<input name="business_id" value="` + html.EscapeString(set.BusinessID) + `">
<label>API Base URL</label>
<input name="base_url" value="` + html.EscapeString(set.BaseURL) + `">
<label>Order Webhook Secret — current: ` + services.MaskSecret(set.WebhookSecret) + `</label>
<input name="webhook_secret" type="password" autocomplete="off" placeholder="Leave blank to keep existing">
<label>Auto Call Webhook Secret — current: ` + services.MaskSecret(set.AutocallSecret) + `</label>
<input name="autocall_secret" type="password" autocomplete="off" placeholder="Leave blank to keep existing">
<button type="submit">Save</button></form>
<p class="muted">Secrets are stored server-side only (storage/app/settings.json, 0600) and never shown in full again.
Get API key + businessId from EcomDrive: Settings &gt; App Integration &gt; External API.
Webhook endpoints to register in EcomDrive: <code>POST /webhooks/ecomdrive</code> and <code>POST /webhooks/autocall</code> on this app's public HTTPS URL.</p></div>
<div class="card"><h2>Change admin password</h2><form method="POST" action="/settings/password">` + csrf(r) + `
<label>Current password</label><input name="current_password" type="password" autocomplete="current-password" required>
<label>New password (min 12 characters)</label><input name="new_password" type="password" autocomplete="new-password" required>
<label>Confirm new password</label><input name="confirm_password" type="password" autocomplete="new-password" required>
<button type="submit">Change password</button></form></div>`
	return layout(r, "Settings", body)
}

func SaveSettings(r *web.Request) *web.Response {
	form, err := r.Bind[settingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = svc(r).SaveSettings(services.Settings{
		Mode: form.Mode, APIKey: strings.TrimSpace(form.APIKey),
		BusinessID: strings.TrimSpace(form.BusinessID), BaseURL: strings.TrimSpace(form.BaseURL),
		WebhookSecret: strings.TrimSpace(form.WebhookSecret), AutocallSecret: strings.TrimSpace(form.AutocallSecret),
	})
	if err != nil {
		return layout(r, "Settings", errBox(err))
	}
	return web.Redirect("/settings?saved=1")
}

func Products(r *web.Request) *web.Response {
	var b strings.Builder
	b.WriteString(`<h1>Products</h1>`)
	c, err := clientOrErr(r)
	if err != nil {
		b.WriteString(errBox(err))
		return layout(r, "Products", b.String())
	}
	list, err := c.ListProducts(ctx(r), ecomdrive.ListProductsParams{Limit: 100})
	if err != nil {
		b.WriteString(errBox(err))
	} else {
		b.WriteString(`<div class="card"><div class="tablewrap"><table><tr><th>SKU</th><th>Name</th><th>Price</th><th>Stock</th><th>Active</th></tr>`)
		for _, p := range list.Products {
			b.WriteString(fmt.Sprintf(`<tr><td>%s</td><td>%s</td><td>%.0f</td><td>%.0f</td><td>%v</td></tr>`,
				html.EscapeString(p.SKU), html.EscapeString(p.Name), p.Price, p.StockQty, p.IsActive))
		}
		b.WriteString(fmt.Sprintf(`</table></div><p class="muted">Total %d</p></div>`, list.Pagination.Total))
	}
	b.WriteString(`<div class="card"><h2>Create product</h2><form method="POST" action="/products">` + csrf(r) + `
<label>SKU</label><input name="sku" required>
<label>Name</label><input name="name" required>
<label>Price (BDT)</label><input name="price" type="number" step="any" required>
<label>Cost price</label><input name="cost_price" type="number" step="any">
<label>Stock qty</label><input name="stock_qty" type="number" step="any">
<button type="submit">Create</button></form></div>
<div class="card"><h2>Update product (bulk PATCH, one row)</h2><form method="POST" action="/products/update">` + csrf(r) + `
<label>SKU</label><input name="sku" required>
<label>New name (optional)</label><input name="name">
<label>New price (optional)</label><input name="price" type="number" step="any">
<button type="submit">Update</button></form></div>
<div class="card"><h2>Sync stock (absolute)</h2><form method="POST" action="/products/stock">` + csrf(r) + `
<label>SKU</label><input name="sku" required>
<label>Quantity</label><input name="quantity" type="number" step="any" required>
<button type="submit">Sync stock</button></form></div>`)
	return layout(r, "Products", b.String())
}

type productForm struct {
	SKU       string  `json:"sku"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	CostPrice float64 `json:"cost_price"`
	StockQty  float64 `json:"stock_qty"`
	Quantity  float64 `json:"quantity"`
}

func CreateProduct(r *web.Request) *web.Response {
	form, err := r.Bind[productForm]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := clientOrErr(r)
	if err != nil {
		return layout(r, "Products", errBox(err))
	}
	raw, err := c.CreateProduct(ctx(r), ecomdrive.CreateProductInput{
		SKU: form.SKU, Name: form.Name, Price: form.Price, CostPrice: form.CostPrice, StockQty: form.StockQty})
	return layout(r, "Products", `<h1>Products</h1>`+resultCard("Created", raw, err)+`<p><a href="/products">← Back to products</a></p>`)
}

func UpdateProduct(r *web.Request) *web.Response {
	form, err := r.Bind[productForm]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := clientOrErr(r)
	if err != nil {
		return layout(r, "Products", errBox(err))
	}
	upd := ecomdrive.ProductUpdate{SKU: form.SKU}
	if form.Name != "" {
		upd.Name = &form.Name
	}
	if form.Price != 0 {
		upd.Price = &form.Price
	}
	res, err := c.UpdateProducts(ctx(r), []ecomdrive.ProductUpdate{upd})
	raw, _ := json.Marshal(res)
	return layout(r, "Products", `<h1>Products</h1>`+resultCard("Update result", raw, err)+`<p><a href="/products">← Back</a></p>`)
}

func SyncStock(r *web.Request) *web.Response {
	form, err := r.Bind[productForm]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := clientOrErr(r)
	if err != nil {
		return layout(r, "Products", errBox(err))
	}
	res, err := c.SyncStock(ctx(r), []ecomdrive.StockLevel{{SKU: form.SKU, Quantity: form.Quantity}})
	raw, _ := json.Marshal(res)
	return layout(r, "Products", `<h1>Products</h1>`+resultCard("Stock sync result", raw, err)+`<p><a href="/products">← Back</a></p>`)
}

func NewOrder(r *web.Request) *web.Response {
	c, err := clientOrErr(r)
	methods := ""
	if err == nil {
		if ms, merr := c.DeliveryMethods(ctx(r)); merr == nil {
			for _, m := range ms {
				methods += fmt.Sprintf(`<option value="%s">%s (%s)</option>`, html.EscapeString(m.ID), html.EscapeString(m.Name), html.EscapeString(m.Type))
			}
		}
	}
	common := func(action, extra string) string {
		return `<form method="POST" action="` + action + `">` + csrf(r) + `
<label>Customer name</label><input name="name">
<label>Phone (01XXXXXXXXX)</label><input name="phone" required placeholder="01712345678">
<label>Address</label><input name="address">
<label>District</label><input name="district">
<label>Product SKU</label><input name="sku" placeholder="SHIRT-001">
<label>Quantity</label><input name="quantity" type="number" step="any" value="1">
<label>Price (optional)</label><input name="price" type="number" step="any">
<label>Delivery charge</label><input name="delivery_charge" type="number" step="any" value="60">
<label>Discount</label><input name="discount" type="number" step="any">
<label>Note</label><input name="note">` + extra + `
<button type="submit">Submit</button></form>`
	}
	body := `<h1>New Order</h1>` + errBox(err) + `
<div class="card"><h2>Web order (review queue)</h2>` + common("/orders/web", "") + `</div>
<div class="card"><h2>Incomplete order (lead)</h2>` + common("/orders/incomplete", `<label>Session ID</label><input name="session_id">`) + `</div>
<div class="card"><h2>Direct order (main Order List)</h2>` +
		common("/orders/direct", `<label>Delivery method</label><select name="method_id">`+methods+`</select>`) + `</div>`
	return layout(r, "New Order", body)
}

type orderForm struct {
	Name           string  `json:"name"`
	Phone          string  `json:"phone"`
	Address        string  `json:"address"`
	District       string  `json:"district"`
	SKU            string  `json:"sku"`
	Quantity       float64 `json:"quantity"`
	Price          float64 `json:"price"`
	DeliveryCharge float64 `json:"delivery_charge"`
	Discount       float64 `json:"discount"`
	Note           string  `json:"note"`
	SessionID      string  `json:"session_id"`
	MethodID       string  `json:"method_id"`
}

func (f orderForm) items() []ecomdrive.OrderItem {
	if f.SKU == "" {
		return nil
	}
	qty := f.Quantity
	if qty == 0 {
		qty = 1
	}
	item := ecomdrive.OrderItem{SKU: f.SKU, Quantity: qty}
	if f.Price != 0 {
		item.Price = &f.Price
	}
	return []ecomdrive.OrderItem{item}
}

func (f orderForm) customer() ecomdrive.Customer {
	return ecomdrive.Customer{Name: f.Name, Phone: f.Phone, Address: f.Address, District: f.District}
}

func idemKey() string { return fmt.Sprintf("eshopdrive-%d", time.Now().UnixNano()) }

func CreateWebOrder(r *web.Request) *web.Response {
	form, err := r.Bind[orderForm]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := clientOrErr(r)
	if err != nil {
		return layout(r, "New Order", errBox(err))
	}
	charge, discount := form.DeliveryCharge, form.Discount
	res, err := c.CreateWebOrder(ctx(r), ecomdrive.WebOrderInput{
		Customer: form.customer(), Products: form.items(), Note: form.Note,
		DeliveryCharge: &charge, Discount: &discount, Source: "WEB",
	}, idemKey())
	if err != nil {
		return layout(r, "New Order", `<h1>New Order</h1>`+errBox(err))
	}
	return layout(r, "New Order", `<h1>New Order</h1>`+resultCard("Web order created", res.Data, nil))
}

func CreateIncompleteOrder(r *web.Request) *web.Response {
	form, err := r.Bind[orderForm]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := clientOrErr(r)
	if err != nil {
		return layout(r, "New Order", errBox(err))
	}
	res, err := c.CreateIncompleteOrder(ctx(r), ecomdrive.IncompleteOrderInput{
		Customer: form.customer(), Products: form.items(), SessionID: form.SessionID,
	}, idemKey())
	if err != nil {
		return layout(r, "New Order", `<h1>New Order</h1>`+errBox(err))
	}
	return layout(r, "New Order", `<h1>New Order</h1>`+resultCard("Incomplete order", res.Data, nil))
}

func CreateDirectOrder(r *web.Request) *web.Response {
	form, err := r.Bind[orderForm]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := clientOrErr(r)
	if err != nil {
		return layout(r, "New Order", errBox(err))
	}
	res, err := c.CreateOrder(ctx(r), ecomdrive.DirectOrderInput{
		Customer: form.customer(), Products: form.items(),
		Delivery: ecomdrive.Delivery{MethodID: form.MethodID, Charge: form.DeliveryCharge},
		Discount: form.Discount, Note: form.Note, Source: "DIRECT",
	}, idemKey())
	if err != nil {
		return layout(r, "New Order", `<h1>New Order</h1>`+errBox(err))
	}
	return layout(r, "New Order", `<h1>New Order</h1>`+resultCard("Direct order created", res.Data, nil))
}

func Tracking(r *web.Request) *web.Response {
	q := r.URL.Query()
	body := `<h1>Tracking</h1>
<div class="card"><h2>Track order (invoice + mobile)</h2>
<form method="GET" action="/tracking">
<label>Invoice number</label><input name="invoice" value="` + html.EscapeString(q.Get("invoice")) + `" placeholder="INV-DEMO-001">
<label>Mobile</label><input name="mobile" value="` + html.EscapeString(q.Get("mobile")) + `" placeholder="01712345678">
<button type="submit">Track</button></form></div>
<div class="card"><h2>Order journey lookup (server-side)</h2>
<form method="GET" action="/tracking">
<label>Ecom invoice number</label><input name="journey_invoice" value="` + html.EscapeString(q.Get("journey_invoice")) + `" placeholder="INV-DEMO-001">
<label>Include (comma: customer,items,amounts,print)</label><input name="include" value="` + html.EscapeString(q.Get("include")) + `">
<button type="submit">Lookup</button></form></div>`
	c, err := clientOrErr(r)
	if err != nil {
		return layout(r, "Tracking", body+errBox(err))
	}
	if q.Get("invoice") != "" {
		raw, err := c.TrackOrder(ctx(r), q.Get("invoice"), q.Get("mobile"))
		body += resultCard("Tracking result", raw, err)
	}
	if q.Get("journey_invoice") != "" {
		var include []string
		if q.Get("include") != "" {
			include = strings.Split(q.Get("include"), ",")
		}
		raw, err := c.JourneyLookup(ctx(r), map[string]string{"ecomInvoiceNumber": q.Get("journey_invoice")}, include)
		body += resultCard("Journey result", raw, err)
	}
	return layout(r, "Tracking", body)
}

func Customer(r *web.Request) *web.Response {
	mobile := r.URL.Query().Get("mobile")
	body := `<h1>Customer history</h1><div class="card">
<form method="GET" action="/customer">
<label>Mobile (01XXXXXXXXX)</label><input name="mobile" value="` + html.EscapeString(mobile) + `" placeholder="01712345678">
<label>Limit</label><input name="limit" type="number" value="5">
<button type="submit">Search</button></form></div>`
	if mobile != "" {
		c, err := clientOrErr(r)
		if err != nil {
			body += errBox(err)
		} else {
			limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
			raw, err := c.CustomerLatest(ctx(r), mobile, limit)
			body += resultCard("Customer orders", raw, err)
		}
	}
	return layout(r, "Customer", body)
}

func Delivery(r *web.Request) *web.Response {
	var b strings.Builder
	b.WriteString(`<h1>Delivery methods & courier locations</h1>`)
	c, err := clientOrErr(r)
	if err != nil {
		b.WriteString(errBox(err))
		return layout(r, "Delivery", b.String())
	}
	if ms, err := c.DeliveryMethods(ctx(r)); err != nil {
		b.WriteString(errBox(err))
	} else {
		b.WriteString(`<div class="card"><h2>Delivery methods</h2><div class="tablewrap"><table><tr><th>ID</th><th>Name</th><th>Type</th><th>Location data?</th><th>Default</th></tr>`)
		for _, m := range ms {
			b.WriteString(fmt.Sprintf(`<tr><td>%s</td><td>%s</td><td>%s</td><td>%v</td><td>%v</td></tr>`,
				html.EscapeString(m.ID), html.EscapeString(m.Name), html.EscapeString(m.Type), m.RequiresLocationData, m.IsDefault))
		}
		b.WriteString(`</table></div></div>`)
	}
	if srcs, err := c.OrderSources(ctx(r)); err == nil {
		b.WriteString(`<div class="card"><h2>Order sources</h2><p>`)
		for _, s := range srcs {
			b.WriteString(html.EscapeString(s.Value) + " (" + html.EscapeString(s.Label) + ") · ")
		}
		b.WriteString(`</p></div>`)
	}
	q := r.URL.Query()
	b.WriteString(`<div class="card"><h2>Courier location picker</h2>
<form method="GET" action="/delivery">
<label>Courier</label><select name="courier">
<option value="pathao">Pathao</option><option value="redx">RedX</option>
<option value="carrybee">Carrybee</option><option value="paperfly">Paperfly</option></select>
<label>Level</label><select name="level">
<option value="cities">Cities / Districts</option><option value="zones">Zones / Thanas</option><option value="areas">Areas</option></select>
<label>City / District ID or name</label><input name="city" value="` + html.EscapeString(q.Get("city")) + `" placeholder="1 or Dhaka">
<label>Zone ID</label><input name="zone" value="` + html.EscapeString(q.Get("zone")) + `" placeholder="10">
<label>Delivery method ID (RedX/Carrybee)</label><input name="method" value="` + html.EscapeString(q.Get("method")) + `">
<button type="submit">Load locations</button></form></div>`)
	if q.Get("courier") != "" {
		raw, err := locations(ctx(r), c, q.Get("courier"), q.Get("level"), q.Get("city"), q.Get("zone"), q.Get("method"))
		b.WriteString(resultCard("Locations", raw, err))
	}
	return layout(r, "Delivery", b.String())
}

func locations(ctx context.Context, c *ecomdrive.Client, courier, level, city, zone, method string) (json.RawMessage, error) {
	switch courier {
	case "pathao":
		switch level {
		case "zones":
			return c.PathaoZones(ctx, city)
		case "areas":
			return c.PathaoAreas(ctx, zone)
		default:
			return c.PathaoCities(ctx)
		}
	case "redx":
		if level == "areas" {
			return c.RedxAreas(ctx, city, method)
		}
		return c.RedxDistricts(ctx)
	case "carrybee":
		switch level {
		case "zones":
			return c.CarrybeeZones(ctx, city, method)
		case "areas":
			return c.CarrybeeAreas(ctx, city, zone, method)
		default:
			return c.CarrybeeCities(ctx, method)
		}
	case "paperfly":
		if level == "zones" {
			return c.PaperflyThanas(ctx, city)
		}
		return c.PaperflyDistricts(ctx)
	}
	return nil, fmt.Errorf("unknown courier %q", courier)
}

func Changes(r *web.Request) *web.Response {
	body := `<h1>Order change feed</h1>`
	c, err := clientOrErr(r)
	if err != nil {
		return layout(r, "Change Feed", body+errBox(err))
	}
	since := r.URL.Query().Get("since")
	raw, err := c.OrderChanges(ctx(r), since, nil)
	body += `<div class="card"><form method="GET" action="/changes">
<label>Since (cursor / ISO time, optional)</label><input name="since" value="` + html.EscapeString(since) + `">
<button type="submit">Load</button></form></div>` + resultCard("Changes", raw, err)
	return layout(r, "Change Feed", body)
}

func Events(r *web.Request) *web.Response {
	events := svc(r).Events()
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<h1>Webhook events (%d)</h1>`, len(events)))
	b.WriteString(`<p class="muted">Register <code>POST /webhooks/ecomdrive</code> (order status) and <code>POST /webhooks/autocall</code> in EcomDrive with the secrets from Settings. Signature = HMAC-SHA256 of <code>&lt;timestamp&gt;.&lt;rawBody&gt;</code>; duplicates deduped by event id.</p>`)
	if len(events) == 0 {
		b.WriteString(`<div class="card">No events received yet.</div>`)
	}
	for _, e := range events {
		b.WriteString(fmt.Sprintf(`<div class="card"><h2>%s</h2><p class="muted">%s · %s · id %s</p><pre>%s</pre></div>`,
			html.EscapeString(e.Type), html.EscapeString(e.Source),
			e.ReceivedAt.Format("2006-01-02 15:04:05"), html.EscapeString(e.ID), pretty(e.Payload)))
	}
	return layout(r, "Webhook Events", b.String())
}

func OTP(r *web.Request) *web.Response {
	body := `<h1>SiteDrive OTP SMS</h1>
<div class="err">Real mode-এ এটা আসল SMS balance থেকে কাটবে। Mock mode-এ কিছু পাঠায় না।</div>
<div class="card"><form method="POST" action="/otp">` + csrf(r) + `
<label>Phone (01XXXXXXXXX)</label><input name="phone" required placeholder="01712345678">
<label>Message (1–320 chars)</label><textarea name="message" required placeholder="(My Store) Your OTP code is 123456"></textarea>
<button type="submit">Send OTP</button></form></div>`
	return layout(r, "OTP SMS", body)
}

type otpForm struct {
	Phone   string `json:"phone"`
	Message string `json:"message"`
}

func SendOTP(r *web.Request) *web.Response {
	form, err := r.Bind[otpForm]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := clientOrErr(r)
	if err != nil {
		return layout(r, "OTP SMS", errBox(err))
	}
	res, err := c.SendOTP(ctx(r), form.Phone, form.Message)
	raw, _ := json.Marshal(res)
	return layout(r, "OTP SMS", `<h1>SiteDrive OTP SMS</h1>`+resultCard("OTP result", raw, err))
}

func Autocall(r *web.Request) *web.Response {
	body := `<h1>WooCommerce Auto Call — verify order</h1>
<div class="card"><form method="POST" action="/autocall">` + csrf(r) + `
<label>Integration ID</label><input name="integration_id" required placeholder="integration id">
<label>External order ID</label><input name="external_order_id" required placeholder="1001">
<label>Customer name</label><input name="name">
<label>Phone</label><input name="phone" placeholder="01712345678">
<label>Address</label><input name="address">
<label>Grand total (BDT)</label><input name="grand_total" type="number" step="any">
<button type="submit">Verify order</button></form></div>`
	return layout(r, "Auto Call", body)
}

type autocallForm struct {
	IntegrationID   string  `json:"integration_id"`
	ExternalOrderID string  `json:"external_order_id"`
	Name            string  `json:"name"`
	Phone           string  `json:"phone"`
	Address         string  `json:"address"`
	GrandTotal      float64 `json:"grand_total"`
}

func VerifyAutocall(r *web.Request) *web.Response {
	form, err := r.Bind[autocallForm]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := clientOrErr(r)
	if err != nil {
		return layout(r, "Auto Call", errBox(err))
	}
	payload := map[string]any{
		"externalOrderId": form.ExternalOrderID,
		"orderNumber":     form.ExternalOrderID,
		"customer":        map[string]any{"name": form.Name, "phone": form.Phone},
		"shipping":        map[string]any{"address1": form.Address, "country": "BD"},
		"totals":          map[string]any{"grandTotal": form.GrandTotal},
		"payment":         map[string]any{"method": "cod", "methodTitle": "Cash on Delivery"},
	}
	raw, err := c.VerifyWooOrder(ctx(r), form.IntegrationID, payload)
	return layout(r, "Auto Call", `<h1>WooCommerce Auto Call</h1>`+resultCard("Verify result", raw, err))
}
