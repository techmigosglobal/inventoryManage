package main

import (
"inventory-app/internal/store"
"inventory-app/internal/ui"

"fyne.io/fyne/v2"
"fyne.io/fyne/v2/app"
"fyne.io/fyne/v2/container"
"fyne.io/fyne/v2/theme"
"fyne.io/fyne/v2/widget"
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
win.Resize(fyne.NewSize(1280, 800))
win.SetMaster()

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

navBtns := make([]*widget.Button, len(nav))
var activeBtnIdx int

updateNav := func(idx int) {
if navBtns[activeBtnIdx] != nil {
navBtns[activeBtnIdx].Importance = widget.MediumImportance
navBtns[activeBtnIdx].Refresh()
}
activeBtnIdx = idx
navBtns[idx].Importance = widget.HighImportance
navBtns[idx].Refresh()
content.Objects = []fyne.CanvasObject{nav[idx].Make(win)}
content.Refresh()
}

for i, item := range nav {
idx := i
btn := widget.NewButtonWithIcon(item.Label, item.Icon, func() { updateNav(idx) })
btn.Alignment = widget.ButtonAlignLeading
navBtns[i] = btn
}
navBtns[0].Importance = widget.HighImportance

navList := container.NewVBox()
for _, btn := range navBtns {
navList.Add(btn)
}

appTitle := widget.NewLabelWithStyle("📦 InventoryPro", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
subTitle := widget.NewLabelWithStyle("TechMigos", fyne.TextAlignLeading, fyne.TextStyle{})

sidebar := container.NewBorder(
container.NewVBox(appTitle, subTitle, widget.NewSeparator()),
nil, nil, nil,
container.NewVScroll(navList),
)

main := container.NewHSplit(sidebar, content)
main.SetOffset(0.175)

win.SetContent(main)
win.ShowAndRun()
}
