package service

import (
	"bytes"
	"fmt"
	"image/color"
	"os"

	"github.com/fogleman/gg"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
)

const (
	ogWidth  = 1200
	ogHeight = 630
	ogPad    = 70
)

type OGImageRenderer struct {
	regular    *opentype.Font
	bold       *opentype.Font
	supportsJP bool
}

func NewOGImageRenderer(regularPath, boldPath string) (*OGImageRenderer, error) {
	regular, err := loadOGFont(regularPath, goregular.TTF)
	if err != nil {
		return nil, err
	}
	bold, err := loadOGFont(boldPath, gobold.TTF)
	if err != nil {
		return nil, err
	}
	return &OGImageRenderer{
		regular:    regular,
		bold:       bold,
		supportsJP: fontHasGlyph(regular, '日') && fontHasGlyph(bold, '日'),
	}, nil
}

func loadOGFont(path string, fallback []byte) (*opentype.Font, error) {
	data := fallback
	if path != "" {
		if b, err := os.ReadFile(path); err == nil {
			data = b
		}
	}
	return opentype.Parse(data)
}

func fontHasGlyph(f *opentype.Font, r rune) bool {
	var buf sfnt.Buffer
	idx, err := f.GlyphIndex(&buf, r)
	return err == nil && idx != 0
}

func (r *OGImageRenderer) face(bold bool, size float64) (font.Face, error) {
	src := r.regular
	if bold {
		src = r.bold
	}
	return opentype.NewFace(src, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

func withAlpha(c color.RGBA, a uint8) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: a}
}

func (r *OGImageRenderer) Render(d *Dashboard) ([]byte, error) {
	dc := gg.NewContext(ogWidth, ogHeight)

	bg := gg.NewLinearGradient(0, 0, ogWidth, ogHeight)
	bg.AddColorStop(0, ThemeSurface)
	bg.AddColorStop(1, ThemeSurfaceAlt)
	dc.SetFillStyle(bg)
	dc.DrawRectangle(0, 0, ogWidth, ogHeight)
	dc.Fill()

	glow := gg.NewRadialGradient(ogWidth-160, 80, 10, ogWidth-160, 80, 460)
	glow.AddColorStop(0, withAlpha(ThemePrimary, 110))
	glow.AddColorStop(1, withAlpha(ThemePrimary, 0))
	dc.SetFillStyle(glow)
	dc.DrawRectangle(0, 0, ogWidth, ogHeight)
	dc.Fill()

	labels := ogLabelsEN
	if r.supportsJP {
		labels = ogLabelsJA
	}

	if err := r.drawTopLabel(dc, labels.eyebrow); err != nil {
		return nil, err
	}

	name := d.DisplayName
	if name == "" {
		name = labels.placeholderName
	}
	if err := r.drawDisplayName(dc, name); err != nil {
		return nil, err
	}

	if err := r.drawStreakPill(dc, d.CurrentStreak, labels); err != nil {
		return nil, err
	}

	if err := r.drawTodayStat(dc, d, labels); err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := dc.EncodePNG(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (r *OGImageRenderer) drawTopLabel(dc *gg.Context, text string) error {
	face, err := r.face(true, 24)
	if err != nil {
		return err
	}
	dc.SetFontFace(face)
	dc.SetColor(ThemeAccent)
	dc.DrawString(text, ogPad, 64)
	return nil
}

func (r *OGImageRenderer) drawDisplayName(dc *gg.Context, name string) error {
	face, err := r.face(true, 58)
	if err != nil {
		return err
	}
	dc.SetFontFace(face)
	dc.SetColor(ThemeTextPrimary)
	name = truncateToWidth(dc, name, 760)
	dc.DrawString(name, ogPad, 150)
	return nil
}

func (r *OGImageRenderer) drawStreakPill(dc *gg.Context, streak int, labels ogLabels) error {
	face, err := r.face(true, 30)
	if err != nil {
		return err
	}
	dc.SetFontFace(face)

	text := fmt.Sprintf("%s %d %s", labels.streak, streak, labels.days)
	w, _ := dc.MeasureString(text)

	pillW := w + 56
	pillH := 56.0
	x := float64(ogWidth) - ogPad - pillW
	y := 36.0

	dc.SetColor(ThemeSurfaceRaised)
	dc.DrawRoundedRectangle(x, y, pillW, pillH, pillH/2)
	dc.Fill()

	dc.SetColor(ThemeAccent)
	dc.DrawStringAnchored(text, x+pillW/2, y+pillH/2, 0.5, 0.4)
	return nil
}

func (r *OGImageRenderer) drawTodayStat(dc *gg.Context, d *Dashboard, labels ogLabels) error {
	labelFace, err := r.face(false, 26)
	if err != nil {
		return err
	}
	dc.SetFontFace(labelFace)
	dc.SetColor(ThemeTextSecondary)
	dc.DrawString(labels.today, ogPad, 270)

	bigFace, err := r.face(true, 150)
	if err != nil {
		return err
	}
	dc.SetFontFace(bigFace)
	dc.SetColor(ThemeTextPrimary)
	numStr := fmt.Sprintf("%d", d.TodayMinutes)
	dc.DrawString(numStr, ogPad, 430)
	numW, _ := dc.MeasureString(numStr)

	unitFace, err := r.face(true, 44)
	if err != nil {
		return err
	}
	dc.SetFontFace(unitFace)
	dc.SetColor(ThemeTextSecondary)
	dc.DrawStringAnchored(labels.minutes, ogPad+numW+18, 430, 0, 0)

	barX := float64(ogPad)
	barY := 470.0
	barW := 480.0
	barH := 18.0

	dc.SetColor(ThemeSurfaceRaised)
	dc.DrawRoundedRectangle(barX, barY, barW, barH, barH/2)
	dc.Fill()

	ratio := 0.0
	if d.TargetMinutes > 0 {
		ratio = float64(d.TodayMinutes) / float64(d.TargetMinutes)
		if ratio > 1 {
			ratio = 1
		}
	}
	if ratio > 0 {
		fillColor := ThemePrimary
		if d.Achieved {
			fillColor = ThemeAccent
		}
		dc.SetColor(fillColor)
		w := barW * ratio
		if w < barH {
			w = barH
		}
		dc.DrawRoundedRectangle(barX, barY, w, barH, barH/2)
		dc.Fill()
	}

	goalFace, err := r.face(false, 24)
	if err != nil {
		return err
	}
	dc.SetFontFace(goalFace)
	dc.SetColor(ThemeTextSecondary)
	goalText := fmt.Sprintf("%s %d %s", labels.goal, d.TargetMinutes, labels.minutes)
	if d.Achieved {
		goalText += "  " + labels.achieved
	}
	dc.DrawString(goalText, barX, barY+barH+34)

	return nil
}

func truncateToWidth(dc *gg.Context, s string, maxWidth float64) string {
	w, _ := dc.MeasureString(s)
	if w <= maxWidth {
		return s
	}
	runes := []rune(s)
	for len(runes) > 1 {
		runes = runes[:len(runes)-1]
		candidate := string(runes) + "…"
		w, _ := dc.MeasureString(candidate)
		if w <= maxWidth {
			return candidate
		}
	}
	return "…"
}

type ogLabels struct {
	eyebrow         string
	placeholderName string
	today           string
	minutes         string
	goal            string
	achieved        string
	streak          string
	days            string
}

var ogLabelsEN = ogLabels{
	eyebrow:         "STUDY LOG",
	placeholderName: "Anonymous",
	today:           "TODAY'S STUDY TIME",
	minutes:         "MIN",
	goal:            "GOAL",
	achieved:        "ACHIEVED",
	streak:          "STREAK",
	days:            "DAYS",
}

var ogLabelsJA = ogLabels{
	eyebrow:         "STUDY LOG",
	placeholderName: "ななしさん",
	today:           "本日の学習時間",
	minutes:         "分",
	goal:            "目標",
	achieved:        "達成",
	streak:          "連続",
	days:            "日",
}
