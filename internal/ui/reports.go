package ui

import (
	"fmt"
	"inventory-app/internal/store"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func MakeReports(_ fyne.Window) fyne.CanvasObject {
	s := store.GlobalStore

	// ── P&L Summary (top) ────────────────────────────────────────────────
	var totalSales, totalExp, totalPurchases float64
	for _, inv := range s.GetInvoices() {
		totalSales += inv.TotalAmount
	}
	for _, e := range s.GetExpenses() {
		totalExp += e.Amount
	}
	for _, p := range s.GetPurchases() {
		totalPurchases += p.TotalAmount
	}
	grossProfit := totalSales - totalPurchases
	netProfit := grossProfit - totalExp

	plCard := widget.NewCard("📊 Profit & Loss Summary", "",
		container.NewVBox(
			labelPair("Total Sales", fmt.Sprintf("₹%.2f", totalSales)),
			labelPair("Total Purchases", fmt.Sprintf("₹%.2f", totalPurchases)),
			labelPair("Gross Profit", fmt.Sprintf("₹%.2f", grossProfit)),
			labelPair("Total Expenses", fmt.Sprintf("₹%.2f", totalExp)),
			widget.NewSeparator(),
			container.NewHBox(
				widget.NewLabelWithStyle("Net Profit: ", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				widget.NewLabelWithStyle(fmt.Sprintf("₹%.2f", netProfit), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			),
		),
	)

	// ── Stock Balance ─────────────────────────────────────────────────────
	stockHeaders := []string{"Product", "Category", "Godown Qty", "Shop Qty", "Total Qty", "Stock Value ₹"}
	getStockData := func() [][]string {
		prods := s.GetProducts()
		rows := make([][]string, len(prods))
		for i, p := range prods {
			gQty := s.GetGodownQty(p.ID)
			shQty := s.GetShopQty(p.ID)
			val := float64(gQty)*p.PurchaseRate + float64(shQty)*p.SaleRate
			rows[i] = []string{p.Name, p.Category,
				fmt.Sprintf("%d", gQty), fmt.Sprintf("%d", shQty),
				fmt.Sprintf("%d", gQty+shQty), fmt.Sprintf("₹%.0f", val)}
		}
		return rows
	}
	stockTable := newTable(stockHeaders, getStockData)
	stockTable.SetColumnWidth(0, 200)
	stockTable.SetColumnWidth(1, 90)
	stockTable.SetColumnWidth(2, 90)
	stockTable.SetColumnWidth(3, 85)
	stockTable.SetColumnWidth(4, 85)
	stockTable.SetColumnWidth(5, 110)


	// ── Sales Report ─────────────────────────────────────────────────────
	salesHeaders := []string{"Invoice No", "Date", "Customer", "Bill Type", "Total ₹", "Paid ₹", "Due ₹", "Status"}
	getSalesData := func() [][]string {
		invs := s.GetInvoices()
		rows := make([][]string, len(invs))
		for i, inv := range invs {
			due := inv.TotalAmount - inv.PaidAmount
			status := "Paid"
			if due > 0 {
				if inv.PaidAmount > 0 {
					status = "Partial"
				} else {
					status = "Credit"
				}
			}
			rows[i] = []string{inv.InvoiceNo, inv.Date.Format("02 Jan"),
				inv.Customer, inv.BillType,
				fmt.Sprintf("₹%.0f", inv.TotalAmount), fmt.Sprintf("₹%.0f", inv.PaidAmount),
				fmt.Sprintf("₹%.0f", due), status}
		}
		return rows
	}
	salesTable := newTable(salesHeaders, getSalesData)
	salesTable.SetColumnWidth(0, 115)
	salesTable.SetColumnWidth(1, 80)
	salesTable.SetColumnWidth(2, 150)
	salesTable.SetColumnWidth(3, 60)
	salesTable.SetColumnWidth(4, 80)
	salesTable.SetColumnWidth(5, 80)
	salesTable.SetColumnWidth(6, 75)
	salesTable.SetColumnWidth(7, 75)


	// ── Purchase Report ───────────────────────────────────────────────────
	purHeaders := []string{"PO No", "Date", "Vendor", "Invoice", "Total ₹", "Paid ₹", "Pending ₹", "Status"}
	getPurData := func() [][]string {
		purs := s.GetPurchases()
		rows := make([][]string, len(purs))
		for i, p := range purs {
			pending := p.TotalAmount - p.PaidAmount
			rows[i] = []string{p.PurchaseNo, p.Date.Format("02 Jan"),
				p.Vendor, p.InvoiceNo,
				fmt.Sprintf("₹%.0f", p.TotalAmount), fmt.Sprintf("₹%.0f", p.PaidAmount),
				fmt.Sprintf("₹%.0f", pending), p.PaymentStatus}
		}
		return rows
	}
	purTable := newTable(purHeaders, getPurData)
	purTable.SetColumnWidth(0, 115)
	purTable.SetColumnWidth(1, 80)
	purTable.SetColumnWidth(2, 140)
	purTable.SetColumnWidth(3, 85)
	purTable.SetColumnWidth(4, 80)
	purTable.SetColumnWidth(5, 80)
	purTable.SetColumnWidth(6, 85)
	purTable.SetColumnWidth(7, 75)


	// ── Expense Report ────────────────────────────────────────────────────
	expHeaders := []string{"Date", "Category", "Paid To", "Amount ₹", "Mode"}
	getExpData := func() [][]string {
		exps := s.GetExpenses()
		rows := make([][]string, len(exps))
		for i, e := range exps {
			rows[i] = []string{e.Date.Format("02 Jan"), e.Category, e.PaidTo,
				fmt.Sprintf("₹%.0f", e.Amount), e.PaymentMode}
		}
		return rows
	}
	expTable := newTable(expHeaders, getExpData)
	expTable.SetColumnWidth(0, 80)
	expTable.SetColumnWidth(1, 130)
	expTable.SetColumnWidth(2, 180)
	expTable.SetColumnWidth(3, 90)
	expTable.SetColumnWidth(4, 120)


	// ── Expiry Report ─────────────────────────────────────────────────────
	expiryHeaders := []string{"Product", "Batch No", "Expiry Date", "Days Left", "Location", "Qty"}
	getExpiryData := func() [][]string {
		batches := s.GetExpiringBatches(60)
		var rows [][]string
		for _, b := range batches {
			p := s.FindProductByID(b.ProductID)
			if p == nil {
				continue
			}
			days := int(time.Until(b.ExpiryDate).Hours() / 24)
			loc := "Godown"
			qty := s.GetGodownQty(p.ID)
			if shopQ := s.GetShopQty(p.ID); shopQ > 0 {
				loc = "Both"
				qty += shopQ
			}
			daysStr := fmt.Sprintf("%d days", days)
			if days <= 0 {
				daysStr = "⚠ EXPIRED"
			} else if days <= 7 {
				daysStr = fmt.Sprintf("⚠ %d days", days)
			}
			rows = append(rows, []string{p.Name, b.BatchNo, b.ExpiryDate.Format("02 Jan 2006"),
				daysStr, loc, fmt.Sprintf("%d", qty)})
		}
		return rows
	}
	expiryTable := newTable(expiryHeaders, getExpiryData)
	expiryTable.SetColumnWidth(0, 200)
	expiryTable.SetColumnWidth(1, 100)
	expiryTable.SetColumnWidth(2, 110)
	expiryTable.SetColumnWidth(3, 100)
	expiryTable.SetColumnWidth(4, 80)
	expiryTable.SetColumnWidth(5, 60)


	// ── Stats row ────────────────────────────────────────────────────────
	stockItems := len(s.GetAllStock())

	statsRow := container.NewGridWithColumns(4,
		statCard("Total Revenue", fmt.Sprintf("₹%.0f", totalSales), colGreen),
		statCard("Total Expenses", fmt.Sprintf("₹%.0f", totalExp), colRed),
		statCard("Net Profit", fmt.Sprintf("₹%.0f", netProfit), colIndigo),
		statCard("Data Records", fmt.Sprintf("%d items", stockItems), colBlue),
	)

	return container.NewVScroll(container.NewVBox(
		pageHeader("Reports", fmt.Sprintf("Business analytics and performance overview — %s", time.Now().Format("Jan 2006"))),
		widget.NewLabel(""),
		statsRow,
		widget.NewLabel(""),
		plCard,
		widget.NewLabel(""),
		widget.NewCard("📦 Stock Balance Report", "", stockTable),
		widget.NewCard("🧾 Sales / Invoice Register", "", salesTable),
		widget.NewCard("📥 Purchase Register", "", purTable),
		widget.NewCard("💸 Expense Ledger", "", expTable),
		widget.NewCard("⏰ Expiry Alerts (next 60 days)", "", expiryTable),
	))
}
