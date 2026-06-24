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

func MakePurchase(win fyne.Window) fyne.CanvasObject {
	s := store.GlobalStore
	prods := s.GetProducts()

	prodNames := make([]string, len(prods))
	for i, p := range prods {
		prodNames[i] = p.Name
	}

	// ── Header fields ────────────────────────────────────────────────────
	vendorEntry := widget.NewEntry()
	vendorEntry.SetPlaceHolder("Vendor name")
	invNoEntry := widget.NewEntry()
	invNoEntry.SetPlaceHolder("Vendor invoice no.")
	paySelect := widget.NewSelect([]string{"Paid", "Credit", "Partial"}, nil)
	paySelect.SetSelected("Paid")
	paidEntry := widget.NewEntry()
	paidEntry.SetPlaceHolder("0.00")

	// ── Item form fields ─────────────────────────────────────────────────
	prodSelect := widget.NewSelect(prodNames, nil)
	batchEntry := widget.NewEntry()
	batchEntry.SetPlaceHolder("Batch number")
	qtyEntry := widget.NewEntry()
	qtyEntry.SetPlaceHolder("Qty")
	rateEntry := widget.NewEntry()
	rateEntry.SetPlaceHolder("Rate ₹")

	prodSelect.OnChanged = func(name string) {
		for _, p := range prods {
			if p.Name == name {
				rateEntry.SetText(fmt.Sprintf("%.0f", p.PurchaseRate))
				return
			}
		}
	}

	// ── Pending items list ───────────────────────────────────────────────
	type pendingItem struct {
		ProductID, BatchNo string
		Qty                int
		Rate               float64
	}
	var pendingItems []pendingItem
	totalLbl := widget.NewLabelWithStyle("Total: ₹0.00", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	refreshTotal := func() {
		var t float64
		for _, it := range pendingItems {
			t += float64(it.Qty) * it.Rate
		}
		totalLbl.SetText(fmt.Sprintf("Total: ₹%.2f", t))
	}

	itemHeaders := []string{"Product", "Batch", "Qty", "Rate ₹", "Amount ₹"}
	getItemData := func() [][]string {
		rows := make([][]string, len(pendingItems))
		for i, it := range pendingItems {
			rows[i] = []string{s.GetProductName(it.ProductID), it.BatchNo,
				strconv.Itoa(it.Qty), fmt.Sprintf("%.0f", it.Rate),
				fmt.Sprintf("%.0f", float64(it.Qty)*it.Rate)}
		}
		return rows
	}
	itemTable := newTable(itemHeaders, getItemData)
	itemTable.SetColumnWidth(0, 200)
	itemTable.SetColumnWidth(1, 100)
	itemTable.SetColumnWidth(2, 60)
	itemTable.SetColumnWidth(3, 80)
	itemTable.SetColumnWidth(4, 90)

	addItemBtn := widget.NewButton("＋ Add Item", func() {
		if prodSelect.Selected == "" {
			dialog.ShowError(fmt.Errorf("Select a product first"), win)
			return
		}
		qty, err := strconv.Atoi(strings.TrimSpace(qtyEntry.Text))
		if err != nil || qty <= 0 {
			dialog.ShowError(fmt.Errorf("Enter a valid quantity"), win)
			return
		}
		rate, err2 := strconv.ParseFloat(strings.TrimSpace(rateEntry.Text), 64)
		if err2 != nil || rate <= 0 {
			dialog.ShowError(fmt.Errorf("Enter a valid rate"), win)
			return
		}
		pid := ""
		for _, p := range prods {
			if p.Name == prodSelect.Selected {
				pid = p.ID
				break
			}
		}
		pendingItems = append(pendingItems, pendingItem{pid, strings.TrimSpace(batchEntry.Text), qty, rate})
		itemTable.Refresh()
		refreshTotal()
		qtyEntry.SetText("")
		batchEntry.SetText("")
	})
	addItemBtn.Importance = widget.MediumImportance

	// ── Save Purchase ────────────────────────────────────────────────────
	var histTable *widget.Table
	saveBtn := widget.NewButton("💾 Save Purchase", func() {
		if strings.TrimSpace(vendorEntry.Text) == "" {
			dialog.ShowError(fmt.Errorf("Vendor name is required"), win)
			return
		}
		if len(pendingItems) == 0 {
			dialog.ShowError(fmt.Errorf("Add at least one item"), win)
			return
		}
		var total float64
		items := make([]models.PurchaseItem, len(pendingItems))
		for i, it := range pendingItems {
			items[i] = models.PurchaseItem{ProductID: it.ProductID, BatchNo: it.BatchNo, Quantity: it.Qty, PurchaseRate: it.Rate}
			total += float64(it.Qty) * it.Rate
		}
		paid, _ := strconv.ParseFloat(strings.TrimSpace(paidEntry.Text), 64)
		if paySelect.Selected == "Paid" {
			paid = total
		}
		poNo := fmt.Sprintf("PO-2026-%03d", len(s.GetPurchases())+1)
		s.AddPurchase(models.Purchase{
			ID: fmt.Sprintf("PO%03d", len(s.GetPurchases())+1), PurchaseNo: poNo, Date: time.Now(),
			Vendor: strings.TrimSpace(vendorEntry.Text), InvoiceNo: strings.TrimSpace(invNoEntry.Text),
			PaymentStatus: paySelect.Selected, TotalAmount: total, PaidAmount: paid, Items: items,
		})
		// ── Add stock to Godown: create Batch + Stock for each item ──────
		for i, it := range items {
			batchID := fmt.Sprintf("BPO-%s-%d", poNo, i)
			batchNo := it.BatchNo
			if batchNo == "" {
				batchNo = fmt.Sprintf("BATCH-%s-%d", poNo, i)
			}
			s.AddBatch(models.Batch{
				ID:           batchID,
				ProductID:    it.ProductID,
				BatchNo:      batchNo,
				MFGDate:      time.Now(),
				ExpiryDate:   time.Now().AddDate(0, 6, 0), // 6 month default expiry
				PurchaseRate: it.PurchaseRate,
				SaleRate:     it.PurchaseRate * 1.2, // 20% margin default
			})
			s.MoveStock(it.ProductID, batchID, "", "Godown", it.Quantity)
		}
		pendingItems = nil
		itemTable.Refresh()
		refreshTotal()
		vendorEntry.SetText("")
		invNoEntry.SetText("")
		paidEntry.SetText("")
		histTable.Refresh()
		dialog.ShowInformation("✓ Saved", "Purchase "+poNo+" saved and stock added to Godown!", win)
	})
	saveBtn.Importance = widget.HighImportance

	// ── History table ────────────────────────────────────────────────────
	histHeaders := []string{"PO No", "Date", "Vendor", "Invoice", "Total ₹", "Status"}
	getHistData := func() [][]string {
		pList := s.GetPurchases()
		rows := make([][]string, len(pList))
		for i, p := range pList {
			rows[i] = []string{p.PurchaseNo, p.Date.Format("02 Jan 06"),
				p.Vendor, p.InvoiceNo, fmt.Sprintf("%.0f", p.TotalAmount), badgeText(p.PaymentStatus)}
		}
		return rows
	}
	histTable = newTable(histHeaders, getHistData)
	histTable.SetColumnWidth(0, 120)
	histTable.SetColumnWidth(1, 90)
	histTable.SetColumnWidth(2, 160)
	histTable.SetColumnWidth(3, 90)
	histTable.SetColumnWidth(4, 100)
	histTable.SetColumnWidth(5, 100)

	// ── Stats ────────────────────────────────────────────────────────────
	pList := s.GetPurchases()
	var totalPurchased, totalPaid, totalPending float64
	for _, p := range pList {
		totalPurchased += p.TotalAmount
		totalPaid += p.PaidAmount
		totalPending += p.TotalAmount - p.PaidAmount
	}

	statsRow := container.NewGridWithColumns(4,
		statCard("Total Purchases", fmt.Sprintf("₹%.0f", totalPurchased), colIndigo),
		statCard("Total Paid", fmt.Sprintf("₹%.0f", totalPaid), colGreen),
		statCard("Pending Amount", fmt.Sprintf("₹%.0f", totalPending), colOrange),
		statCard("Purchase Orders", fmt.Sprintf("%d", len(pList)), colBlue),
	)

	// ── Layout ───────────────────────────────────────────────────────────
	headerForm := widget.NewForm(
		widget.NewFormItem("Vendor *", vendorEntry),
		widget.NewFormItem("Invoice No", invNoEntry),
		widget.NewFormItem("Payment", paySelect),
		widget.NewFormItem("Paid Amount ₹", paidEntry),
	)

	itemForm := container.NewGridWithColumns(4, prodSelect, batchEntry, qtyEntry, rateEntry)

	topPanel := container.NewVBox(
		pageHeader("Purchase Entry", "Record incoming stock purchases"),
		statsRow,
		widget.NewLabel(""),
		widget.NewCard("📝 Purchase Header", "", headerForm),
		widget.NewCard("📦 Add Items", "",
			container.NewVBox(itemForm, container.NewHBox(addItemBtn, layout.NewSpacer(), totalLbl))),
		widget.NewCard("📋 Items in this Purchase", "", container.NewScroll(itemTable)),
		container.NewHBox(saveBtn, layout.NewSpacer()),
		widget.NewSeparator(),
	)

	bottomPanel := container.NewVBox(
		sectionTitle("📑 Purchase History"),
		container.NewScroll(histTable),
	)

	return container.NewVScroll(container.NewVBox(topPanel, bottomPanel))
}
