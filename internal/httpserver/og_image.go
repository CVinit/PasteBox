package httpserver

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"sync"
)

var (
	ogImageOnce  sync.Once
	ogImageBytes []byte
)

// ogImagePNG returns a deterministic 1200x630 Swiss Instrument branded PNG
// social preview card generated with the Go standard library (zero external deps).
func ogImagePNG() []byte {
	ogImageOnce.Do(func() {
		const (
			width  = 1200
			height = 630
		)
		canvas := image.NewRGBA(image.Rect(0, 0, width, height))

		bgPaper := color.RGBA{R: 244, G: 246, B: 248, A: 255}    // #f4f6f8
		cardWhite := color.RGBA{R: 255, G: 255, B: 255, A: 255}  // #ffffff
		borderLine := color.RGBA{R: 214, G: 221, B: 229, A: 255} // #d6dde5
		inkDark := color.RGBA{R: 17, G: 20, B: 23, A: 255}       // #111417
		inkMuted := color.RGBA{R: 82, G: 94, B: 108, A: 255}     // #525e6c
		brandTeal := color.RGBA{R: 15, G: 118, B: 110, A: 255}   // #0f766e
		tealSoft := color.RGBA{R: 230, G: 244, B: 241, A: 255}   // #e6f4f1
		pillBg := color.RGBA{R: 238, G: 241, B: 244, A: 255}     // #eef1f4

		fillRect(canvas, 0, 0, width, height, bgPaper)

		// Subtle Swiss architectural grid lines on outer canvas.
		gridLine := color.RGBA{R: 233, G: 237, B: 242, A: 255}
		for x := 60; x < width; x += 60 {
			fillRect(canvas, x, 0, x+1, height, gridLine)
		}
		for y := 60; y < height; y += 60 {
			fillRect(canvas, 0, y, width, y+1, gridLine)
		}

		// Main card container with border and Courier Pine top accent bar.
		fillRect(canvas, 56, 48, width-56, height-48, borderLine)
		fillRect(canvas, 58, 50, width-58, height-50, cardWhite)
		fillRect(canvas, 58, 50, width-58, 64, brandTeal)

		// Brand icon mark (clipboard + transfer arrow motif).
		fillRect(canvas, 108, 108, 168, 168, brandTeal)
		fillRect(canvas, 122, 122, 154, 158, cardWhite)
		fillRect(canvas, 128, 114, 148, 126, tealSoft)
		fillRect(canvas, 128, 134, 148, 139, brandTeal)
		fillRect(canvas, 128, 145, 144, 150, brandTeal)

		// Brand wordmark and domain badge.
		drawPixelText(canvas, 188, 116, 6, 2, inkDark, "PASTEBOX")
		fillRect(canvas, 530, 114, 780, 162, tealSoft)
		drawPixelText(canvas, 552, 128, 3, 2, brandTeal, "PASTEBOX.ORG")

		// Main value proposition headline (2 crisp lines).
		drawPixelText(canvas, 108, 224, 6, 2, inkDark, "SEND FILES & TEXT")
		drawPixelText(canvas, 108, 294, 6, 2, brandTeal, "PICK UP ANYWHERE")

		// Subheadline capability summary.
		drawPixelText(canvas, 108, 382, 3, 2, inkMuted, "INSTANT CROSS-DEVICE TRANSFER WORKSPACE  -  NO INSTALL")

		// Divider rule.
		fillRect(canvas, 108, 444, width-108, 446, borderLine)

		// Bottom capability badges.
		pills := []struct {
			label string
			teal  bool
		}{
			{label: "6-DIGIT CODE", teal: true},
			{label: "BURN AFTER READ", teal: false},
			{label: "VIRUS SCANNED", teal: false},
			{label: "ZIP & CLI", teal: false},
		}
		px := 108
		for _, p := range pills {
			textW := measurePixelText(p.label, 3, 2)
			pw := textW + 44
			bg := pillBg
			fg := inkDark
			if p.teal {
				bg = tealSoft
				fg = brandTeal
			}
			fillRect(canvas, px, 478, px+pw, 532, bg)
			drawPixelText(canvas, px+22, 494, 3, 2, fg, p.label)
			px += pw + 20
		}

		var buf bytes.Buffer
		_ = png.Encode(&buf, canvas)
		ogImageBytes = buf.Bytes()
	})
	return ogImageBytes
}

func fillRect(dst *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	draw.Draw(dst, image.Rect(x0, y0, x1, y1), &image.Uniform{C: c}, image.Point{}, draw.Src)
}

func measurePixelText(text string, scale int, gapCols int) int {
	if len(text) == 0 {
		return 0
	}
	cols := len(text)*5 + (len(text)-1)*gapCols
	return cols * scale
}

func drawPixelText(dst *image.RGBA, x, y, scale, gapCols int, c color.RGBA, text string) {
	cursorX := x
	for i := 0; i < len(text); i++ {
		glyph, ok := ogGlyphs[text[i]]
		if !ok {
			glyph = ogGlyphs[' ']
		}
		for row := 0; row < 7; row++ {
			bits := glyph[row]
			for col := 0; col < 5; col++ {
				if (bits>>(4-col))&1 == 1 {
					px := cursorX + col*scale
					py := y + row*scale
					fillRect(dst, px, py, px+scale, py+scale, c)
				}
			}
		}
		cursorX += (5 + gapCols) * scale
	}
}

// 5x7 uppercase bitmap font covering A-Z, 0-9, and punctuation used on the OG card.
var ogGlyphs = map[byte][7]uint8{
	' ': {0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
	'-': {0x00, 0x00, 0x00, 0x1f, 0x00, 0x00, 0x00},
	'.': {0x00, 0x00, 0x00, 0x00, 0x00, 0x0c, 0x0c},
	'&': {0x0c, 0x12, 0x14, 0x08, 0x15, 0x12, 0x0d},
	'0': {0x0e, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0e},
	'1': {0x04, 0x0c, 0x04, 0x04, 0x04, 0x04, 0x0e},
	'2': {0x0e, 0x11, 0x01, 0x06, 0x08, 0x10, 0x1f},
	'3': {0x1f, 0x02, 0x04, 0x02, 0x01, 0x11, 0x0e},
	'4': {0x02, 0x06, 0x0a, 0x12, 0x1f, 0x02, 0x02},
	'5': {0x1f, 0x10, 0x1e, 0x01, 0x01, 0x11, 0x0e},
	'6': {0x06, 0x08, 0x10, 0x1e, 0x11, 0x11, 0x0e},
	'7': {0x1f, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	'8': {0x0e, 0x11, 0x11, 0x0e, 0x11, 0x11, 0x0e},
	'9': {0x0e, 0x11, 0x11, 0x0f, 0x01, 0x02, 0x0c},
	'A': {0x0e, 0x11, 0x11, 0x1f, 0x11, 0x11, 0x11},
	'B': {0x1e, 0x11, 0x11, 0x1e, 0x11, 0x11, 0x1e},
	'C': {0x0e, 0x11, 0x10, 0x10, 0x10, 0x11, 0x0e},
	'D': {0x1c, 0x12, 0x11, 0x11, 0x11, 0x12, 0x1c},
	'E': {0x1f, 0x10, 0x10, 0x1e, 0x10, 0x10, 0x1f},
	'F': {0x1f, 0x10, 0x10, 0x1e, 0x10, 0x10, 0x10},
	'G': {0x0e, 0x11, 0x10, 0x17, 0x11, 0x11, 0x0f},
	'H': {0x11, 0x11, 0x11, 0x1f, 0x11, 0x11, 0x11},
	'I': {0x0e, 0x04, 0x04, 0x04, 0x04, 0x04, 0x0e},
	'J': {0x07, 0x02, 0x02, 0x02, 0x02, 0x12, 0x0c},
	'K': {0x11, 0x12, 0x14, 0x18, 0x14, 0x12, 0x11},
	'L': {0x10, 0x10, 0x10, 0x10, 0x10, 0x10, 0x1f},
	'M': {0x11, 0x1b, 0x15, 0x15, 0x11, 0x11, 0x11},
	'N': {0x11, 0x19, 0x15, 0x13, 0x11, 0x11, 0x11},
	'O': {0x0e, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0e},
	'P': {0x1e, 0x11, 0x11, 0x1e, 0x10, 0x10, 0x10},
	'Q': {0x0e, 0x11, 0x11, 0x11, 0x15, 0x12, 0x0d},
	'R': {0x1e, 0x11, 0x11, 0x1e, 0x14, 0x12, 0x11},
	'S': {0x0f, 0x10, 0x10, 0x0e, 0x01, 0x01, 0x1e},
	'T': {0x1f, 0x04, 0x04, 0x04, 0x04, 0x04, 0x04},
	'U': {0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0e},
	'V': {0x11, 0x11, 0x11, 0x11, 0x11, 0x0a, 0x04},
	'W': {0x11, 0x11, 0x11, 0x15, 0x15, 0x1b, 0x11},
	'X': {0x11, 0x11, 0x0a, 0x04, 0x0a, 0x11, 0x11},
	'Y': {0x11, 0x11, 0x0a, 0x04, 0x04, 0x04, 0x04},
	'Z': {0x1f, 0x01, 0x02, 0x04, 0x08, 0x10, 0x1f},
}
