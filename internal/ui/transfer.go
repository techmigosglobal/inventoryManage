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

func MakeTransfer(win fyne.Window) fyne.CanvasObject {
	s := store.GlobalStore
	prods := s.GetProducts()
	prodNames := make([]string, len(prods))
	for i, p := range prods {
		prodNames[i] = p.Name
	}

	// ── Pending items ─────────────────────────────────────────────────────
	type pendingItem struct {
		ProductID, BatchID string
		Qty                int
	}
	var pendingItems []pendingItem

	prodSelect := widget.NewSelect(prodNames, nil)
	batchSelect := widget.NewSelect([]string{}, nil)
	qtyEntry := widget.NewEntry()
	qtyEntry.SetPlaceHolder("Qty")

	prodSelect.OnChanged = func(name string) {
		for _, p := range prods {
			if p.Name == name {
				batches := s.GetBatchesForProduct(p.ID)
				opts := make([]string, len(batches))
				for i, b := range batches {
					opts[i] = b.BatchNo
				}
				batchSelect.SetOptions(opts)
				if len(opts) > 0 {
					batchSelect.SetSelected(opts[0])
				}
				return
			}
		}
	}

	itemHeaders := []string{"Product", "Batch", "Qty"}
	getItemData := func() [][]string {
		rows := make([][]string, len(pendingItems))
		for i, it := range pendingItems {
			rows[i] = []string{s.GetProductName(it.ProductID), it.BatchID, strconv.Itoa(it.Qty)}
		}
		return rows
	}
	itemTable := newTable(itemHeaders, getItemData)
	itemTable.SetColumnWidth(0, 200)
	itemTable.SetColumnWidth(1, 110)
	itemTable.SetColumnWidth(2, 60)


	addItemBtn := widget.NewButton("＋ Add Item", func() {
		if prodSelect.Selected == "" {
			dialog.ShowError(fmt.Errorf("Select a product"), win)
			return
		}
		qty, err := strconv.Atoi(strings.TrimSpace(qtyEntry.Text))
		if err != nil || qty <= 0 {
			dialog.ShowError(fmt.Errorf("Enter valid quantity"), win)
			return
		}
		pid := ""
		for _, p := range prods {
			if p.Name == prodSelect.Selected {
				pid = p.ID
				break
			}
		}
		bid := batchSelect.Selected
		pendingItems = append(pendingItems, pendingItem{pid, bid, qty})
		itemTable.Refresh()
		qtyEntry.SetText("")
	})

	var histTable *widget.Table
	saveTransferBtn := widget.NewButton("💾 Save Transfer", func() {
		if len(pendingItems) == 0 {
			dialog.ShowError(fmt.Errorf("Add at least one item"), win)
			return
		}
		items := make([]models.TransferItem, len(pendingItems))
		for i, it := range pendingItems {
			bid := it.BatchID
			for _, b := range s.GetBatchesForProduct(it.ProductID) {
				if b.BatchNo == it.BatchID {
					bid = b.ID
					break
				}
			}
			items[i] = models.TransferItem{ProductID: it.ProductID, BatchID: bid, Quantity: it.Qty}
		}
		trfNo := fmt.Sprintf("TRF-2026-%03d", len(s.GetTransfers())+1)
		s.AddTransfer(models.Transfer{
			ID: fmt.Sprintf("T%03d", len(s.GetTransfers())+1), TransferNo: trfNo, Date: time.Now(),
			From: "Godown", To: "Shop", Status: "Created", Items: items,
		})
		pendingItems = nil
		itemTable.Refresh()
		histTable.Refresh()
		dialog.ShowInformation("✓ Created", trfNo+" created with status: Created", win)
	})
	saveTransferBtn.Importance = widget.HighImportance

	// ── History Table ─────────────────────────────────────────────────────
	histHeaders := []string{"Transfer No", "Date", "Items", "From → To", "Status"}
	getHistData := func() [][]string {
		tList := s.GetTransfers()
		rows := make([][]string, len(tList))
		for i, t := range tList {
			rows[i] = []string{t.TransferNo, t.Date.Format("02 Jan 06"),
				fmt.Sprintf("%d items", len(t.Items)),
				t.From + " → " + t.To, badgeText(t.Status)}
		}
		return rows
	}
	histTable = newTable(histHeaders, getHistData)
	histTable.SetColumnWidth(0, 130)
	histTable.SetColumnWidth(1, 90)
	histTable.SetColumnWidth(2, 70)
	histTable.SetColumnWidth(3, 130)
	histTable.SetColumnWidth(4, 130)


	selectedTrfID := ""
	statusLbl := widget.NewLabel("Select a transfer to manage its status")

	histTable.OnSelected = func(id widget.TableCellID) {
		if id.Row == 0 {
			return
		}
		tList := s.GetTransfers()
		if id.Row-1 >= len(tList) {
			return
		}
		t := tList[id.Row-1]
		selectedTrfID = t.ID
		statusLbl.SetText(fmt.Sprintf("Selected: %s | Status: %s | Items: %d | Date: %s",
			t.TransferNo, t.Status, len(t.Items), t.Date.Format("02 Jan 2006")))
	}

	nextStatusBtn := func(label, next string) *widget.Button {
		return widget.NewButton(label, func() {
			if selectedTrfID == "" {
				dialog.ShowError(fmt.Errorf("Select a transfer first"), win)
				return
			}
			s.UpdateTransferStatus(selectedTrfID, next)
			histTable.Refresh()
			statusLbl.SetText("✓ Status updated to: " + next)
			if next == "Received" {
				dialog.ShowInformation("📦 Stock Moved", "Stock has been moved from Godown to Shop.", win)
			}
		})
	}

	actionRow := container.NewHBox(
		nextStatusBtn("Mark Packed", "Packed"),
		nextStatusBtn("Mark Sent", "Sent"),
		nextStatusBtn("Mark Received ✓", "Received"),
		layout.NewSpacer(),
	)

	// ── Stats ────────────────────────────────────────────────────────────
	tList := s.GetTransfers()
	created, packed, sent, received := 0, 0, 0, 0
	for _, t := range tList {
		switch t.Status {
		case "Created":
			created++
		case "Packed":
			packed++
		case "Sent":
			sent++
		case "Received":
			received++
		}
	}

	statsRow := container.NewGridWithColumns(4,
		statCard("Created", fmt.Sprintf("%d", created), colBlue),
		statCard("Packed", fmt.Sprintf("%d", packed), colOrange),
		statCard("Sent", fmt.Sprintf("%d", sent), colPurple),
		statCard("Received", fmt.Sprintf("%d", received), colGreen),
	)

	createPanel := widget.NewCard("📦 Create New Transfer", "Move goods from Godown to Shop",
		container.NewVBox(
			container.NewGridWithColumns(3, prodSelect, batchSelect, qtyEntry),
			container.NewHBox(addItemBtn, layout.NewSpacer()),
			container.NewScroll(itemTable),
			container.NewHBox(saveTransferBtn, layout.NewSpacer()),
		),
	)

	histPanel := widget.NewCard("📋 Transfer History & Status Management", "Click a row to update status",
		container.NewVBox(
			container.NewScroll(histTable),
			statusLbl,
			actionRow,
		),
	)

	return container.NewVScroll(container.NewVBox(
		pageHeader("Stock Transfer", "Move goods from Godown to Shop"),
		widget.NewLabel(""),
		statsRow,
		widget.NewLabel(""),
		createPanel,
		histPanel,
	))
}
