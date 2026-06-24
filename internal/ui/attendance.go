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

func MakeAttendance(win fyne.Window) fyne.CanvasObject {
	s := store.GlobalStore

	employees := []string{
		"Ramesh Kumar", "Sunil Sharma", "Priya Devi", "Anil Verma",
		"Meena Singh", "Rajesh Yadav", "Sunita Patel",
	}

	empSelect := widget.NewSelect(employees, nil)
	statusSelect := widget.NewSelect([]string{"Present", "Absent", "Half-day"}, nil)
	statusSelect.SetSelected("Present")
	advEntry := widget.NewEntry()
	advEntry.SetPlaceHolder("Advance amount (0 if none)")
	remarkEntry := widget.NewEntry()
	remarkEntry.SetPlaceHolder("Remarks")

	var attTable *widget.Table

	markBtn := widget.NewButton("✓ Mark Attendance", func() {
		if empSelect.Selected == "" {
			dialog.ShowError(fmt.Errorf("Select an employee"), win)
			return
		}
		adv, _ := strconv.ParseFloat(strings.TrimSpace(advEntry.Text), 64)
		id := fmt.Sprintf("ATT-%s-%s", strings.ReplaceAll(empSelect.Selected[:2], " ", ""), time.Now().Format("060102"))
		s.AddAttendance(models.Attendance{
			ID: id, Employee: empSelect.Selected, Date: time.Now(),
			Status: statusSelect.Selected, Advance: adv,
			Remarks: strings.TrimSpace(remarkEntry.Text),
		})
		attTable.Refresh()
		advEntry.SetText("")
		remarkEntry.SetText("")
		dialog.ShowInformation("✓ Marked", empSelect.Selected+" marked as "+statusSelect.Selected, win)
	})
	markBtn.Importance = widget.HighImportance

	// ── Attendance Table ──────────────────────────────────────────────────
	attHeaders := []string{"Employee", "Date", "Status", "Advance ₹", "Remarks"}
	getAttData := func() [][]string {
		atts := s.GetAttendances()
		rows := make([][]string, len(atts))
		for i, a := range atts {
			advStr := "-"
			if a.Advance > 0 {
				advStr = fmt.Sprintf("₹%.0f", a.Advance)
			}
			rows[i] = []string{a.Employee, a.Date.Format("02 Jan"), badgeText(a.Status), advStr, a.Remarks}
		}
		return rows
	}
	attTable = newTable(attHeaders, getAttData)
	attTable.SetColumnWidth(0, 160)
	attTable.SetColumnWidth(1, 80)
	attTable.SetColumnWidth(2, 120)
	attTable.SetColumnWidth(3, 90)
	attTable.SetColumnWidth(4, 200)


	// ── Summary stats ─────────────────────────────────────────────────────
	todayAtts := s.GetTodayAttendance()
	present, absent, half, totalAdv := 0, 0, 0, 0.0
	for _, a := range todayAtts {
		switch a.Status {
		case "Present":
			present++
		case "Absent":
			absent++
		case "Half-day":
			half++
		}
		totalAdv += a.Advance
	}
	allAtts := s.GetAttendances()
	var totalAdvAll float64
	for _, a := range allAtts {
		totalAdvAll += a.Advance
	}

	statsRow := container.NewGridWithColumns(4,
		statCard("Present Today", fmt.Sprintf("%d", present), colGreen),
		statCard("Absent Today", fmt.Sprintf("%d", absent), colRed),
		statCard("Half-day Today", fmt.Sprintf("%d", half), colOrange),
		statCard("Total Advances", fmt.Sprintf("₹%.0f", totalAdvAll), colPurple),
	)

	// ── Employee Summary ──────────────────────────────────────────────────
	empHeaders := []string{"Employee", "Present", "Absent", "Half-day", "Total Advance ₹"}
	getEmpData := func() [][]string {
		allA := s.GetAttendances()
		summary := make(map[string][4]float64)
		for _, a := range allA {
			cur := summary[a.Employee]
			switch a.Status {
			case "Present":
				cur[0]++
			case "Absent":
				cur[1]++
			case "Half-day":
				cur[2]++
			}
			cur[3] += a.Advance
			summary[a.Employee] = cur
		}
		rows := make([][]string, 0, len(employees))
		for _, emp := range employees {
			v := summary[emp]
			rows = append(rows, []string{emp,
				fmt.Sprintf("%.0f", v[0]), fmt.Sprintf("%.0f", v[1]),
				fmt.Sprintf("%.0f", v[2]), fmt.Sprintf("₹%.0f", v[3])})
		}
		return rows
	}
	empTable := newTable(empHeaders, getEmpData)
	empTable.SetColumnWidth(0, 160)
	empTable.SetColumnWidth(1, 80)
	empTable.SetColumnWidth(2, 75)
	empTable.SetColumnWidth(3, 85)
	empTable.SetColumnWidth(4, 130)


	markForm := widget.NewForm(
		widget.NewFormItem("Employee *", empSelect),
		widget.NewFormItem("Status", statusSelect),
		widget.NewFormItem("Advance ₹", advEntry),
		widget.NewFormItem("Remarks", remarkEntry),
	)

	return container.NewVScroll(container.NewVBox(
		pageHeader("Attendance", fmt.Sprintf("Mark daily attendance & track employee advances — %s", time.Now().Format("02 Jan 2006"))),
		widget.NewLabel(""),
		statsRow,
		widget.NewLabel(""),
		widget.NewCard("📝 Mark Attendance", "",
			container.NewVBox(markForm, container.NewHBox(markBtn, layout.NewSpacer()))),
		container.NewGridWithColumns(2,
			widget.NewCard("👤 Employee Summary", "", empTable),
			widget.NewCard("📋 Full Attendance Log", "", container.NewScroll(attTable)),
		),
	))
}
