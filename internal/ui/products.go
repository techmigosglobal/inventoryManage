package ui

import (
	"fmt"
	"inventory-app/internal/models"
	"inventory-app/internal/store"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func MakeProductMaster(win fyne.Window) fyne.CanvasObject {
	s := store.GlobalStore
	products := s.GetProducts()
	editID := ""

	// ── Search ───────────────────────────────────────────────────────────
	var searchQuery string
	var table *widget.Table

	// ── Form fields ──────────────────────────────────────────────────────
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("e.g. Wheat Flour 10kg")
	skuEntry := widget.NewEntry()
	skuEntry.SetPlaceHolder("e.g. SKU-009")
	catSelect := widget.NewSelect([]string{"Grocery", "FMCG", "Chemical", "Stationery", "Other"}, nil)
	unitSelect := widget.NewSelect([]string{"Bag", "Bottle", "Box", "Pack", "Tube", "Pcs", "Kg", "Litre"}, nil)
	purEntry := widget.NewEntry()
	purEntry.SetPlaceHolder("0.00")
	saleEntry := widget.NewEntry()
	saleEntry.SetPlaceHolder("0.00")
	godownMinEntry := widget.NewEntry()
	godownMinEntry.SetPlaceHolder("50")
	shopMinEntry := widget.NewEntry()
	shopMinEntry.SetPlaceHolder("10")
	idealEntry := widget.NewEntry()
	idealEntry.SetPlaceHolder("40")
	statusSelect := widget.NewSelect([]string{"Active", "Deactivated"}, nil)
	statusSelect.SetSelected("Active")

	formTitle := widget.NewLabelWithStyle("Add New Product", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	clearForm := func() {
		editID = ""
		formTitle.SetText("Add New Product")
		nameEntry.SetText("")
		skuEntry.SetText("")
		catSelect.SetSelected("")
		unitSelect.SetSelected("")
		purEntry.SetText("")
		saleEntry.SetText("")
		godownMinEntry.SetText("")
		shopMinEntry.SetText("")
		idealEntry.SetText("")
		statusSelect.SetSelected("Active")
	}

	// ── Table ────────────────────────────────────────────────────────────
	headers := []string{"SKU", "Product Name", "Category", "Unit", "Buy ₹", "Sell ₹", "Status"}
	getData := func() [][]string {
		products = s.GetProducts()
		var rows [][]string
		for _, p := range products {
			if searchQuery != "" {
				if !strings.Contains(strings.ToLower(p.Name), searchQuery) &&
					!strings.Contains(strings.ToLower(p.SKU), searchQuery) &&
					!strings.Contains(strings.ToLower(p.Category), searchQuery) {
					continue
				}
			}
			rows = append(rows, []string{p.SKU, p.Name, p.Category, p.Unit,
				fmt.Sprintf("%.0f", p.PurchaseRate), fmt.Sprintf("%.0f", p.SaleRate), p.Status})
		}
		return rows
	}
	table = newTable(headers, getData)
	table.SetColumnWidth(0, 90)
	table.SetColumnWidth(1, 220)
	table.SetColumnWidth(2, 100)
	table.SetColumnWidth(3, 70)
	table.SetColumnWidth(4, 80)
	table.SetColumnWidth(5, 80)
	table.SetColumnWidth(6, 90)

	table.OnSelected = func(id widget.TableCellID) {
		if id.Row == 0 {
			return
		}
		prods := s.GetProducts()
		var filtered []models.Product
		for _, p := range prods {
			if searchQuery != "" {
				if !strings.Contains(strings.ToLower(p.Name), searchQuery) &&
					!strings.Contains(strings.ToLower(p.SKU), searchQuery) &&
					!strings.Contains(strings.ToLower(p.Category), searchQuery) {
					continue
				}
			}
			filtered = append(filtered, p)
		}
		if id.Row-1 >= len(filtered) {
			return
		}
		p := filtered[id.Row-1]
		editID = p.ID
		formTitle.SetText("Edit — " + p.SKU)
		nameEntry.SetText(p.Name)
		skuEntry.SetText(p.SKU)
		catSelect.SetSelected(p.Category)
		unitSelect.SetSelected(p.Unit)
		purEntry.SetText(fmt.Sprintf("%.0f", p.PurchaseRate))
		saleEntry.SetText(fmt.Sprintf("%.0f", p.SaleRate))
		godownMinEntry.SetText(strconv.Itoa(p.GodownMin))
		shopMinEntry.SetText(strconv.Itoa(p.ShopMin))
		idealEntry.SetText(strconv.Itoa(p.IdealShopStock))
		statusSelect.SetSelected(p.Status)
	}

	// ── Search (created after table) ────────────────────────────────────
	searchEntry := searchBar("Search products by name, SKU, or category...", func(q string) {
		searchQuery = strings.ToLower(q)
		table.Refresh()
	})

	// ── Save handler ─────────────────────────────────────────────────────
	saveBtn := widget.NewButton("💾 Save Product", func() {
		name := strings.TrimSpace(nameEntry.Text)
		sku := strings.TrimSpace(skuEntry.Text)
		if name == "" || sku == "" {
			dialog.ShowError(fmt.Errorf("Product Name and SKU are required"), win)
			return
		}
		purRate, err1 := strconv.ParseFloat(purEntry.Text, 64)
		saleRate, err2 := strconv.ParseFloat(saleEntry.Text, 64)
		if err1 != nil || err2 != nil {
			dialog.ShowError(fmt.Errorf("Purchase and Sale rates must be valid numbers"), win)
			return
		}
		gmin, _ := strconv.Atoi(godownMinEntry.Text)
		smin, _ := strconv.Atoi(shopMinEntry.Text)
		ideal, _ := strconv.Atoi(idealEntry.Text)

		if editID == "" {
			id := fmt.Sprintf("P%03d", len(s.GetProducts())+1)
			s.AddProduct(models.Product{
				ID: id, SKU: sku, Name: name,
				Category: catSelect.Selected, Unit: unitSelect.Selected,
				PurchaseRate: purRate, SaleRate: saleRate,
				GodownMin: gmin, ShopMin: smin, IdealShopStock: ideal,
				Status: statusSelect.Selected,
			})
		} else {
			s.UpdateProduct(models.Product{
				ID: editID, SKU: sku, Name: name,
				Category: catSelect.Selected, Unit: unitSelect.Selected,
				PurchaseRate: purRate, SaleRate: saleRate,
				GodownMin: gmin, ShopMin: smin, IdealShopStock: ideal,
				Status: statusSelect.Selected,
			})
		}
		table.Refresh()
		clearForm()
		dialog.ShowInformation("✓ Saved", "Product saved successfully!", win)
	})
	saveBtn.Importance = widget.HighImportance

	// ── Stats row ────────────────────────────────────────────────────────
	allProds := s.GetProducts()
	activeCount := 0
	for _, p := range allProds {
		if p.Status == "Active" {
			activeCount++
		}
	}

	statsRow := container.NewGridWithColumns(3,
		statCard("Total Products", fmt.Sprintf("%d", len(allProds)), colBlue),
		statCard("Active", fmt.Sprintf("%d", activeCount), colGreen),
		statCard("Deactivated", fmt.Sprintf("%d", len(allProds)-activeCount), colRed),
	)

	// ── Layout ───────────────────────────────────────────────────────────
	form := widget.NewForm(
		widget.NewFormItem("Product Name *", nameEntry),
		widget.NewFormItem("SKU Code *", skuEntry),
		widget.NewFormItem("Category", catSelect),
		widget.NewFormItem("Unit", unitSelect),
		widget.NewFormItem("Purchase Rate ₹", purEntry),
		widget.NewFormItem("Sale Rate ₹", saleEntry),
		widget.NewFormItem("Godown Min Qty", godownMinEntry),
		widget.NewFormItem("Shop Min Qty", shopMinEntry),
		widget.NewFormItem("Ideal Shop Qty", idealEntry),
		widget.NewFormItem("Status", statusSelect),
	)

	leftPanel := container.NewBorder(
		container.NewVBox(
			pageHeader("Product Master", fmt.Sprintf("%d products registered", len(products))),
			statsRow,
			container.NewHBox(searchEntry, layout.NewSpacer()),
			widget.NewSeparator(),
		),
		nil, nil, nil,
		container.NewScroll(table),
	)

	rightPanel := container.NewVBox(
		formTitle,
		widget.NewSeparator(),
		form,
		container.NewHBox(saveBtn, widget.NewButton("Clear", clearForm), layout.NewSpacer()),
	)

	return container.NewHSplit(leftPanel, container.NewVScroll(rightPanel))
}
