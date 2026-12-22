package poppler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func needPoppler(t *testing.T) {
	t.Helper()
	for _, b := range []string{"pdfinfo", "pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(b); err != nil {
			t.Skip("poppler not installed")
		}
	}
}

const sample = `<?xml version="1.0"?><html xmlns="http://www.w3.org/1999/xhtml"><head><title>T&apos;s</title></head><body><doc>
<page width="612.000000" height="792.000000"><flow><block xMin="10" yMin="20" xMax="100" yMax="30">
<line xMin="10" yMin="20" xMax="100" yMax="30"><word xMin="10" yMin="20" xMax="40" yMax="30">α&amp;β</word><word xMin="45" yMin="20" xMax="100" yMax="30">ﬁne</word></line>
</block></flow></page></doc></body></html>`

func TestParseBBoxLayout(t *testing.T) {
	l, err := ParseBBoxLayout([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if l.Width != 612 || len(l.Flows) != 1 || l.Flows[0].Blocks[0].Lines[0].Words[0].Text != "α&β" {
		t.Fatalf("%+v", l)
	}
	f := Features(l)
	if f.Greek != 2 || f.Ligatures != 1 {
		t.Fatalf("%+v", f)
	}
}

func TestTransformRoundTrip(t *testing.T) {
	for _, dpi := range []float64{72, 150, 300} {
		tr := Transform{dpi}
		b := Box{58.5, 75.208357, 294.753096, 119.979922}
		r := tr.ToPoints(tr.ToPixels(b))
		if math.Abs(r.XMin-b.XMin)+math.Abs(r.YMax-b.YMax) > 1e-9 {
			t.Fatalf("dpi %v: %+v", dpi, r)
		}
	}
}

func TestPatterns(t *testing.T) {
	for s, want := range map[string]bool{"Figure 3: x": true, "Table S1": true, "Figures show": false, "Fig. 2.": true} {
		if isCaption(s) != want {
			t.Errorf("caption %q", s)
		}
	}
	for s, want := range map[string]bool{"E = mc2 (12)": true, "see (a)": false, "(3)": false, "x (1.2)": true} {
		if isEqNumber(s) != want {
			t.Errorf("eq %q", s)
		}
	}
}

func TestColumnInversions(t *testing.T) {
	blk := func(x0, x1 float64) Block {
		return Block{Box: Box{XMin: x0, XMax: x1}, Lines: []Line{{}, {}}}
	}
	l := Layout{Width: 600, Flows: []Flow{{Blocks: []Block{blk(310, 550), blk(50, 290), blk(50, 290), blk(310, 550)}}}}
	if r := Columns(l); !r.TwoColumn || r.Inversions != 2 {
		t.Fatalf("%+v", r)
	}
}

// rotatedPDF builds a one-page PDF with /Rotate 90 and a text marker placed
// near the top-left of the unrotated media box.
func rotatedPDF() []byte {
	content := "BT /F1 24 Tf 72 700 Td (ROTATEDMARKER) Tj ET"
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Rotate 90 /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offs := make([]int, len(objs))
	for i, o := range objs {
		offs[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	x := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, x)
	return b.Bytes()
}

func TestRotatedPage(t *testing.T) {
	needPoppler(t)
	ctx := context.Background()
	dir := t.TempDir()
	pdf := filepath.Join(dir, "rot.pdf")
	os.WriteFile(pdf, rotatedPDF(), 0o644)
	pages, err := Info(ctx, pdf)
	if err != nil {
		t.Fatal(err)
	}
	p := pages[0]
	if p.Rotate != 90 || p.Width != 792 || p.Height != 612 {
		t.Fatalf("geometry %+v", p)
	}
	l, err := Extract(ctx, pdf, p)
	if err != nil {
		t.Fatal(err)
	}
	if l.Width != 792 || !strings.Contains(l.Text(), "ROTATEDMARKER") {
		t.Fatalf("layout w=%v text=%q", l.Width, l.Text())
	}
	t.Logf("pdftotext reported page %vx%v; displayed %vx%v", l.ReportedWidth, l.ReportedHeight, l.Width, l.Height)
	png150, err := Render(ctx, pdf, 1, 150, dir)
	if err != nil {
		t.Fatal(err)
	}
	f, _ := os.Open(png150)
	img, err := png.Decode(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() < b.Dy() {
		t.Fatalf("render not landscape: %v", b)
	}
	ds := MeasureDrift(img, l, Transform{150}, 3)
	if len(ds) != 1 || ds[0].NoInk {
		t.Fatalf("rotated word box does not cover rendered ink: %+v", ds)
	}
	t.Logf("rotated word box %+v vertical=%v drift start=%.2fpt end=%.2fpt", ds[0].Region, ds[0].Vertical, ds[0].Start, ds[0].End)
	if !ds[0].Vertical || math.Abs(ds[0].Start) > 2 || math.Abs(ds[0].End) > 2 {
		t.Fatalf("rotated drift too large: %+v", ds[0])
	}
}

// TestFixtureSurvey runs over testdata/fixtures when EV02_OUT names an output
// directory. It writes survey.json with per-page measurements.
func TestFixtureSurvey(t *testing.T) {
	out := os.Getenv("EV02_OUT")
	if out == "" {
		t.Skip("set EV02_OUT to run the fixture survey")
	}
	needPoppler(t)
	ctx := context.Background()
	pdfs, _ := filepath.Glob("../../../testdata/fixtures/*.pdf")
	if len(pdfs) == 0 {
		t.Skip("no fixtures downloaded")
	}
	type pageRow struct {
		File                 string
		Page                 int
		Words                int
		Columns              ColumnReport
		Features             TextFeatures
		DriftN               int
		NoInk                int
		DriftP50, DriftP95   float64
		DriftMax             float64
		WorstWord            string
		WorstStart, WorstEnd float64
		RenderMS150          int64
	}
	var rows []pageRow
	for _, pdf := range pdfs {
		pages, err := Info(ctx, pdf)
		if err != nil {
			t.Fatal(err)
		}
		rdir := filepath.Join(out, "renders", strings.TrimSuffix(filepath.Base(pdf), ".pdf"))
		os.MkdirAll(rdir, 0o755)
		for _, pg := range pages {
			l, err := Extract(ctx, pdf, pg)
			if err != nil {
				t.Fatal(err)
			}
			r := pageRow{File: filepath.Base(pdf), Page: pg.Number, Columns: Columns(l), Features: Features(l)}
			for _, f := range l.Flows {
				for _, b := range f.Blocks {
					for _, ln := range b.Lines {
						r.Words += len(ln.Words)
					}
				}
			}
			png150, err := Render(ctx, pdf, pg.Number, 150, rdir)
			if err != nil {
				t.Fatal(err)
			}
			fh, _ := os.Open(png150)
			img, err := png.Decode(fh)
			fh.Close()
			if err != nil {
				t.Fatal(err)
			}
			var abs []float64
			for _, d := range MeasureDrift(img, l, Transform{150}, 1.5) { // below the ~2.5 pt inter-word space
				if d.NoInk {
					r.NoInk++
					continue
				}
				m := max(math.Abs(d.Start), math.Abs(d.End))
				abs = append(abs, m)
				if m > r.DriftMax {
					r.DriftMax, r.WorstWord, r.WorstStart, r.WorstEnd = m, d.Word, d.Start, d.End
				}
			}
			r.DriftN = len(abs)
			r.DriftP50, r.DriftP95 = Quantile(abs, .5), Quantile(abs, .95)
			if r.DriftN == 0 {
				r.DriftP50, r.DriftP95 = 0, 0
			}
			rows = append(rows, r)
		}
	}
	b, _ := json.MarshalIndent(rows, "", " ")
	if err := os.WriteFile(filepath.Join(out, "survey.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("surveyed %d pages", len(rows))
}

// pdftotext can emit XML-forbidden control characters from a PDF text layer.
func TestParseBBoxLayoutControlCharacter(t *testing.T) {
	doc := `<html><body><doc><page width="612" height="792"><flow><block xMin="1" yMin="2" xMax="3" yMax="4"><line xMin="1" yMin="2" xMax="3" yMax="4"><word xMin="1" yMin="2" xMax="3" yMax="4">a` + "\x10" + `b</word></line></block></flow></page></doc></body></html>`
	l, err := ParseBBoxLayout([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Flows) != 1 || l.Flows[0].Blocks[0].Lines[0].Words[0].Text != "a\uFFFDb" {
		t.Fatalf("layout %+v", l)
	}
}
