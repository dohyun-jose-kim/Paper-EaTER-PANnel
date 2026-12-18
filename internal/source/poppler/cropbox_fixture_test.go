package poppler

import (
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// The fixtures are the synthetic PDFs of the LLM-feed protocol scripts (D23,
// issue #39). They share one layout in the displayed frame and differ only in
// MediaBox, CropBox and /Rotate. Expected coordinates come from their geometry.
const cropFixtures = "../../../00_Bechmarking-History--putative/000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/SCRIPTS-without-LLM/fixtures"

type cropExpected struct {
	Square  [4]float64 `json:"square_fig_1"`
	Mark    [2]float64 `json:"mark_anchor"`
	Numbers []struct {
		Label  string     `json:"label"`
		Anchor [2]float64 `json:"anchor"`
	} `json:"equation_numbers"`
	Fixtures []struct {
		PDF       string     `json:"pdf"`
		Crop      [4]float64 `json:"crop_box"`
		Rotate    int        `json:"rotate"`
		Displayed [2]float64 `json:"displayed_size"`
	} `json:"fixtures"`
}

func contains(b Box, x, y float64) bool {
	return b.XMin <= x && x <= b.XMax && b.YMin <= y && y <= b.YMax
}

func luminance(img image.Image, x, y int) uint8 {
	return color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y
}

func TestCropBoxAndRotationFixtures(t *testing.T) {
	needPoppler(t)
	raw, err := os.ReadFile(filepath.Join(cropFixtures, "expected-marker-boxes-in-displayed-cropbox-frame.json"))
	if err != nil {
		t.Fatalf("fixtures missing (moved?): %v", err)
	}
	var want cropExpected
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, fx := range want.Fixtures {
		t.Run(fx.PDF, func(t *testing.T) {
			pdf := filepath.Join(cropFixtures, fx.PDF)
			pages, err := Info(ctx, pdf)
			if err != nil {
				t.Fatal(err)
			}
			p := pages[0]
			if p.Rotate != fx.Rotate || p.Width != fx.Displayed[0] || p.Height != fx.Displayed[1] {
				t.Fatalf("geometry %+v, want displayed %v rotate %d", p, fx.Displayed, fx.Rotate)
			}
			if p.CropW != fx.Crop[2]-fx.Crop[0] || p.CropH != fx.Crop[3]-fx.Crop[1] {
				t.Fatalf("CropBox size %vx%v, want box %v", p.CropW, p.CropH, fx.Crop)
			}

			l, err := Extract(ctx, pdf, p)
			if err != nil {
				t.Fatal(err)
			}
			words := map[string]Box{}
			for _, f := range l.Flows {
				for _, b := range f.Blocks {
					for _, ln := range b.Lines {
						for _, w := range ln.Words {
							words[w.Text] = w.Box
						}
					}
				}
			}
			if b, ok := words["MARK"]; !ok || !contains(b, want.Mark[0], want.Mark[1]) {
				t.Errorf("MARK box %+v does not contain %v", b, want.Mark)
			}
			for _, n := range want.Numbers {
				if b, ok := words["("+n.Label+")"]; !ok || !contains(b, n.Anchor[0], n.Anchor[1]) {
					t.Errorf("(%s) box %+v does not contain %v", n.Label, b, n.Anchor)
				}
			}

			dir := t.TempDir()
			path, err := Render(ctx, pdf, 1, 150, dir)
			if err != nil {
				t.Fatal(err)
			}
			fh, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(fh)
			fh.Close()
			if err != nil {
				t.Fatal(err)
			}
			tr := Transform{150}
			size := img.Bounds().Size()
			if math.Abs(float64(size.X)-p.Width*150/72) > 1 || math.Abs(float64(size.Y)-p.Height*150/72) > 1 {
				t.Fatalf("render %v, want displayed %vx%v pt at 150 dpi", size, p.Width, p.Height)
			}
			sq := tr.ToPixels(Box{want.Square[0], want.Square[1], want.Square[2], want.Square[3]})
			if v := luminance(img, int((sq.XMin+sq.XMax)/2), int((sq.YMin+sq.YMax)/2)); v > 64 {
				t.Errorf("square centre luminance %d, want dark", v)
			}
			out := tr.ToPixels(Box{want.Square[0] - 3, want.Square[1] - 3, want.Square[2] + 3, want.Square[3] + 3})
			for _, pt := range [][2]float64{{out.XMin, out.YMin}, {out.XMax, out.YMax}} {
				if v := luminance(img, int(pt[0]), int(pt[1])); v < 192 {
					t.Errorf("pixel 3 pt outside the square at %v has luminance %d, want white", pt, v)
				}
			}
			for _, d := range MeasureDrift(img, l, tr, 1.5) {
				if d.NoInk {
					t.Errorf("word %q box has no rendered ink", d.Word)
				}
			}
		})
	}
}
