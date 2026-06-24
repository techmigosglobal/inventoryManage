package main

import (
	"fmt"
	"inventory-app/internal/store"
	"inventory-app/internal/ui"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"image/color"
)

type navItem struct {
	Label string
	Icon  fyne.Resource
	Make  func(fyne.Window) fyne.CanvasObject
}

func main() {
	store.SeedDemoData()

	a := app.New()
	a.Settings().SetTheme(theme.LightTheme())
	win := a.NewWindow("Inventory Manager Pro — TechMigos")
	win.Resize(fyne.NewSize(1320, 820))
	win.CenterOnScreen()
	win.SetMaster()

	s := store.GlobalStore

	nav := []navItem{
		{"Dashboard", theme.HomeIcon(), func(w fyne.Window) fyne.CanvasObject { return ui.MakeDashboard(w) }},
		{"Products", theme.StorageIcon(), func(w fyne.Window) fyne.CanvasObject { return ui.MakeProductMaster(w) }},
		{"Purchases", theme.DownloadIcon(), func(w fyne.Window) fyne.CanvasObject { return ui.MakePurchase(w) }},
		{"Godown Stock", theme.FolderOpenIcon(), func(w fyne.Window) fyne.CanvasObject { return ui.MakeGodownStock(w) }},
		{"Shop Stock", theme.GridIcon(), func(w fyne.Window) fyne.CanvasObject { return ui.MakeShopStock(w) }},
		{"Transfers", theme.MailSendIcon(), func(w fyne.Window) fyne.CanvasObject { return ui.MakeTransfer(w) }},
		{"Billing", theme.DocumentIcon(), func(w fyne.Window) fyne.CanvasObject { return ui.MakeBilling(w) }},
		{"Dues", theme.WarningIcon(), func(w fyne.Window) fyne.CanvasObject { return ui.MakeDues(w) }},
		{"Expenses", theme.ContentRemoveIcon(), func(w fyne.Window) fyne.CanvasObject { return ui.MakeExpenses(w) }},
		{"Attendance", theme.AccountIcon(), func(w fyne.Window) fyne.CanvasObject { return ui.MakeAttendance(w) }},
		{"Reports", theme.InfoIcon(), func(w fyne.Window) fyne.CanvasObject { return ui.MakeReports(w) }},
		{"Sync Center", theme.ViewRefreshIcon(), func(w fyne.Window) fyne.CanvasObject { return ui.MakeSyncCenter(w) }},
		{"Settings", theme.SettingsIcon(), func(w fyne.Window) fyne.CanvasObject { return ui.MakeSettings(w) }},
	}

	content := container.NewStack()
	content.Objects = []fyne.CanvasObject{nav[0].Make(win)}

	activeIdx := 0

	// ── Sidebar styling ──────────────────────────────────────────────────
	sidebarBg := canvas.NewRectangle(color.RGBA{R: 26, G: 35, B: 59, A: 255})

	// App logo/title area
	logoBox := container.NewVBox(
		widget.NewLabel(""),
		container.NewHBox(
			widget.NewLabelWithStyle("📦", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
			container.NewVBox(
				widget.NewLabelWithStyle("InventoryPro", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				canvas.NewText("by TechMigos", color.RGBA{R: 120, G: 140, B: 170, A: 255}),
			),
		),
		widget.NewLabel(""),
	)

	// Navigation buttons as styled labels
	navBtns := make([]*widget.Button, len(nav))

	updateNav := func(idx int) {
		if activeIdx == idx {
			return
		}
		// Reset old button
		if navBtns[activeIdx] != nil {
			navBtns[activeIdx].Importance = widget.MediumImportance
			navBtns[activeIdx].Refresh()
		}
		activeIdx = idx
		navBtns[idx].Importance = widget.HighImportance
		navBtns[idx].Refresh()
		content.Objects = []fyne.CanvasObject{nav[idx].Make(win)}
		content.Refresh()
	}

	for i, item := range nav {
		idx := i
		btn := widget.NewButtonWithIcon(item.Label, item.Icon, func() { updateNav(idx) })
		btn.Alignment = widget.ButtonAlignLeading
		btn.Importance = widget.MediumImportance
		navBtns[i] = btn
	}
	navBtns[0].Importance = widget.HighImportance

	navList := container.NewVBox()
	for _, btn := range navBtns {
		navList.Add(btn)
	}

	// Sidebar composition
	sidebar := container.NewBorder(
		container.NewVBox(
			widget.NewLabel(""),
			logoBox,
			widget.NewSeparator(),
		),
		nil, nil, nil,
		container.NewVScroll(navList),
	)

	// Wrap sidebar in a colored background stack
	sidebarStack := container.NewStack(sidebarBg, sidebar)

	// ── Top bar ──────────────────────────────────────────────────────────
	topBg := canvas.NewRectangle(color.RGBA{R: 30, G: 40, B: 68, A: 255})
	topBg.SetMinSize(fyne.NewSize(0, 44))

	brandLbl := canvas.NewText("  📦  InventoryPro", color.RGBA{R: 255, G: 255, B: 255, A: 255})
	brandLbl.TextSize = 13
	brandLbl.TextStyle = fyne.TextStyle{Bold: true}

	sepLine := canvas.NewRectangle(color.RGBA{R: 50, G: 65, B: 100, A: 255})
	sepLine.SetMinSize(fyne.NewSize(1, 18))

	timeLbl := canvas.NewText(time.Now().Format("Mon, 02 Jan 2006  15:04")+"     ", color.RGBA{R: 160, G: 175, B: 200, A: 255})
	timeLbl.TextSize = 10

	topBar := container.NewStack(topBg,
		container.NewHBox(			widget.NewLabel(""),
			brandLbl,
			sepLine,
			widget.NewLabel(""),
			timeLbl,
		),
	)

	// ── Bottom status bar ────────────────────────────────────────────────
	botBg := canvas.NewRectangle(color.RGBA{R: 26, G: 35, B: 59, A: 255})
	botBg.SetMinSize(fyne.NewSize(0, 26))

	prods := len(s.GetProducts())
	invs := len(s.GetInvoices())
	purs := len(s.GetPurchases())
	trfs := len(s.GetTransfers())
	exps := len(s.GetExpenses())
	atts := len(s.GetAttendances())
	total := prods + invs + purs + trfs + exps + atts

	leftStatus := canvas.NewText(fmt.Sprintf("   ✓ Ready   •   %d records loaded", total), color.RGBA{R: 160, G: 175, B: 200, A: 255})
	leftStatus.TextSize = 10

	rightVersion := canvas.NewText("InventoryPro v2.0.0 — TechMigos   ", color.RGBA{R: 120, G: 140, B: 160, A: 255})
	rightVersion.TextSize = 10

	bottomBar := container.NewStack(botBg,
		container.NewHBox(widget.NewLabel(" "), leftStatus, layout.NewSpacer(), rightVersion, widget.NewLabel(" ")),
	)

	// ── Main layout: Top | (Sidebar + Content) | Bottom ──────────────────
	center := container.NewHSplit(sidebarStack, content)
	center.SetOffset(0.17)

	root := container.NewBorder(topBar, bottomBar, nil, nil, center)

	win.SetContent(root)
	win.ShowAndRun()
}
