// Package poppler wraps the Poppler command-line tools for model-free source
// extraction: page geometry (pdfinfo), word boxes in reading-order flows
// (pdftotext -bbox-layout), and page rendering (pdftoppm). Every call uses the
// CropBox (decision D23, issue #39): coordinates are PDF points with a top-left
// origin on the displayed page, which is the CropBox after /Rotate. EV-02a
// evidence is recorded in docs/evidence/ev-02.md.
package poppler

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Page is one page's geometry from pdfinfo.
type Page struct {
	Number        int
	Width, Height float64 // displayed size in points (CropBox after rotation)
	Rotate        int
	CropW, CropH  float64 // unrotated CropBox size: pdfinfo "Page size"
}

// Version returns the first line of `pdfinfo -v`.
func Version(ctx context.Context) (string, error) {
	return toolVersion(ctx, "pdfinfo")
}

// PageFrame names the page box of every Poppler call in this package. It is
// part of ToolVersions, so evidence cached in another frame is not reused.
const PageFrame = "page frame: CropBox after rotation (D23)"

// ToolVersions identifies each tool and the page frame contributing to cached
// evidence (LLM-Proposed).
func ToolVersions(ctx context.Context) (string, error) {
	versions := []string{PageFrame}
	for _, name := range []string{"pdfinfo", "pdftotext", "pdftoppm"} {
		v, err := toolVersion(ctx, name)
		if err != nil {
			return "", err
		}
		versions = append(versions, v)
	}
	return strings.Join(versions, "\n"), nil
}
func toolVersion(ctx context.Context, name string) (string, error) {
	out, err := exec.CommandContext(ctx, name, "-v").CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.SplitN(string(out), "\n", 2)[0], nil
}

var (
	reSize = regexp.MustCompile(`^Page\s+(\d+)\s+size:\s+([\d.]+) x ([\d.]+)`)
	reRot  = regexp.MustCompile(`^Page\s+(\d+)\s+rot:\s+(\d+)`)
	reNum  = regexp.MustCompile(`^Pages:\s+(\d+)`)
)

// Info returns per-page geometry for every page.
func Info(ctx context.Context, pdf string) ([]Page, error) {
	out, err := exec.CommandContext(ctx, "pdfinfo", pdf).Output()
	if err != nil {
		return nil, fmt.Errorf("pdfinfo: %w", err)
	}
	m := reNum.FindSubmatch(firstLine(out, "Pages:"))
	if m == nil {
		return nil, fmt.Errorf("pdfinfo: no page count")
	}
	n, _ := strconv.Atoi(string(m[1]))
	out, err = exec.CommandContext(ctx, "pdfinfo", "-f", "1", "-l", strconv.Itoa(n), pdf).Output()
	if err != nil {
		return nil, fmt.Errorf("pdfinfo pages: %w", err)
	}
	pages := make([]Page, n)
	for i := range pages {
		pages[i].Number = i + 1
	}
	for _, line := range strings.Split(string(out), "\n") {
		if m := reSize.FindStringSubmatch(line); m != nil {
			i, _ := strconv.Atoi(m[1])
			pages[i-1].CropW, _ = strconv.ParseFloat(m[2], 64)
			pages[i-1].CropH, _ = strconv.ParseFloat(m[3], 64)
		} else if m := reRot.FindStringSubmatch(line); m != nil {
			i, _ := strconv.Atoi(m[1])
			pages[i-1].Rotate, _ = strconv.Atoi(m[2])
		}
	}
	for i := range pages {
		p := &pages[i]
		p.Width, p.Height = p.CropW, p.CropH
		if p.Rotate%180 != 0 {
			p.Width, p.Height = p.CropH, p.CropW
		}
	}
	return pages, nil
}

func firstLine(b []byte, prefix string) []byte {
	for _, l := range bytes.Split(b, []byte("\n")) {
		if bytes.HasPrefix(l, []byte(prefix)) {
			return l
		}
	}
	return nil
}

// Box is a rectangle in points, top-left origin.
type Box struct{ XMin, YMin, XMax, YMax float64 }

// Word is one extracted word.
type Word struct {
	Box
	Text string
}

// Line, Block and Flow follow pdftotext's reading-order structure.
type Line struct {
	Box
	Words []Word
}
type Block struct {
	Box
	Lines []Line
}
type Flow struct{ Blocks []Block }

// Layout is one page's extracted structure. Width and Height are the
// displayed page size from pdfinfo. pdftotext reports the unrotated page
// size in its page element while its word boxes use displayed coordinates
// (observed with Poppler 26.12.0 on a /Rotate 90 page), so the reported size
// is kept separately and not used for geometry.
type Layout struct {
	Width, Height                 float64
	ReportedWidth, ReportedHeight float64
	Flows                         []Flow
}

type xBox struct {
	XMin float64 `xml:"xMin,attr"`
	YMin float64 `xml:"yMin,attr"`
	XMax float64 `xml:"xMax,attr"`
	YMax float64 `xml:"yMax,attr"`
}

type xDoc struct {
	Pages []struct {
		Width  float64 `xml:"width,attr"`
		Height float64 `xml:"height,attr"`
		Flows  []struct {
			Blocks []struct {
				xBox
				Lines []struct {
					xBox
					Words []struct {
						xBox
						Text string `xml:",chardata"`
					} `xml:"word"`
				} `xml:"line"`
			} `xml:"block"`
		} `xml:"flow"`
	} `xml:"body>doc>page"`
}

func (b xBox) box() Box { return Box{b.XMin, b.YMin, b.XMax, b.YMax} }

// Extract returns the layout of one page, with geometry from Info.
func Extract(ctx context.Context, pdf string, page Page) (Layout, error) {
	p := strconv.Itoa(page.Number)
	out, err := exec.CommandContext(ctx, "pdftotext", "-cropbox", "-bbox-layout", "-enc", "UTF-8", "-f", p, "-l", p, pdf, "-").Output()
	if err != nil {
		return Layout{}, fmt.Errorf("pdftotext: %w", err)
	}
	l, err := ParseBBoxLayout(out)
	if err != nil {
		return l, err
	}
	l.Width, l.Height = page.Width, page.Height
	return l, nil
}

// xmlSafe replaces characters that XML 1.0 forbids with U+FFFD. pdftotext
// copies control characters from some PDF text layers (for example U+0010
// in arXiv 2606.11275v2), which encoding/xml rejects even when not strict.
func xmlSafe(data []byte) []byte {
	ok := func(r rune) bool {
		return r == '\t' || r == '\n' || r == '\r' || (r >= 0x20 && r <= 0xD7FF) || (r >= 0xE000 && r <= 0xFFFD) || (r >= 0x10000 && r <= 0x10FFFF)
	}
	clean := true
	for _, r := range string(data) {
		if r == utf8.RuneError || !ok(r) {
			clean = false
			break
		}
	}
	if clean {
		return data
	}
	return []byte(strings.Map(func(r rune) rune {
		if !ok(r) {
			return utf8.RuneError
		}
		return r
	}, strings.ToValidUTF8(string(data), string(utf8.RuneError))))
}

// ParseBBoxLayout parses pdftotext -bbox-layout XHTML for a single page.
func ParseBBoxLayout(data []byte) (Layout, error) {
	var d xDoc
	dec := xml.NewDecoder(bytes.NewReader(xmlSafe(data)))
	dec.Strict = false
	dec.Entity = xml.HTMLEntity
	if err := dec.Decode(&d); err != nil {
		return Layout{}, fmt.Errorf("parse bbox-layout: %w", err)
	}
	if len(d.Pages) != 1 {
		return Layout{}, fmt.Errorf("parse bbox-layout: %d pages", len(d.Pages))
	}
	pg := d.Pages[0]
	l := Layout{Width: pg.Width, Height: pg.Height, ReportedWidth: pg.Width, ReportedHeight: pg.Height}
	for _, f := range pg.Flows {
		var fl Flow
		for _, b := range f.Blocks {
			bl := Block{Box: b.box()}
			for _, ln := range b.Lines {
				li := Line{Box: ln.box()}
				for _, w := range ln.Words {
					li.Words = append(li.Words, Word{Box: w.box(), Text: w.Text})
				}
				bl.Lines = append(bl.Lines, li)
			}
			fl.Blocks = append(fl.Blocks, bl)
		}
		l.Flows = append(l.Flows, fl)
	}
	return l, nil
}

// Text joins the layout in pdftotext reading order: words with spaces,
// lines with newlines, blocks with blank lines.
func (l Layout) Text() string {
	var sb strings.Builder
	for _, f := range l.Flows {
		for _, b := range f.Blocks {
			for _, ln := range b.Lines {
				for i, w := range ln.Words {
					if i > 0 {
						sb.WriteByte(' ')
					}
					sb.WriteString(w.Text)
				}
				sb.WriteByte('\n')
			}
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}

// PlainText returns the default pdftotext output of one page. It differs from
// Layout.Text in line breaks, blank lines and the closing form feed.
func PlainText(ctx context.Context, pdf string, page int) (string, error) {
	p := strconv.Itoa(page)
	out, err := exec.CommandContext(ctx, "pdftotext", "-cropbox", "-enc", "UTF-8", "-f", p, "-l", p, pdf, "-").Output()
	if err != nil {
		return "", fmt.Errorf("pdftotext: %w", err)
	}
	return strings.ToValidUTF8(string(out), string(utf8.RuneError)), nil
}

// Render writes a PNG of the displayed page (CropBox after rotation) at dpi and
// returns its path.
func Render(ctx context.Context, pdf string, page, dpi int, outDir string) (string, error) {
	base := filepath.Join(outDir, fmt.Sprintf("p%03d-%ddpi", page, dpi))
	p := strconv.Itoa(page)
	cmd := exec.CommandContext(ctx, "pdftoppm", "-cropbox", "-png", "-r", strconv.Itoa(dpi), "-f", p, "-l", p, "-singlefile", pdf, base)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("pdftoppm: %w: %s", err, out)
	}
	path := base + ".png"
	if _, err := os.Stat(path); err != nil {
		return "", err
	}
	return path, nil
}

// Transform maps page points (top-left origin, displayed page) to pixels of a
// render at DPI, and back.
type Transform struct{ DPI float64 }

func (t Transform) scale() float64 { return t.DPI / 72 }

// ToPixels maps a point box to pixel coordinates.
func (t Transform) ToPixels(b Box) Box {
	s := t.scale()
	return Box{b.XMin * s, b.YMin * s, b.XMax * s, b.YMax * s}
}

// ToPoints maps a pixel box to point coordinates.
func (t Transform) ToPoints(b Box) Box {
	s := t.scale()
	return Box{b.XMin / s, b.YMin / s, b.XMax / s, b.YMax / s}
}
