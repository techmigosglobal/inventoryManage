package ui

import (
"fmt"
"inventory-app/internal/store"
"strings"
"time"

"fyne.io/fyne/v2"
"fyne.io/fyne/v2/container"
"fyne.io/fyne/v2/widget"
)

func MakeDashboard(_ fyne.Window) fyne.CanvasObject {
s := store.GlobalStore

godownVal := s.GetGodownStockValue()
shopVal := s.GetShopStockValue()
receivable := s.GetTotalReceivable()
payable := s.GetTotalPayable()
todaySales := s.GetTodaySales()
todayExp := s.GetTodayExpenses()
lowCount := len(s.GetLowStockProducts())
expiringCount := len(s.GetExpiringBatches(30))

row1 := container.NewGridWithColumns(4,
statCard("Godown Stock Value", fmt.Sprintf("₹%.0f", godownVal), colIndigo),
statCard("Shop Stock Value", fmt.Sprintf("₹%.0f", shopVal), colTeal),
statCard("Expiring (30d)", fmt.Sprintf("%d Batches", expiringCount), colOrange),
statCard("Low Stock Items", fmt.Sprintf("%d Products", lowCount), colRed),
)
row2 := container.NewGridWithColumns(4,
statCard("Total Receivable", fmt.Sprintf("₹%.0f", receivable), colBlue),
statCard("Total Payable", fmt.Sprintf("₹%.0f", payable), colPurple),
statCard("Today's Sales", fmt.Sprintf("₹%.0f", todaySales), colGreen),
statCard("Today's Expenses", fmt.Sprintf("₹%.0f", todayExp), colGray),
)

// Replenishment suggestions
lowProds := s.GetLowStockProducts()
var replLines []string
for _, p := range lowProds {
shopQty := s.GetShopQty(p.ID)
need := p.IdealShopStock - shopQty
if need > 0 {
replLines = append(replLines, fmt.Sprintf("• %s — Shop: %d | Suggest transfer: %d units", p.Name, shopQty, need))
}
}
if len(replLines) == 0 {
replLines = []string{"All shop stocks are adequate."}
}
replCard := widget.NewCard("Replenishment Suggestions", "",
widget.NewLabel(strings.Join(replLines, "\n")))

// Expiry alerts
expBatches := s.GetExpiringBatches(30)
var expLines []string
for _, b := range expBatches {
prod := s.FindProductByID(b.ProductID)
name := b.BatchNo
if prod != nil {
name = prod.Name
}
days := int(time.Until(b.ExpiryDate).Hours() / 24)
if days <= 0 {
expLines = append(expLines, fmt.Sprintf("• %s [%s] — EXPIRED", name, b.BatchNo))
} else {
expLines = append(expLines, fmt.Sprintf("• %s [%s] — expires in %d days", name, b.BatchNo, days))
}
}
if len(expLines) == 0 {
expLines = []string{"No batches expiring in the next 30 days."}
}
expiryCard := widget.NewCard("Expiry Alerts", "",
widget.NewLabel(strings.Join(expLines, "\n")))

alertRow := container.NewGridWithColumns(2, replCard, expiryCard)

// Recent Activity
purchases := s.GetPurchases()
invoices := s.GetInvoices()
transfers := s.GetTransfers()
var activity []string
for i := len(purchases) - 1; i >= 0 && len(activity) < 3; i-- {
p := purchases[i]
activity = append(activity, fmt.Sprintf("%s  Purchase %s from %s — ₹%.0f (%s)",
p.Date.Format("02 Jan"), p.PurchaseNo, p.Vendor, p.TotalAmount, p.PaymentStatus))
}
for i := len(invoices) - 1; i >= 0 && len(activity) < 6; i-- {
inv := invoices[i]
activity = append(activity, fmt.Sprintf("%s  Invoice %s for %s — ₹%.0f (%s)",
inv.Date.Format("02 Jan"), inv.InvoiceNo, inv.Customer, inv.TotalAmount, inv.PaymentType))
}
for i := len(transfers) - 1; i >= 0 && len(activity) < 8; i-- {
t := transfers[i]
activity = append(activity, fmt.Sprintf("%s  Transfer %s — %s → %s [%s]",
t.Date.Format("02 Jan"), t.TransferNo, t.From, t.To, t.Status))
}
activityCard := widget.NewCard("Recent Activity", "",
widget.NewLabel(strings.Join(activity, "\n")))

return container.NewVScroll(
container.NewVBox(
pageHeader("Dashboard", "Live business overview — "+time.Now().Format("02 Jan 2006")),
row1, row2, alertRow, activityCard,
),
)
}
