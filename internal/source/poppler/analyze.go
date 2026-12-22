package poppler

import (
	"image"
	"image/color"
	"math"
	"sort"
	"strings"
	"unicode"
)

// InkBox returns the bounding box of dark pixels (luma < 128) inside r, or
// false when r has no ink.
func InkBox(img image.Image, r image.Rectangle) (image.Rectangle, bool) {
	r = r.Intersect(img.Bounds())
	minX, minY, maxX, maxY := math.MaxInt, math.MaxInt, -1, -1
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y < 128 {
				minX, minY = min(minX, x), min(minY, y)
				maxX, maxY = max(maxX, x), max(maxY, y)
			}
		}
	}
	if maxX < 0 {
		return image.Rectangle{}, false
	}
	return image.Rect(minX, minY, maxX+1, maxY+1), true
}

// Drift is the disagreement, in points, between a word box and the ink found
// around it in a render, measured along the text advance axis: x for
// horizontal text, y for vertical text (for example on a /Rotate 90 page).
// The cross axis includes ascender/descender space and is not compared.
type Drift struct {
	Word     string
	Vertical bool
	Start    float64 // ink start edge minus box start edge
	End      float64 // ink end edge minus box end edge
	NoInk    bool
	Region   Box
}

// MeasureDrift compares each word box with the rendered ink within a margin
// of marginPt points along the advance axis. Only words of at least 3
// letters or digits are measured, so punctuation and thin glyphs do not
// dominate. A box taller than it is wide is treated as vertical text.
func MeasureDrift(img image.Image, l Layout, t Transform, marginPt float64) []Drift {
	var out []Drift
	s := t.DPI / 72
	m := marginPt * s
	for _, f := range l.Flows {
		for _, b := range f.Blocks {
			for _, ln := range b.Lines {
				for _, w := range ln.Words {
					if alnum(w.Text) < 3 {
						continue
					}
					px := t.ToPixels(w.Box)
					vertical := (w.YMax - w.YMin) > (w.XMax - w.XMin)
					var r image.Rectangle
					if vertical {
						r = image.Rect(int(px.XMin), int(px.YMin-m), int(math.Ceil(px.XMax)), int(math.Ceil(px.YMax+m)))
					} else {
						r = image.Rect(int(px.XMin-m), int(px.YMin), int(math.Ceil(px.XMax+m)), int(math.Ceil(px.YMax)))
					}
					ink, ok := InkBox(img, r)
					d := Drift{Word: w.Text, Vertical: vertical, Region: w.Box, NoInk: !ok}
					if ok && vertical {
						d.Start = float64(ink.Min.Y)/s - w.YMin
						d.End = float64(ink.Max.Y)/s - w.YMax
					} else if ok {
						d.Start = float64(ink.Min.X)/s - w.XMin
						d.End = float64(ink.Max.X)/s - w.XMax
					}
					out = append(out, d)
				}
			}
		}
	}
	return out
}

func alnum(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

// Quantile returns the q-quantile (0..1) of xs by nearest rank.
func Quantile(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	c := append([]float64(nil), xs...)
	sort.Float64s(c)
	i := int(math.Ceil(q*float64(len(c)))) - 1
	return c[max(0, min(i, len(c)-1))]
}

// ColumnReport describes reading order on a two-column page.
type ColumnReport struct {
	TwoColumn  bool
	Blocks     int
	Inversions int // a right-column block read before a later left-column block
}

// Columns classifies body blocks by the page centre line and counts reading
// order inversions. Blocks that cross the centre (titles, wide figures) are
// ignored.
func Columns(l Layout) ColumnReport {
	mid := l.Width / 2
	var seq []int // 0 left, 1 right
	left, right := 0, 0
	for _, f := range l.Flows {
		for _, b := range f.Blocks {
			if len(b.Lines) < 2 {
				continue
			}
			switch {
			case b.XMax <= mid+2:
				seq = append(seq, 0)
				left++
			case b.XMin >= mid-2:
				seq = append(seq, 1)
				right++
			}
		}
	}
	r := ColumnReport{TwoColumn: left >= 2 && right >= 2, Blocks: len(seq)}
	seenRight := false
	for _, c := range seq {
		if c == 1 {
			seenRight = true
		} else if seenRight {
			r.Inversions++
		}
	}
	return r
}

// TextFeatures counts features that stress extraction fidelity.
type TextFeatures struct {
	Ligatures       int // U+FB00..U+FB06 left in output
	HyphenBreaks    int // a line ending in "-" followed by a lowercase start
	Greek           int
	MathSymbols     int // Unicode Sm category
	PrivateUse      int // unmapped glyphs (U+E000..U+F8FF)
	Replacement     int // U+FFFD
	CaptionLines    int // lines starting with Figure/Fig./Table + number
	EquationNumbers int // lines ending with "(n)"
}

// Features scans a layout.
func Features(l Layout) TextFeatures {
	var tf TextFeatures
	var lines []string
	for _, f := range l.Flows {
		for _, b := range f.Blocks {
			for _, ln := range b.Lines {
				ws := make([]string, len(ln.Words))
				for i, w := range ln.Words {
					ws[i] = w.Text
				}
				lines = append(lines, strings.Join(ws, " "))
			}
		}
	}
	for i, s := range lines {
		for _, r := range s {
			switch {
			case r >= 0xFB00 && r <= 0xFB06:
				tf.Ligatures++
			case unicode.In(r, unicode.Greek):
				tf.Greek++
			case unicode.Is(unicode.Sm, r):
				tf.MathSymbols++
			case r >= 0xE000 && r <= 0xF8FF:
				tf.PrivateUse++
			case r == 0xFFFD:
				tf.Replacement++
			}
		}
		if strings.HasSuffix(s, "-") && i+1 < len(lines) {
			if r := []rune(lines[i+1]); len(r) > 0 && unicode.IsLower(r[0]) {
				tf.HyphenBreaks++
			}
		}
		if isCaption(s) {
			tf.CaptionLines++
		}
		if isEqNumber(s) {
			tf.EquationNumbers++
		}
	}
	return tf
}

func isCaption(s string) bool {
	for _, p := range []string{"Figure ", "Fig. ", "Table ", "FIG. ", "TABLE "} {
		if rest, ok := strings.CutPrefix(s, p); ok && len(rest) > 0 && (unicode.IsDigit(rune(rest[0])) || rest[0] == 'S') {
			return true
		}
	}
	return false
}

func isEqNumber(s string) bool {
	i := strings.LastIndexByte(s, '(')
	if i < 0 || !strings.HasSuffix(s, ")") || len(s)-i > 7 || len(s)-i < 3 {
		return false
	}
	digits := 0
	for _, r := range s[i+1 : len(s)-1] {
		switch {
		case unicode.IsDigit(r):
			digits++
		case r != '.' && r != 'a' && r != 'b':
			return false
		}
	}
	return i > 0 && digits > 0
}
