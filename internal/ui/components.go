package ui

import (
"fyne.io/fyne/v2"
"fyne.io/fyne/v2/canvas"
"fyne.io/fyne/v2/container"
"fyne.io/fyne/v2/layout"
"fyne.io/fyne/v2/widget"
"image/color"
)

// statCard renders a colour-coded KPI card.
func statCard(title, value string, c color.Color) fyne.CanvasObject {
bg := canvas.NewRectangle(c)
bg.SetMinSize(fyne.NewSize(155, 100))

t := widget.NewLabel(title)
t.Alignment = fyne.TextAlignCenter

v := canvas.NewText(value, colWhite)
v.TextSize = 22
v.TextStyle = fyne.TextStyle{Bold: true}
v.Alignment = fyne.TextAlignCenter

return container.NewStack(bg,
container.NewVBox(layout.NewSpacer(), t, v, layout.NewSpacer()),
)
}

// pageHeader renders a dark header bar with title + subtitle.
func pageHeader(title, subtitle string) fyne.CanvasObject {
bg := canvas.NewRectangle(colDark)
bg.SetMinSize(fyne.NewSize(0, 60))

h := canvas.NewText("  "+title, colWhite)
h.TextSize = 17
h.TextStyle = fyne.TextStyle{Bold: true}

s := canvas.NewText("  "+subtitle, colText)
s.TextSize = 11

return container.NewStack(bg,
container.NewVBox(layout.NewSpacer(), h, s, layout.NewSpacer()),
)
}

// sectionTitle renders a bold label with a separator line.
func sectionTitle(title string) fyne.CanvasObject {
lbl := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
sep := widget.NewSeparator()
return container.NewVBox(lbl, sep)
}

// badgeText returns a colour-coded status text.
func badgeText(status string) string {
switch status {
case "Paid", "Active", "Received", "Present":
return "[OK] " + status
case "Partial", "Sent", "Half-day":
return "[!]  " + status
case "Credit", "Packed", "Created":
return "[--] " + status
case "Absent", "Expired", "Overdue":
return "[X]  " + status
default:
return status
}
}

// newTable builds a styled table from headers + row data.
// data is a slice of rows; each row is a slice of column strings.
func newTable(headers []string, getData func() [][]string) *widget.Table {
t := widget.NewTable(
func() (int, int) { return len(getData()) + 1, len(headers) },
func() fyne.CanvasObject { return widget.NewLabel("") },
func(id widget.TableCellID, obj fyne.CanvasObject) {
lbl := obj.(*widget.Label)
if id.Row == 0 {
lbl.SetText(headers[id.Col])
lbl.TextStyle = fyne.TextStyle{Bold: true}
return
}
rows := getData()
if id.Row-1 < len(rows) && id.Col < len(rows[id.Row-1]) {
lbl.SetText(rows[id.Row-1][id.Col])
lbl.TextStyle = fyne.TextStyle{}
} else {
lbl.SetText("")
}
},
)
return t
}

// labelPair renders key: value side by side.
func labelPair(key, val string) fyne.CanvasObject {
k := widget.NewLabelWithStyle(key+":", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
v := widget.NewLabel(val)
return container.NewHBox(k, v, layout.NewSpacer())
}
