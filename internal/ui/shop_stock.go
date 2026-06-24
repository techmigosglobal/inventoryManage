package ui

import (
	"fmt"
	"inventory-app/internal/store"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func MakeShopStock(_ fyne.Window) fyne.CanvasObject {
	s := store.GlobalStore
	prods := s.GetProducts()

	shopTotal := s.GetShopStockValue()
	lowProds := s.GetLowStockProducts()

	statsRow := container.NewGridWithColumns(3,
		statCard("Shop Stock Value", fmt.Sprintf("₹%.0f", shopTotal), colTeal),
		statCard("Products Listed", fmt.Sprintf("%d", len(prods)), colBlue),
		statCard("Low Stock Alert", fmt.Sprintf("%d items", len(lowProds)), colRed),
	)

	// ── Main Stock Table ──────────────────────────────────────────────────
	headers := []string{"Product", "SKU", "Category", "Unit", "Shop Qty", "Min Req", "Ideal", "Status"}
	getShopData := func() [][]string {
		rows := make([][]string, len(prods))
		for i, p := range prods {
			shopQty := s.GetShopQty(p.ID)
			var status string
			switch {
			case shopQty < p.ShopMin:
				status = "LOW"
			case shopQty < p.IdealShopStock/2:
				status = "OK"
			default:
				status = "GOOD"
			}
			rows[i] = []string{p.Name, p.SKU, p.Category, p.Unit,
				fmt.Sprintf("%d", shopQty), fmt.Sprintf("%d", p.ShopMin),
				fmt.Sprintf("%d", p.IdealShopStock), status}
		}
		return rows
	}
	table := newTable(headers, getShopData)
	table.SetColumnWidth(0, 200)
	table.SetColumnWidth(1, 85)
	table.SetColumnWidth(2, 90)
	table.SetColumnWidth(3, 65)
	table.SetColumnWidth(4, 75)
	table.SetColumnWidth(5, 70)
	table.SetColumnWidth(6, 65)
	table.SetColumnWidth(7, 70)

	// ── Replenishment Suggestions ─────────────────────────────────────────
	type replSugg struct {
		Name, SKU string
		ShopQty, Need int
	}
	var repls []replSugg
	for _, p := range lowProds {
		shopQty := s.GetShopQty(p.ID)
		need := p.IdealShopStock - shopQty
		if need > 0 {
			repls = append(repls, replSugg{p.Name, p.SKU, shopQty, need})
		}
	}

	replHeaders := []string{"Product", "SKU", "Current Qty", "Suggest Transfer", "Godown Avail"}
	getReplData := func() [][]string {
		rows := make([][]string, len(repls))
		for i, r := range repls {
			godownQty := 0
			for _, p := range prods {
				if p.Name == r.Name {
					godownQty = s.GetGodownQty(p.ID)
					break
				}
			}
			rows[i] = []string{r.Name, r.SKU, fmt.Sprintf("%d", r.ShopQty),
				fmt.Sprintf("%d units", r.Need), fmt.Sprintf("%d avail", godownQty)}
		}
		return rows
	}
	replTable := newTable(replHeaders, getReplData)
	replTable.SetColumnWidth(0, 200)
	replTable.SetColumnWidth(1, 85)
	replTable.SetColumnWidth(2, 100)
	replTable.SetColumnWidth(3, 130)
	replTable.SetColumnWidth(4, 110)


	return container.NewVScroll(container.NewVBox(
		pageHeader("Shop Stock", "Retail shelf inventory & replenishment status"),
		widget.NewLabel(""),
		statsRow,
		widget.NewLabel(""),
		widget.NewCard("📦 Shop Stock Overview", "Current retail inventory levels", container.NewScroll(table)),
		widget.NewCard("🔄 Replenishment Needed", fmt.Sprintf("%d products below minimum", len(repls)),
			container.NewScroll(replTable)),
	))
}
