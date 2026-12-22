package result

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
)

// Crop settings of the LLM-feed protocol (D22).
const (
	CropDPI    = 200
	CropMargin = 4
)

// Image is one figure, table or display equation of a Markdown result.
// File is set when the image exists; Failure explains why it does not.
type Image struct {
	ID      string    `json:"id"`
	Page    int       `json:"page,omitempty"`
	BBox    []float64 `json:"bbox,omitempty"`
	File    string    `json:"file,omitempty"` // relative to the revision folder
	Width   int       `json:"width,omitempty"`
	Height  int       `json:"height,omitempty"`
	Failure string    `json:"failure,omitempty"`
}

var (
	jsonFence = regexp.MustCompile("(?s)```json\\s*\n(.*?)\n```")
	imageLink = regexp.MustCompile(`!\[[^\]]*\]\((figures/[^)\s]+)\)`)
	safeID    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
)

// SafeImageID reports whether id is usable as a file name inside the figures folder.
func SafeImageID(id string) bool { return safeID.MatchString(id) && !strings.Contains(id, "..") }

// Images lists the regions of a Markdown result without reading the PDF. An
// entry without a usable region carries its Failure. Ids come from model
// output: only plain names pass, and a repeated id is a failure.
func Images(md string) []Image {
	var out []Image
	seen := map[string]bool{}
	usable := map[string]bool{}
	for _, m := range jsonFence.FindAllStringSubmatch(md, -1) {
		var obj map[string]json.RawMessage
		if json.Unmarshal([]byte(m[1]), &obj) != nil {
			continue
		}
		rawID, hasID := obj["id"]
		_, hasPage := obj["page"]
		_, hasBox := obj["bbox"]
		if !hasID || !hasPage && !hasBox {
			continue
		}
		var id string
		if json.Unmarshal(rawID, &id) != nil {
			id = string(rawID)
		}
		if !SafeImageID(id) {
			out = append(out, Image{ID: truncate(id), Failure: "the id is not a plain file name"})
			continue
		}
		if folded := strings.ToLower(id); seen[folded] {
			out = append(out, Image{ID: id, Failure: "the id appears more than once"})
			continue
		} else {
			seen[folded] = true
		}
		img := Image{ID: id}
		var page float64
		if json.Unmarshal(obj["page"], &page) != nil || page != math.Trunc(page) || page < 1 || page > 1e6 {
			img.Failure = "the page is not a positive integer"
		} else {
			img.Page = int(page)
		}
		switch raw := bytes.TrimSpace(obj["bbox"]); {
		case !hasBox:
			img.Failure = cmpOr(img.Failure, "there is no bbox")
		case string(raw) == "null":
			img.Failure = cmpOr(img.Failure, "the bbox is null")
		default:
			var box []float64
			if json.Unmarshal(raw, &box) != nil || len(box) != 4 || slices.ContainsFunc(box, func(v float64) bool { return math.IsNaN(v) || math.IsInf(v, 0) }) {
				img.Failure = cmpOr(img.Failure, "the bbox is not four numbers")
			} else {
				img.BBox = box
			}
		}
		if img.Failure == "" {
			usable["figures/"+id+".png"] = true
		}
		out = append(out, img)
	}
	linked := map[string]bool{}
	for _, m := range imageLink.FindAllStringSubmatch(md, -1) {
		if linked[m[1]] || usable[m[1]] {
			continue
		}
		linked[m[1]] = true
		out = append(out, Image{ID: truncate(strings.TrimSuffix(strings.TrimPrefix(m[1], "figures/"), ".png")), Failure: "the image link has no usable region"})
	}
	return out
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func truncate(s string) string {
	if r := []rune(s); len(r) > 64 {
		return string(r[:64]) + "…"
	}
	return s
}

// Check marks the images whose page is not in the PDF or whose box misses it.
func Check(images []Image, pages []poppler.Page) {
	for i := range images {
		img := &images[i]
		if img.Failure != "" {
			continue
		}
		if img.Page > len(pages) {
			img.Failure = fmt.Sprintf("page %d is not in the PDF", img.Page)
		} else if err := poppler.CheckRegion(pages[img.Page-1], box(*img)); err != nil {
			img.Failure = strings.TrimPrefix(err.Error(), poppler.ErrRegion.Error()+": ")
		}
	}
}

func box(img Image) poppler.Box {
	return poppler.Box{XMin: img.BBox[0], YMin: img.BBox[1], XMax: img.BBox[2], YMax: img.BBox[3]}
}

// Crop writes dir/<id>.png for every image that has no Failure and no file yet.
// A file that is already in dir is kept: a repeated call continues an
// earlier one. Crop sets File and the pixel size, or Failure. A failed image
// never stops the others. Check must have run.
func Crop(ctx context.Context, pdf, dir string, images []Image, pages []poppler.Page) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	for i := range images {
		img := &images[i]
		if img.Failure != "" {
			continue
		}
		base := filepath.Join(dir, img.ID)
		if w, h, ok := pngSize(base + ".png"); ok {
			img.File, img.Width, img.Height = "figures/"+img.ID+".png", w, h
			continue
		}
		w, h, err := poppler.Crop(ctx, pdf, pages[img.Page-1], box(*img), CropDPI, CropMargin, base)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			img.Failure = "the crop failed: " + err.Error()
			continue
		}
		img.File, img.Width, img.Height = "figures/"+img.ID+".png", w, h
	}
	return nil
}

// Missing counts the images that still need a crop in dir.
func Missing(dir string, images []Image) int {
	n := 0
	for _, img := range images {
		if img.Failure == "" {
			if _, _, ok := pngSize(filepath.Join(dir, img.ID+".png")); !ok {
				n++
			}
		}
	}
	return n
}

func pngSize(path string) (w, h int, ok bool) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, false
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	return cfg.Width, cfg.Height, err == nil
}
