package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"image/color"
)

// ── Enhanced KPI Stat Card ─────────────────────────────────────────────────
func statCard(title, value string, c color.Color) fyne.CanvasObject {
	bg := canvas.NewRectangle(c)
	bg.SetMinSize(fyne.NewSize(160, 105))

	// Icon/emoji row
	iconTxt := canvas.NewText("", colWhite)
	iconTxt.TextSize = 18
	iconTxt.TextStyle = fyne.TextStyle{Bold: true}

	titleLbl := canvas.NewText(title, colWhite)
	titleLbl.TextSize = 11

	valLbl := canvas.NewText(value, colWhite)
	valLbl.TextSize = 24
	valLbl.TextStyle = fyne.TextStyle{Bold: true}

	content := container.NewVBox(
		layout.NewSpacer(),
		container.NewHBox(iconTxt),
		titleLbl,
		valLbl,
		layout.NewSpacer(),
	)

	return container.NewStack(bg, container.NewVBox(
		container.NewVBox(widget.NewLabel(" "), content, widget.NewLabel(" ")),
	))
}

// ── Accent KPI card (white bg with colored left border) ────────────────────
func accentCard(title, value, subtitle string, c color.Color) fyne.CanvasObject {
	border := canvas.NewRectangle(c)
	border.SetMinSize(fyne.NewSize(4, 60))

	titleLbl := canvas.NewText(title, colTextMed)
	titleLbl.TextSize = 11

	valLbl := canvas.NewText(value, colTextDark)
	valLbl.TextSize = 20
	valLbl.TextStyle = fyne.TextStyle{Bold: true}

	subLbl := canvas.NewText(subtitle, c)
	subLbl.TextSize = 10
	subLbl.TextStyle = fyne.TextStyle{Bold: true}

	content := container.NewVBox(titleLbl, valLbl, subLbl)
	return container.NewHBox(border, widget.NewLabel(" "), content)
}

// ── Page Header Bar ────────────────────────────────────────────────────────
func pageHeader(title, subtitle string) fyne.CanvasObject {
	bg := canvas.NewRectangle(colGrayBg)
	bg.SetMinSize(fyne.NewSize(0, 58))

	h := canvas.NewText("  "+title, colDark)
	h.TextSize = 17
	h.TextStyle = fyne.TextStyle{Bold: true}

	s := canvas.NewText("  "+subtitle, colTextMed)
	s.TextSize = 11

	return container.NewStack(bg,
		container.NewVBox(
			widget.NewLabel(" "),
			container.NewVBox(h, s),
			widget.NewLabel(" "),
		),
	)
}

// ── Section Title with separator ──────────────────────────────────────────
func sectionTitle(title string) fyne.CanvasObject {
	lbl := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	sep := canvas.NewRectangle(colBorder)
	sep.SetMinSize(fyne.NewSize(0, 1))
	return container.NewVBox(lbl, sep)
}

// ── Badge / Status indicator ──────────────────────────────────────────────
func badgeText(status string) string {
	switch status {
	case "Paid", "Active", "Received", "Present":
		return "● " + status
	case "Partial", "Sent", "Half-day", "OK":
		return "● " + status
	case "Credit", "Packed", "Created":
		return "● " + status
	case "Absent", "Expired", "Overdue", "Deactivated":
		return "● " + status
	case "LOW":
		return "● " + status
	default:
		return status
	}
}

// ── Search Input ──────────────────────────────────────────────────────────
func searchBar(placeHolder string, onChanged func(string)) *widget.Entry {
	entry := widget.NewEntry()
	entry.SetPlaceHolder("🔍 " + placeHolder)
	entry.OnChanged = onChanged
	return entry
}

// ── Styled Table ──────────────────────────────────────────────────────────
func newTable(headers []string, getData func() [][]string) *widget.Table {
	t := widget.NewTable(
		func() (int, int) {
			data := getData()
			return len(data) + 1, len(headers)
		},
		func() fyne.CanvasObject {
			l := widget.NewLabel("")
			l.Wrapping = fyne.TextTruncate
			return l
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			lbl := obj.(*widget.Label)
			if id.Row == 0 {
				lbl.SetText(headers[id.Col])
				lbl.TextStyle = fyne.TextStyle{Bold: true}
				lbl.Alignment = fyne.TextAlignLeading
				return
			}
			data := getData()
			if id.Row-1 < len(data) && id.Col < len(data[id.Row-1]) {
				lbl.SetText(data[id.Row-1][id.Col])
				lbl.TextStyle = fyne.TextStyle{}
				lbl.Alignment = fyne.TextAlignLeading
			} else {
				lbl.SetText("")
			}
		},
	)

	// Style the header row
	t.CreateHeader = func() fyne.CanvasObject {
		l := widget.NewLabel("")
		l.TextStyle = fyne.TextStyle{Bold: true}
		return l
	}
	t.UpdateHeader = func(id widget.TableCellID, obj fyne.CanvasObject) {
		lbl := obj.(*widget.Label)
		if id.Col < len(headers) {
			lbl.SetText(headers[id.Col])
			lbl.TextStyle = fyne.TextStyle{Bold: true}
		}
	}

	return t
}

// ── Key:Value Pair Row ────────────────────────────────────────────────────
func labelPair(key, val string) fyne.CanvasObject {
	k := widget.NewLabelWithStyle(key+":", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	v := widget.NewLabel(val)
	return container.NewHBox(k, v, layout.NewSpacer())
}

// ── Info Row (small label + value) ────────────────────────────────────────
func infoRow(label, value string) fyne.CanvasObject {
	l := canvas.NewText(label, colTextMed)
	l.TextSize = 11
	v := canvas.NewText(value, colTextDark)
	v.TextSize = 11
	v.TextStyle = fyne.TextStyle{Bold: true}
	return container.NewHBox(l, v)
}

// ── Separator ─────────────────────────────────────────────────────────────
func thinSeparator() fyne.CanvasObject {
	s := canvas.NewRectangle(colBorderLight)
	s.SetMinSize(fyne.NewSize(0, 1))
	return s
}
