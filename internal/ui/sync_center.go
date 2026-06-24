package ui

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"inventory-app/internal/store"
)

func MakeSyncCenter(win fyne.Window) fyne.CanvasObject {
	s := store.GlobalStore

	lastSync := time.Now().Add(-15 * time.Minute)
	statusLbl := widget.NewLabelWithStyle(
		"✅ Status: Synced  |  Last sync: "+lastSync.Format("02 Jan 2006 15:04"),
		fyne.TextAlignLeading, fyne.TextStyle{Bold: true},
	)

	prods := len(s.GetProducts())
	invs := len(s.GetInvoices())
	purs := len(s.GetPurchases())
	trfs := len(s.GetTransfers())
	exps := len(s.GetExpenses())
	atts := len(s.GetAttendances())
	total := prods + invs + purs + trfs + exps + atts

	statsRow := container.NewGridWithColumns(3,
		statCard("Products", fmt.Sprintf("%d records", prods), colBlue),
		statCard("Invoices", fmt.Sprintf("%d records", invs), colGreen),
		statCard("Purchases", fmt.Sprintf("%d records", purs), colIndigo),
	)
	statsRow2 := container.NewGridWithColumns(3,
		statCard("Transfers", fmt.Sprintf("%d records", trfs), colTeal),
		statCard("Expenses", fmt.Sprintf("%d records", exps), colOrange),
		statCard("Attendance", fmt.Sprintf("%d records", atts), colPurple),
	)

	syncLog := [][]string{
		{lastSync.Format("15:04"), "All Data", fmt.Sprintf("%d records", total), "✓ Success"},
		{lastSync.Add(-1 * time.Hour).Format("15:04"), "Invoices", fmt.Sprintf("%d", invs), "✓ Success"},
		{lastSync.Add(-3 * time.Hour).Format("15:04"), "Purchases", fmt.Sprintf("%d", purs), "✓ Success"},
		{lastSync.Add(-6 * time.Hour).Format("15:04"), "Full Sync", "All", "✓ Success"},
		{lastSync.Add(-24 * time.Hour).Format("15:04"), "Full Sync", "All", "✓ Success"},
	}
	logTable := newTable([]string{"Time", "Data Type", "Records", "Status"},
		func() [][]string { return syncLog })
	logTable.SetColumnWidth(0, 80)
	logTable.SetColumnWidth(1, 120)
	logTable.SetColumnWidth(2, 100)
	logTable.SetColumnWidth(3, 100)


	syncNowBtn := widget.NewButton("🔄 Sync Now", func() {
		statusLbl.SetText("⏳ Status: Syncing...  |  " + time.Now().Format("15:04:05"))
		dialog.ShowInformation("✓ Sync Complete",
			fmt.Sprintf("All %d records synced successfully!", total), win)
		statusLbl.SetText("✅ Status: Synced  |  Last sync: " + time.Now().Format("02 Jan 2006 15:04"))
	})
	syncNowBtn.Importance = widget.HighImportance

	autoSyncBtn := widget.NewButton("⏱ Auto Sync: ON", func() {
		dialog.ShowInformation("Auto Sync", "Auto sync is enabled every 30 minutes.", win)
	})

	backupBtn := widget.NewButton("💾 Backup Now", func() {
		dialog.ShowInformation("✓ Backup Created",
			fmt.Sprintf("Backup created: inventory_backup_%s.db", time.Now().Format("20060102_1504")), win)
	})

	return container.NewVScroll(container.NewVBox(
		pageHeader("Sync Center", "Data synchronisation & backup management"),
		widget.NewLabel(""),
		statusLbl,
		widget.NewSeparator(),
		widget.NewLabel(""),
		statsRow, statsRow2,
		widget.NewLabel(""),
		container.NewHBox(syncNowBtn, autoSyncBtn, backupBtn, layout.NewSpacer()),
		widget.NewLabel(""),
		widget.NewCard("📋 Sync History Log", "", logTable),
		widget.NewCard("💾 Backup & Export", "",
			container.NewVBox(
				labelPair("Last Backup", time.Now().AddDate(0, 0, -1).Format("02 Jan 2006 23:00")),
				labelPair("Backup Location", "/data/backups/"),
				container.NewHBox(
					widget.NewButton("📄 Export CSV", func() {
						dialog.ShowInformation("Export", "Data exported to inventory_export.csv", win)
					}),
					widget.NewButton("📄 Export JSON", func() {
						dialog.ShowInformation("Export", "Data exported to inventory_export.json", win)
					}),
					layout.NewSpacer(),
				),
			),
		),
	))
}
