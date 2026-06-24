package ui

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// ── App colour palette ─────────────────────────────────────────────────────
var (
	colBlue    = color.RGBA{R: 33, G: 150, B: 243, A: 255}
	colBlueL   = color.RGBA{R: 227, G: 242, B: 253, A: 255}
	colGreen   = color.RGBA{R: 56, G: 142, B: 60, A: 255}
	colGreenL  = color.RGBA{R: 232, G: 245, B: 233, A: 255}
	colOrange  = color.RGBA{R: 230, G: 81, B: 0, A: 255}
	colOrangeL = color.RGBA{R: 255, G: 243, B: 224, A: 255}
	colRed     = color.RGBA{R: 211, G: 47, B: 47, A: 255}
	colRedL    = color.RGBA{R: 255, G: 235, B: 238, A: 255}
	colPurple  = color.RGBA{R: 123, G: 31, B: 162, A: 255}
	colPurpleL = color.RGBA{R: 243, G: 229, B: 245, A: 255}
	colTeal    = color.RGBA{R: 0, G: 121, B: 107, A: 255}
	colTealL   = color.RGBA{R: 224, G: 242, B: 241, A: 255}
	colIndigo  = color.RGBA{R: 48, G: 63, B: 159, A: 255}
	colIndigoL = color.RGBA{R: 232, G: 234, B: 246, A: 255}
	colDark    = color.RGBA{R: 26, G: 35, B: 59, A: 255}
	colDarkMid = color.RGBA{R: 37, G: 47, B: 74, A: 255}
	colDarkLight = color.RGBA{R: 45, G: 58, B: 88, A: 255}
	colGray    = color.RGBA{R: 97, G: 97, B: 97, A: 255}
	colGrayL   = color.RGBA{R: 158, G: 158, B: 158, A: 255}
	colGrayBg  = color.RGBA{R: 245, G: 247, B: 250, A: 255}
	colWhite   = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	colText    = color.RGBA{R: 200, G: 210, B: 220, A: 255}
	colTextDark = color.RGBA{R: 33, G: 33, B: 33, A: 255}
	colTextMed  = color.RGBA{R: 100, G: 100, B: 100, A: 255}
	colTextLight = color.RGBA{R: 160, G: 170, B: 180, A: 255}
	colBorder   = color.RGBA{R: 224, G: 224, B: 224, A: 255}
	colBorderLight = color.RGBA{R: 235, G: 238, B: 241, A: 255}
	colAccent   = color.RGBA{R: 41, G: 121, B: 255, A: 255}
)

// ── Top Header Bar ──────────────────────────────────────────────────────────
func topBar(activeSection string) fyne.CanvasObject {
	bg := canvas.NewRectangle(colDark)
	bg.SetMinSize(fyne.NewSize(0, 44))

	leftTitle := canvas.NewText("  📦 InventoryPro", colWhite)
	leftTitle.TextSize = 13
	leftTitle.TextStyle = fyne.TextStyle{Bold: true}

	sep := canvas.NewRectangle(colDarkMid)
	sep.SetMinSize(fyne.NewSize(1, 18))

	sectionLbl := canvas.NewText(activeSection, colAccent)
	sectionLbl.TextSize = 13
	sectionLbl.TextStyle = fyne.TextStyle{Bold: true}

	rightInfo := canvas.NewText(time.Now().Format("Mon, 02 Jan 2006  •  15:04")+"    ", colText)
	rightInfo.TextSize = 10

	spacer := layout.NewSpacer()

	inner := container.NewHBox(
		leftTitle,
		sep,
		widget.NewLabel("  "),
		sectionLbl,
		spacer,
		rightInfo,
	)

	return container.NewStack(bg, container.NewHBox(	widget.NewLabel(" "), inner, widget.NewLabel(" ")))
}

// ── Bottom Status Bar ──────────────────────────────────────────────────────
func statusBar(recordCounts ...int) fyne.CanvasObject {
	bg := canvas.NewRectangle(colDark)
	bg.SetMinSize(fyne.NewSize(0, 26))

	total := 0
	for _, c := range recordCounts {
		total += c
	}

	left := canvas.NewText(fmt.Sprintf("   Ready  •  %d total records", total), colText)
	left.TextSize = 10

	right := canvas.NewText("InventoryPro v2.0.0 — TechMigos   ", colTextLight)
	right.TextSize = 10

	return container.NewStack(bg,
		container.NewHBox(widget.NewLabel(" "), left, layout.NewSpacer(), right, widget.NewLabel(" ")),
	)
}
