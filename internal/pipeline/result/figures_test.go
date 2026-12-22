package result

import (
	"context"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
)

const fixtures = "../../../00_Bechmarking-History--putative/000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/SCRIPTS-without-LLM/fixtures"

func TestImagesRejectUnsafeInput(t *testing.T) {
	md := strings.NewReplacer("~", "`").Replace(`
~~~json
{"id": "fig-1", "page": 1, "bbox": [50, 80, 100, 120]}
~~~
~~~json
{"id": "FIG-1", "page": 1, "bbox": [50, 80, 100, 120]}
~~~
~~~json
{"id": "../../etc/passwd", "page": 1, "bbox": [50, 80, 100, 120]}
~~~
~~~json
{"id": "a/b", "page": 1, "bbox": [50, 80, 100, 120]}
~~~
~~~json
{"id": "tab-1", "page": 2, "bbox": null}
~~~
~~~json
{"id": "eq-1", "page": 0, "bbox": [1, 2, 3, 4]}
~~~
~~~json
{"id": "eq-2", "page": 1, "bbox": [1, 2, 3]}
~~~
~~~json
{"title": "metadata block, not an image"}
~~~
![Fig. 3](figures/fig-3.png) ![Fig. 1](figures/fig-1.png)
`)
	got := map[string]string{}
	for _, img := range Images(md) {
		got[img.ID] = img.Failure
	}
	want := map[string]bool{"fig-1": false, "FIG-1": true, "../../etc/passwd": true, "a/b": true, "tab-1": true, "eq-1": true, "eq-2": true, "fig-3": true}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for id, failed := range want {
		if f, ok := got[id]; !ok || (f != "") != failed {
			t.Errorf("%q: failure %q, want failed=%v", id, f, failed)
		}
	}
}

// The fixtures differ in CropBox offset and rotation. In all of them the dark
// square sits at [60 80 140 140] in the displayed frame.
func TestCropFixtures(t *testing.T) {
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		t.Skip("poppler not installed")
	}
	for _, name := range []string{"media-equals-crop.pdf", "cropbox-offset.pdf", "rotate-90.pdf", "cropbox-offset-and-rotate-90.pdf"} {
		t.Run(name, func(t *testing.T) {
			pdf := filepath.Join(fixtures, name)
			pages, err := poppler.Info(context.Background(), pdf)
			if err != nil {
				t.Fatal(err)
			}
			md := strings.NewReplacer("~", "`").Replace("~~~json\n{\"id\": \"sq\", \"page\": 1, \"bbox\": [60, 80, 140, 140]}\n~~~\n~~~json\n{\"id\": \"off\", \"page\": 1, \"bbox\": [5000, 80, 5100, 140]}\n~~~\n~~~json\n{\"id\": \"p9\", \"page\": 9, \"bbox\": [60, 80, 140, 140]}\n~~~\n")
			imgs := Images(md)
			Check(imgs, pages)
			dir := t.TempDir()
			if err = Crop(context.Background(), pdf, dir, imgs, pages); err != nil {
				t.Fatal(err)
			}
			if imgs[0].File != "figures/sq.png" || imgs[1].Failure == "" || imgs[2].Failure == "" || imgs[1].File != "" || imgs[2].File != "" {
				t.Fatalf("%+v", imgs)
			}
			// 80 x 60 pt plus 4 pt on each side, at 200 dpi.
			if imgs[0].Width != 245 || imgs[0].Height != 189 {
				t.Errorf("size %dx%d", imgs[0].Width, imgs[0].Height)
			}
			f, err := os.Open(filepath.Join(dir, "sq.png"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			img, err := png.Decode(f)
			if err != nil {
				t.Fatal(err)
			}
			lum := func(x, y int) uint8 { return color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y }
			if v := lum(imgs[0].Width/2, imgs[0].Height/2); v > 64 {
				t.Errorf("centre luminance %d, want dark", v)
			}
			if v := lum(2, 2); v < 192 {
				t.Errorf("margin luminance %d, want white", v)
			}
			if _, err := os.Stat(filepath.Join(dir, "off.png")); err == nil {
				t.Error("an unusable box produced a file")
			}
			// A second call keeps the finished image and the missing count falls to zero.
			if n := Missing(dir, imgs); n != 0 {
				t.Errorf("missing %d", n)
			}
		})
	}
}
