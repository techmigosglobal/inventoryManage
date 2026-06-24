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

func MakeExpenses(win fyne.Window) fyne.CanvasObject {
	s := store.GlobalStore
	categories := []string{"Rent", "Utilities", "Transport", "Maintenance", "Salaries", "Office Supplies", "Others"}

	// ── Add Expense Form ──────────────────────────────────────────────────
	catSelect := widget.NewSelect(categories, nil)
	catSelect.SetSelected("Transport")
	paidToEntry := widget.NewEntry()
	paidToEntry.SetPlaceHolder("Paid to (person/org)")
	amtEntry := widget.NewEntry()
	amtEntry.SetPlaceHolder("Amount ₹")
	modeSelect := widget.NewSelect([]string{"Cash", "Cheque", "UPI", "Bank Transfer"}, nil)
	modeSelect.SetSelected("Cash")
	notesEntry := widget.NewEntry()
	notesEntry.SetPlaceHolder("Notes / description")

	var expTable *widget.Table

	addBtn := widget.NewButton("＋ Add Expense", func() {
		paidTo := strings.TrimSpace(paidToEntry.Text)
		if paidTo == "" || catSelect.Selected == "" {
			dialog.ShowError(fmt.Errorf("Category and Paid To are required"), win)
			return
		}
		amt, err := strconv.ParseFloat(strings.TrimSpace(amtEntry.Text), 64)
		if err != nil || amt <= 0 {
			dialog.ShowError(fmt.Errorf("Enter a valid amount"), win)
			return
		}
		id := fmt.Sprintf("E%03d", len(s.GetExpenses())+1)
		s.AddExpense(models.Expense{
			ID: id, Date: time.Now(), Category: catSelect.Selected,
			PaidTo: paidTo, Amount: amt, PaymentMode: modeSelect.Selected,
			Notes: strings.TrimSpace(notesEntry.Text),
		})
		expTable.Refresh()
		paidToEntry.SetText("")
		amtEntry.SetText("")
		notesEntry.SetText("")
		dialog.ShowInformation("✓ Added", fmt.Sprintf("₹%.2f recorded under %s", amt, catSelect.Selected), win)
	})
	addBtn.Importance = widget.HighImportance

	// ── Expense Table ─────────────────────────────────────────────────────
	headers := []string{"Date", "Category", "Paid To", "Amount ₹", "Mode", "Notes"}
	getExpData := func() [][]string {
		exps := s.GetExpenses()
		rows := make([][]string, len(exps))
		for i, e := range exps {
			rows[i] = []string{e.Date.Format("02 Jan"), e.Category, e.PaidTo,
				fmt.Sprintf("₹%.0f", e.Amount), e.PaymentMode, e.Notes}
		}
		return rows
	}
	expTable = newTable(headers, getExpData)
	expTable.SetColumnWidth(0, 80)
	expTable.SetColumnWidth(1, 120)
	expTable.SetColumnWidth(2, 160)
	expTable.SetColumnWidth(3, 100)
	expTable.SetColumnWidth(4, 110)
	expTable.SetColumnWidth(5, 200)


	// ── Category Breakdown ────────────────────────────────────────────────
	catTotals := func() [][]string {
		exps := s.GetExpenses()
		totals := make(map[string]float64)
		var grandTotal float64
		for _, e := range exps {
			totals[e.Category] += e.Amount
			grandTotal += e.Amount
		}
		rows := make([][]string, 0, len(categories))
		for _, cat := range categories {
			if t := totals[cat]; t > 0 {
				pct := 0.0
				if grandTotal > 0 {
					pct = (t / grandTotal) * 100
				}
				rows = append(rows, []string{cat, fmt.Sprintf("₹%.0f", t), fmt.Sprintf("%.1f%%", pct)})
			}
		}
		return rows
	}
	catTable := newTable([]string{"Category", "Amount ₹", "% of Total"}, catTotals)
	catTable.SetColumnWidth(0, 160)
	catTable.SetColumnWidth(1, 120)
	catTable.SetColumnWidth(2, 100)


	// ── Stats ────────────────────────────────────────────────────────────
	var grandTotal float64
	for _, e := range s.GetExpenses() {
		grandTotal += e.Amount
	}
	todayExp := s.GetTodayExpenses()

	// Find largest category
	exps := s.GetExpenses()
	catTotalsMap := make(map[string]float64)
	largestCat := "N/A"
	largestCatAmt := 0.0
	for _, e := range exps {
		catTotalsMap[e.Category] += e.Amount
		if catTotalsMap[e.Category] > largestCatAmt {
			largestCatAmt = catTotalsMap[e.Category]
			largestCat = e.Category
		}
	}

	statsRow := container.NewGridWithColumns(4,
		statCard("Total Expenses", fmt.Sprintf("₹%.0f", grandTotal), colRed),
		statCard("Today's Expenses", fmt.Sprintf("₹%.0f", todayExp), colOrange),
		statCard("Largest Category", largestCat, colPurple),
		statCard("Transactions", fmt.Sprintf("%d records", len(s.GetExpenses())), colGray),
	)

	form := widget.NewForm(
		widget.NewFormItem("Category *", catSelect),
		widget.NewFormItem("Paid To *", paidToEntry),
		widget.NewFormItem("Amount ₹ *", amtEntry),
		widget.NewFormItem("Payment Mode", modeSelect),
		widget.NewFormItem("Notes", notesEntry),
	)

	return container.NewVScroll(container.NewVBox(
		pageHeader("Expenses", "Track all business expenses and outflows"),
		widget.NewLabel(""),
		statsRow,
		widget.NewLabel(""),
		widget.NewCard("📝 Record Expense", "",
			container.NewVBox(form, container.NewHBox(addBtn, layout.NewSpacer()))),
		container.NewGridWithColumns(2,
			widget.NewCard("📊 Category Breakdown", "", catTable),
			widget.NewCard("📋 Expense Ledger", "", container.NewScroll(expTable)),
		),
	))
}
