package ui

import (
	"fmt"
	"inventory-app/internal/models"
	"inventory-app/internal/store"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func MakeBilling(win fyne.Window) fyne.CanvasObject {
	s := store.GlobalStore
	prods := s.GetProducts()
	prodNames := make([]string, len(prods))
	for i, p := range prods {
		prodNames[i] = p.Name
	}

	// ── Invoice header ────────────────────────────────────────────────────
	custEntry := widget.NewEntry()
	custEntry.SetPlaceHolder("Customer name / Walk-in")
	billTypeSelect := widget.NewSelect([]string{"B2C", "B2B"}, nil)
	billTypeSelect.SetSelected("B2C")
	paySelect := widget.NewSelect([]string{"Cash", "UPI", "Credit", "Partial"}, nil)
	paySelect.SetSelected("Cash")

	// ── Item form ─────────────────────────────────────────────────────────
	prodSelect := widget.NewSelect(prodNames, nil)
	qtyEntry := widget.NewEntry()
	qtyEntry.SetPlaceHolder("Qty")
	rateEntry := widget.NewEntry()
	rateEntry.SetPlaceHolder("Rate ₹")

	prodSelect.OnChanged = func(name string) {
		for _, p := range prods {
			if p.Name == name {
				rateEntry.SetText(fmt.Sprintf("%.0f", p.SaleRate))
				return
			}
		}
	}

	// ── Pending items ─────────────────────────────────────────────────────
	type billItem struct {
		ProductID, BatchID string
		Qty                int
		Rate               float64
	}
	var billItems []billItem

	subLbl := widget.NewLabel("Subtotal: ₹0.00")
	taxLbl := widget.NewLabel("GST (5%): ₹0.00")
	totalLbl := widget.NewLabelWithStyle("TOTAL:  ₹0.00", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	refreshSummary := func() {
		var sub float64
		for _, it := range billItems {
			sub += float64(it.Qty) * it.Rate
		}
		tax := sub * 0.05
		total := sub + tax
		subLbl.SetText(fmt.Sprintf("Subtotal: ₹%.2f", sub))
		taxLbl.SetText(fmt.Sprintf("GST (5%%): ₹%.2f", tax))
		totalLbl.SetText(fmt.Sprintf("TOTAL:  ₹%.2f", total))
	}

	itemHeaders := []string{"Product", "Batch", "Qty", "Rate ₹", "Amount ₹"}
	getItemData := func() [][]string {
		rows := make([][]string, len(billItems))
		for i, it := range billItems {
			rows[i] = []string{s.GetProductName(it.ProductID), it.BatchID,
				strconv.Itoa(it.Qty), fmt.Sprintf("%.0f", it.Rate),
				fmt.Sprintf("%.0f", float64(it.Qty)*it.Rate)}
		}
		return rows
	}
	itemTable := newTable(itemHeaders, getItemData)
	itemTable.SetColumnWidth(0, 200)
	itemTable.SetColumnWidth(1, 100)
	itemTable.SetColumnWidth(2, 55)
	itemTable.SetColumnWidth(3, 80)
	itemTable.SetColumnWidth(4, 90)


	addItemBtn := widget.NewButton("＋ Add Item", func() {
		if prodSelect.Selected == "" {
			dialog.ShowError(fmt.Errorf("Select a product"), win)
			return
		}
		qty, e1 := strconv.Atoi(strings.TrimSpace(qtyEntry.Text))
		rate, e2 := strconv.ParseFloat(strings.TrimSpace(rateEntry.Text), 64)
		if e1 != nil || qty <= 0 || e2 != nil || rate <= 0 {
			dialog.ShowError(fmt.Errorf("Enter valid quantity and rate"), win)
			return
		}
		pid := ""
		bid := "STK"
		for _, p := range prods {
			if p.Name == prodSelect.Selected {
				pid = p.ID
				if bb := s.GetBatchesForProduct(p.ID); len(bb) > 0 {
					bid = bb[0].BatchNo
				}
				break
			}
		}
		billItems = append(billItems, billItem{pid, bid, qty, rate})
		itemTable.Refresh()
		refreshSummary()
		qtyEntry.SetText("")
	})
	addItemBtn.Importance = widget.MediumImportance

	// ── Save Invoice ──────────────────────────────────────────────────────
	var invTable *widget.Table
	saveBtn := widget.NewButton("💾 Create Invoice", func() {
		cust := strings.TrimSpace(custEntry.Text)
		if cust == "" {
			dialog.ShowError(fmt.Errorf("Customer name is required"), win)
			return
		}
		if len(billItems) == 0 {
			dialog.ShowError(fmt.Errorf("Add at least one item"), win)
			return
		}

		var sub float64
		items := make([]models.InvoiceItem, len(billItems))
		for i, it := range billItems {
			items[i] = models.InvoiceItem{ProductID: it.ProductID, BatchID: it.BatchID, Quantity: it.Qty, Rate: it.Rate}
			sub += float64(it.Qty) * it.Rate
		}
		total := sub * 1.05
		paid := 0.0
		if paySelect.Selected == "Cash" || paySelect.Selected == "UPI" {
			paid = total
		}

		invNo := fmt.Sprintf("INV-2026-%03d", len(s.GetInvoices())+1)
		s.AddInvoice(models.Invoice{
			ID: fmt.Sprintf("INV%03d", len(s.GetInvoices())+1), InvoiceNo: invNo, Date: time.Now(),
			Customer: cust, BillType: billTypeSelect.Selected, PaymentType: paySelect.Selected,
			TotalAmount: total, PaidAmount: paid, Items: items,
		})
		billItems = nil
		itemTable.Refresh()
		refreshSummary()
		custEntry.SetText("")
		invTable.Refresh()
		dialog.ShowInformation("✓ Invoice Created", invNo+" created for "+cust, win)
	})
	saveBtn.Importance = widget.HighImportance

	// ── Invoice History ────────────────────────────────────────────────────
	invHeaders := []string{"Invoice No", "Date", "Customer", "Type", "Total ₹", "Paid ₹", "Due ₹"}
	getInvData := func() [][]string {
		invs := s.GetInvoices()
		rows := make([][]string, len(invs))
		for i, inv := range invs {
			due := inv.TotalAmount - inv.PaidAmount
			rows[i] = []string{inv.InvoiceNo, inv.Date.Format("02 Jan 06"),
				inv.Customer, inv.BillType,
				fmt.Sprintf("₹%.0f", inv.TotalAmount), fmt.Sprintf("₹%.0f", inv.PaidAmount),
				fmt.Sprintf("₹%.0f", due)}
		}
		return rows
	}
	invTable = newTable(invHeaders, getInvData)
	invTable.SetColumnWidth(0, 120)
	invTable.SetColumnWidth(1, 85)
	invTable.SetColumnWidth(2, 170)
	invTable.SetColumnWidth(3, 55)
	invTable.SetColumnWidth(4, 85)
	invTable.SetColumnWidth(5, 85)
	invTable.SetColumnWidth(6, 85)


	// ── Stats ────────────────────────────────────────────────────────────
	invs := s.GetInvoices()
	var totalSales, totalPaid, totalDue float64
	for _, inv := range invs {
		totalSales += inv.TotalAmount
		totalPaid += inv.PaidAmount
		due := inv.TotalAmount - inv.PaidAmount
		if due > 0 {
			totalDue += due
		}
	}

	statsRow := container.NewGridWithColumns(4,
		statCard("Total Sales", fmt.Sprintf("₹%.0f", totalSales), colGreen),
		statCard("Total Paid", fmt.Sprintf("₹%.0f", totalPaid), colBlue),
		statCard("Outstanding", fmt.Sprintf("₹%.0f", totalDue), colRed),
		statCard("Total Invoices", fmt.Sprintf("%d", len(invs)), colIndigo),
	)

	headerForm := widget.NewForm(
		widget.NewFormItem("Customer *", custEntry),
		widget.NewFormItem("Bill Type", billTypeSelect),
		widget.NewFormItem("Payment", paySelect),
	)
	itemForm := container.NewGridWithColumns(3, prodSelect, qtyEntry, rateEntry)
	summary := container.NewVBox(subLbl, taxLbl, totalLbl)

	return container.NewVScroll(container.NewVBox(
		pageHeader("Billing / Invoice", "Create invoices and track sales"),
		widget.NewLabel(""),
		statsRow,
		widget.NewLabel(""),
		widget.NewCard("📝 Customer & Payment", "", headerForm),
		widget.NewCard("📦 Add Items", "",
			container.NewVBox(itemForm, container.NewHBox(addItemBtn, layout.NewSpacer()))),
		widget.NewCard("📋 Bill Items", "", container.NewScroll(itemTable)),
		widget.NewCard("💰 Summary", "", container.NewHBox(summary, layout.NewSpacer(), saveBtn)),
		widget.NewSeparator(),
		widget.NewCard("📑 Invoice History", "", container.NewScroll(invTable)),
	))
}
