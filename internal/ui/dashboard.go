package ui

import (
	"fmt"
	"inventory-app/internal/store"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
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

	// ── KPI Row 1 ───────────────────────────────────────────────────────
	row1 := container.NewGridWithColumns(4,
		statCard("Godown Stock Value", fmt.Sprintf("₹%.0f", godownVal), colIndigo),
		statCard("Shop Stock Value", fmt.Sprintf("₹%.0f", shopVal), colTeal),
		statCard("Expiring Soon (30d)", fmt.Sprintf("%d Batches", expiringCount), colOrange),
		statCard("Low Stock Items", fmt.Sprintf("%d Products", lowCount), colRed),
	)

	// ── KPI Row 2 ───────────────────────────────────────────────────────
	row2 := container.NewGridWithColumns(4,
		statCard("Total Receivable", fmt.Sprintf("₹%.0f", receivable), colBlue),
		statCard("Total Payable", fmt.Sprintf("₹%.0f", payable), colPurple),
		statCard("Today's Sales", fmt.Sprintf("₹%.0f", todaySales), colGreen),
		statCard("Today's Expenses", fmt.Sprintf("₹%.0f", todayExp), colGray),
	)

	// ── Replenishment suggestions ────────────────────────────────────────
	lowProds := s.GetLowStockProducts()
	var replLines []string
	for _, p := range lowProds {
		shopQty := s.GetShopQty(p.ID)
		need := p.IdealShopStock - shopQty
		if need > 0 {
			replLines = append(replLines, fmt.Sprintf("→ %s — Shop: %d | Suggest transfer: %d units", p.Name, shopQty, need))
		}
	}
	if len(replLines) == 0 {
		replLines = []string{"✓ All shop stocks are adequate — no replenishment needed."}
	}
	replCard := widget.NewCard("📦 Replenishment Suggestions", fmt.Sprintf("%d items need attention", len(lowProds)),
		widget.NewLabel(strings.Join(replLines, "\n")))

	// ── Expiry alerts ────────────────────────────────────────────────────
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
			expLines = append(expLines, fmt.Sprintf("⚠ %s [%s] — EXPIRED", name, b.BatchNo))
		} else {
			expLines = append(expLines, fmt.Sprintf("⚠ %s [%s] — expires in %d days", name, b.BatchNo, days))
		}
	}
	if len(expLines) == 0 {
		expLines = []string{"✓ No batches expiring in the next 30 days."}
	}
	expiryCard := widget.NewCard("⏰ Expiry Alerts", fmt.Sprintf("%d batches require attention", len(expBatches)),
		widget.NewLabel(strings.Join(expLines, "\n")))

	alertRow := container.NewGridWithColumns(2, replCard, expiryCard)

	// ── Recent Activity ──────────────────────────────────────────────────
	purchases := s.GetPurchases()
	invoices := s.GetInvoices()
	transfers := s.GetTransfers()

	var activityLines []string
	// Last 3 purchases
	for i := len(purchases) - 1; i >= 0 && len(activityLines) < 3; i-- {
		p := purchases[i]
		activityLines = append(activityLines, fmt.Sprintf("  📥  %s  Purchase %s from %s — ₹%.0f (%s)",
			p.Date.Format("02 Jan"), p.PurchaseNo, p.Vendor, p.TotalAmount, p.PaymentStatus))
	}
	// Last 3 invoices
	for i := len(invoices) - 1; i >= 0 && len(activityLines) < 6; i-- {
		inv := invoices[i]
		activityLines = append(activityLines, fmt.Sprintf("  🧾  %s  Invoice %s for %s — ₹%.0f (%s)",
			inv.Date.Format("02 Jan"), inv.InvoiceNo, inv.Customer, inv.TotalAmount, inv.PaymentType))
	}
	// Last 2 transfers
	for i := len(transfers) - 1; i >= 0 && len(activityLines) < 8; i-- {
		t := transfers[i]
		activityLines = append(activityLines, fmt.Sprintf("  🚚  %s  Transfer %s — %s → %s [%s]",
			t.Date.Format("02 Jan"), t.TransferNo, t.From, t.To, t.Status))
	}
	if len(activityLines) == 0 {
		activityLines = []string{"No recent activity recorded."}
	}

	activityCard := widget.NewCard("📋 Recent Activity", "Latest transactions and movements",
		widget.NewLabel(strings.Join(activityLines, "\n")))

	// ── Quick Stats ──────────────────────────────────────────────────────
	totalProducts := len(s.GetProducts())
	totalInvoices := len(s.GetInvoices())
	totalExpenses := len(s.GetExpenses())
	totalTransfers := len(s.GetTransfers())

	quickStatsBg := canvas.NewRectangle(colGrayBg)
	quickStatsBg.SetMinSize(fyne.NewSize(0, 0))

	quickStats := container.NewGridWithColumns(4,
		accentCard("Products", fmt.Sprintf("%d", totalProducts), "registered items", colBlue),
		accentCard("Invoices", fmt.Sprintf("%d", totalInvoices), "total invoices", colGreen),
		accentCard("Expenses", fmt.Sprintf("%d", totalExpenses), "recorded expenses", colRed),
		accentCard("Transfers", fmt.Sprintf("%d", totalTransfers), "stock movements", colIndigo),
	)

	quickStatsCard := widget.NewCard("📊 Quick Statistics", "",
		container.NewStack(quickStatsBg, quickStats))

	// ── Assemble ─────────────────────────────────────────────────────────
	return container.NewVScroll(
		container.NewVBox(
			pageHeader("Dashboard", fmt.Sprintf("Live business overview — %s", time.Now().Format("02 January 2006"))),
			widget.NewLabel(""),
			row1,
			widget.NewLabel(""),
			row2,
			widget.NewLabel(""),
			alertRow,
			widget.NewLabel(""),
			container.NewGridWithColumns(2, quickStatsCard, activityCard),
		),
	)
}
