package ui

import (
	"fmt"
	"inventory-app/internal/store"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func MakeGodownStock(_ fyne.Window) fyne.CanvasObject {
	s := store.GlobalStore

	filterCat := widget.NewSelect(append([]string{"All Categories"}, "Grocery", "FMCG", "Chemical", "Stationery"), nil)
	filterCat.SetSelected("All Categories")
	filterExpiry := widget.NewSelect([]string{"All", "Expiring ≤30 days", "Expiring ≤7 days", "Expired"}, nil)
	filterExpiry.SetSelected("All")

	detailLbl := widget.NewLabel("Click a row to see details")
	detailCard := widget.NewCard("📋 Stock Details", "", detailLbl)

	headers := []string{"Product", "SKU", "Batch No", "Expiry", "Rack", "Qty", "Value ₹"}
	type row struct {
		ProductName, SKU, BatchNo, Expiry, Rack string
		Qty                                      int
		Value                                    float64
	}
	var tableRows []row

	buildRows := func() [][]string {
		tableRows = nil
		items := s.GetStockByLocation("Godown")
		expFilter := filterExpiry.Selected
		catFilter := filterCat.Selected

		for _, item := range items {
			p := s.FindProductByID(item.ProductID)
			b := s.FindBatchByID(item.BatchID)
			if p == nil || b == nil {
				continue
			}
			if catFilter != "All Categories" && p.Category != catFilter {
				continue
			}

			days := int(time.Until(b.ExpiryDate).Hours() / 24)
			switch expFilter {
			case "Expiring ≤30 days":
				if days > 30 {
					continue
				}
			case "Expiring ≤7 days":
				if days > 7 {
					continue
				}
			case "Expired":
				if days >= 0 {
					continue
				}
			}

			var expStr string
			if days < 0 {
				expStr = "⚠ EXPIRED"
			} else if days <= 7 {
				expStr = fmt.Sprintf("⚠ %dd left", days)
			} else if days <= 30 {
				expStr = fmt.Sprintf("⏰ %dd left", days)
			} else {
				expStr = b.ExpiryDate.Format("Jan 2006")
			}

			tableRows = append(tableRows, row{
				ProductName: p.Name, SKU: p.SKU, BatchNo: b.BatchNo,
				Expiry: expStr, Rack: item.Rack, Qty: item.Quantity,
				Value: float64(item.Quantity) * b.PurchaseRate,
			})
		}

		result := make([][]string, len(tableRows))
		for i, r := range tableRows {
			result[i] = []string{r.ProductName, r.SKU, r.BatchNo, r.Expiry, r.Rack,
				fmt.Sprintf("%d", r.Qty), fmt.Sprintf("₹%.0f", r.Value)}
		}
		return result
	}

	table := newTable(headers, buildRows)
	table.SetColumnWidth(0, 200)
	table.SetColumnWidth(1, 85)
	table.SetColumnWidth(2, 110)
	table.SetColumnWidth(3, 100)
	table.SetColumnWidth(4, 80)
	table.SetColumnWidth(5, 60)
	table.SetColumnWidth(6, 100)


	table.OnSelected = func(id widget.TableCellID) {
		if id.Row == 0 || id.Row-1 >= len(tableRows) {
			return
		}
		r := tableRows[id.Row-1]
		detailLbl.SetText(fmt.Sprintf(
			"Product:  %s\nSKU:      %s\nBatch:    %s\nExpiry:   %s\nRack:     %s\nQty:      %d units\nValue:    ₹%.2f",
			r.ProductName, r.SKU, r.BatchNo, r.Expiry, r.Rack, r.Qty, r.Value,
		))
	}

	refreshBtn := widget.NewButton("🔄 Refresh", func() { table.Refresh() })
	filterCat.OnChanged = func(_ string) { table.Refresh() }
	filterExpiry.OnChanged = func(_ string) { table.Refresh() }

	godownTotal := s.GetGodownStockValue()
	totalCard := statCard("Total Godown Value", fmt.Sprintf("₹%.0f", godownTotal), colIndigo)
	itemCount := len(s.GetStockByLocation("Godown"))
	countCard := statCard("Stock Entries", fmt.Sprintf("%d items", itemCount), colBlue)
	expCount := len(s.GetExpiringBatches(30))
	expCard := statCard("Expiring ≤30d", fmt.Sprintf("%d batches", expCount), colOrange)

	statsRow := container.NewGridWithColumns(3, totalCard, countCard, expCard)

	filterBar := container.NewHBox(
		widget.NewLabel("Category:"), filterCat,
		widget.NewLabel("  Expiry:"), filterExpiry,
		layout.NewSpacer(), refreshBtn,
	)

	return container.NewBorder(
		container.NewVBox(
			pageHeader("Godown Stock", "Warehouse inventory — batch & rack wise"),
			statsRow,
			widget.NewLabel(""),
			container.NewHBox(filterBar),
			widget.NewSeparator(),
		),
		detailCard, nil, nil,
		container.NewScroll(table),
	)
}
