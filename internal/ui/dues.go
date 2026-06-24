package ui

import (
	"fmt"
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

func MakeDues(win fyne.Window) fyne.CanvasObject {
	s := store.GlobalStore

	// ── Compute stats ─────────────────────────────────────────────────────
	invs := s.GetInvoices()
	var totalReceivable, b2bDue, b2cDue, overdue7 float64
	for _, inv := range invs {
		due := inv.TotalAmount - inv.PaidAmount
		if due <= 0 {
			continue
		}
		if inv.BillType == "B2B" {
			b2bDue += due
		} else {
			b2cDue += due
		}
		days := int(time.Since(inv.Date).Hours() / 24)
		if days > 7 {
			overdue7 += due
		}
		totalReceivable += due
	}

	statsRow := container.NewGridWithColumns(4,
		statCard("Total Receivable", fmt.Sprintf("₹%.0f", totalReceivable), colBlue),
		statCard("Outstanding B2B", fmt.Sprintf("₹%.0f", b2bDue), colIndigo),
		statCard("Outstanding B2C", fmt.Sprintf("₹%.0f", b2cDue), colGreen),
		statCard("Overdue (>7 days)", fmt.Sprintf("₹%.0f", overdue7), colRed),
	)

	// ── Dues Table ────────────────────────────────────────────────────────
	var selectedInvID string
	detailLbl := widget.NewLabel("Select a row to see details and record payment")

	headers := []string{"Invoice No", "Date", "Customer", "Type", "Total ₹", "Paid ₹", "Due ₹", "Days Due"}
	getDueData := func() [][]string {
		invs := s.GetInvoices()
		var rows [][]string
		for _, inv := range invs {
			due := inv.TotalAmount - inv.PaidAmount
			if due <= 0 {
				continue
			}
			days := int(time.Since(inv.Date).Hours() / 24)
			rows = append(rows, []string{
				inv.InvoiceNo, inv.Date.Format("02 Jan 06"), inv.Customer, inv.BillType,
				fmt.Sprintf("₹%.0f", inv.TotalAmount), fmt.Sprintf("₹%.0f", inv.PaidAmount),
				fmt.Sprintf("₹%.0f", due), fmt.Sprintf("%d days", days),
			})
		}
		return rows
	}

	dueTable := newTable(headers, getDueData)
	dueTable.SetColumnWidth(0, 115)
	dueTable.SetColumnWidth(1, 85)
	dueTable.SetColumnWidth(2, 160)
	dueTable.SetColumnWidth(3, 50)
	dueTable.SetColumnWidth(4, 80)
	dueTable.SetColumnWidth(5, 80)
	dueTable.SetColumnWidth(6, 80)
	dueTable.SetColumnWidth(7, 80)


	dueTable.OnSelected = func(id widget.TableCellID) {
		if id.Row == 0 {
			return
		}
		invs := s.GetInvoices()
		dueIdx := 0
		for _, inv := range invs {
			due := inv.TotalAmount - inv.PaidAmount
			if due <= 0 {
				continue
			}
			if dueIdx == id.Row-1 {
				selectedInvID = inv.ID
				days := int(time.Since(inv.Date).Hours() / 24)
				detailLbl.SetText(fmt.Sprintf(
					"Invoice: %s | Customer: %s | Bill: %s | Date: %s | Days: %d\nTotal: ₹%.2f | Paid: ₹%.2f | Outstanding: ₹%.2f",
					inv.InvoiceNo, inv.Customer, inv.BillType, inv.Date.Format("02 Jan 2006"), days,
					inv.TotalAmount, inv.PaidAmount, inv.TotalAmount-inv.PaidAmount,
				))
				return
			}
			dueIdx++
		}
	}

	// ── Payment Form ──────────────────────────────────────────────────────
	amtEntry := widget.NewEntry()
	amtEntry.SetPlaceHolder("Amount to collect ₹")
	modeSelect := widget.NewSelect([]string{"Cash", "Cheque", "UPI", "Bank Transfer"}, nil)
	modeSelect.SetSelected("Cash")
	refEntry := widget.NewEntry()
	refEntry.SetPlaceHolder("Reference / Cheque no.")

	payBtn := widget.NewButton("💰 Record Payment", func() {
		if selectedInvID == "" {
			dialog.ShowError(fmt.Errorf("Select an invoice first"), win)
			return
		}
		amt, err := strconv.ParseFloat(strings.TrimSpace(amtEntry.Text), 64)
		if err != nil || amt <= 0 {
			dialog.ShowError(fmt.Errorf("Enter a valid payment amount"), win)
			return
		}
		s.RecordPayment(selectedInvID, amt)
		dueTable.Refresh()
		amtEntry.SetText("")
		detailLbl.SetText("✓ Payment recorded. Select another invoice to continue.")
		selectedInvID = ""
		dialog.ShowInformation("✓ Payment Recorded", fmt.Sprintf("₹%.2f collected via %s", amt, modeSelect.Selected), win)
	})
	payBtn.Importance = widget.HighImportance

	payForm := widget.NewForm(
		widget.NewFormItem("Amount ₹ *", amtEntry),
		widget.NewFormItem("Mode", modeSelect),
		widget.NewFormItem("Reference", refEntry),
	)

	return container.NewVScroll(container.NewVBox(
		pageHeader("Receivables & Dues", "Track outstanding invoices and collect payments"),
		widget.NewLabel(""),
		statsRow,
		widget.NewLabel(""),
		widget.NewCard("📋 Outstanding Invoices", "Click a row to select an invoice",
			container.NewVBox(container.NewScroll(dueTable), detailLbl)),
		widget.NewCard("💰 Record Collection", "",
			container.NewVBox(
				payForm,
				container.NewHBox(payBtn, layout.NewSpacer()),
			)),
	))
}
