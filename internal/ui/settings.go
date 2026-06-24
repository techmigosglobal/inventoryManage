package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func MakeSettings(win fyne.Window) fyne.CanvasObject {
	// ── Business Info ─────────────────────────────────────────────────────
	bizName := widget.NewEntry()
	bizName.SetText("TechMigos Traders")
	gstNo := widget.NewEntry()
	gstNo.SetText("27ABCDE1234F1Z5")
	phoneNo := widget.NewEntry()
	phoneNo.SetText("+91 98765 43210")
	emailEntry := widget.NewEntry()
	emailEntry.SetText("info@techmigos.in")
	addressEntry := widget.NewMultiLineEntry()
	addressEntry.SetText("12 Market Road, Sector 4\nNavi Mumbai, MH 400614")
	addressEntry.SetMinRowsVisible(2)

	bizForm := widget.NewForm(
		widget.NewFormItem("Business Name", bizName),
		widget.NewFormItem("GST Number", gstNo),
		widget.NewFormItem("Phone", phoneNo),
		widget.NewFormItem("Email", emailEntry),
		widget.NewFormItem("Address", addressEntry),
	)

	saveBizBtn := widget.NewButton("💾 Save Business Info", func() {
		dialog.ShowInformation("✓ Saved", "Business information updated successfully", win)
	})
	saveBizBtn.Importance = widget.HighImportance

	// ── Inventory Settings ────────────────────────────────────────────────
	minLevelEntry := widget.NewEntry()
	minLevelEntry.SetText("10")
	expiryAlertEntry := widget.NewEntry()
	expiryAlertEntry.SetText("30")
	autoBatchChk := widget.NewCheck("Auto-generate batch numbers", func(_ bool) {})
	autoBatchChk.SetChecked(true)
	lowStockChk := widget.NewCheck("Show low-stock alerts on dashboard", func(_ bool) {})
	lowStockChk.SetChecked(true)
	expiryChk := widget.NewCheck("Show expiry alerts on dashboard", func(_ bool) {})
	expiryChk.SetChecked(true)

	invForm := widget.NewForm(
		widget.NewFormItem("Default Min Stock Level", minLevelEntry),
		widget.NewFormItem("Expiry Alert (days before)", expiryAlertEntry),
	)

	saveInvBtn := widget.NewButton("💾 Save Inventory Settings", func() {
		dialog.ShowInformation("✓ Saved", "Inventory settings updated", win)
	})

	// ── Billing Settings ──────────────────────────────────────────────────
	gstRateEntry := widget.NewEntry()
	gstRateEntry.SetText("5")
	billPrefixEntry := widget.NewEntry()
	billPrefixEntry.SetText("INV")
	currencySelect := widget.NewSelect([]string{"INR (₹)", "USD ($)", "EUR (€)"}, nil)
	currencySelect.SetSelected("INR (₹)")
	autoGstChk := widget.NewCheck("Auto-calculate GST on invoices", func(_ bool) {})
	autoGstChk.SetChecked(true)

	billForm := widget.NewForm(
		widget.NewFormItem("Default GST Rate %", gstRateEntry),
		widget.NewFormItem("Invoice Number Prefix", billPrefixEntry),
		widget.NewFormItem("Currency", currencySelect),
	)

	saveBillBtn := widget.NewButton("💾 Save Billing Settings", func() {
		dialog.ShowInformation("✓ Saved", "Billing settings updated", win)
	})

	// ── Security ──────────────────────────────────────────────────────────
	currentPw := widget.NewPasswordEntry()
	currentPw.SetPlaceHolder("Current password")
	newPw := widget.NewPasswordEntry()
	newPw.SetPlaceHolder("New password")
	confirmPw := widget.NewPasswordEntry()
	confirmPw.SetPlaceHolder("Confirm new password")

	pwForm := widget.NewForm(
		widget.NewFormItem("Current Password", currentPw),
		widget.NewFormItem("New Password", newPw),
		widget.NewFormItem("Confirm Password", confirmPw),
	)

	changePwBtn := widget.NewButton("🔒 Change Password", func() {
		if newPw.Text != confirmPw.Text {
			dialog.ShowError(fmt.Errorf("passwords do not match"), win)
			return
		}
		dialog.ShowInformation("✓ Updated", "Password changed successfully", win)
		currentPw.SetText("")
		newPw.SetText("")
		confirmPw.SetText("")
	})

	// ── About ─────────────────────────────────────────────────────────────
	aboutCard := widget.NewCard("ℹ️ About", "",
		container.NewVBox(
			labelPair("Application", "Inventory Manager Pro"),
			labelPair("Version", "2.0.0"),
			labelPair("Framework", "Fyne v2.7.4 (Go)"),
			labelPair("Developer", "TechMigos"),
			labelPair("License", "Commercial"),
		),
	)

	return container.NewVScroll(container.NewVBox(
		pageHeader("Settings", "Configure your application preferences and business details"),
		widget.NewLabel(""),
		widget.NewCard("🏢 Business Information", "",
			container.NewVBox(bizForm, container.NewHBox(saveBizBtn, layout.NewSpacer()))),
		widget.NewCard("📦 Inventory Settings", "",
			container.NewVBox(invForm, autoBatchChk, lowStockChk, expiryChk,
				container.NewHBox(saveInvBtn, layout.NewSpacer()))),
		widget.NewCard("🧾 Billing & GST", "",
			container.NewVBox(billForm, autoGstChk,
				container.NewHBox(saveBillBtn, layout.NewSpacer()))),
		widget.NewCard("🔒 Security", "",
			container.NewVBox(pwForm, container.NewHBox(changePwBtn, layout.NewSpacer()))),
		aboutCard,
	))
}
