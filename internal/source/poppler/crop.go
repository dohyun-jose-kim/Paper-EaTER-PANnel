package poppler

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"
)

// ErrRegion means that a box cannot be cropped from its page.
var ErrRegion = errors.New("region is not usable")

// CheckRegion reports whether box lies at least partly on the page.
func CheckRegion(page Page, box Box) error {
	if !(box.XMin < box.XMax && box.YMin < box.YMax) || box.XMax <= 0 || box.YMax <= 0 || box.XMin >= page.Width || box.YMin >= page.Height {
		return fmt.Errorf("%w: box [%g %g %g %g] is empty or outside page %d (%.1f x %.1f pt)", ErrRegion, box.XMin, box.YMin, box.XMax, box.YMax, page.Number, page.Width, page.Height)
	}
	return nil
}

// Crop writes outBase+".png": the region box (points, displayed CropBox frame,
// top-left origin) of the page at dpi, with margin points on each side, limited
// to the page. It returns the pixel size. The file appears only when the crop is
// complete.
func Crop(ctx context.Context, pdf string, page Page, box Box, dpi int, margin float64, outBase string) (w, h int, err error) {
	if err = CheckRegion(page, box); err != nil {
		return 0, 0, err
	}
	k := float64(dpi) / 72
	x0, y0 := math.Max(0, box.XMin-margin), math.Max(0, box.YMin-margin)
	x1, y1 := math.Min(page.Width, box.XMax+margin), math.Min(page.Height, box.YMax+margin)
	px, py := math.Floor(x0*k), math.Floor(y0*k)
	w, h = int(math.Ceil(x1*k)-px), int(math.Ceil(y1*k)-py)
	n := strconv.Itoa(page.Number)
	part := outBase + ".part"
	cmd := exec.CommandContext(ctx, "pdftoppm", "-cropbox", "-f", n, "-l", n, "-r", strconv.Itoa(dpi),
		"-x", strconv.Itoa(int(px)), "-y", strconv.Itoa(int(py)), "-W", strconv.Itoa(w), "-H", strconv.Itoa(h),
		"-png", "-singlefile", pdf, part)
	if out, err := cmd.CombinedOutput(); err != nil {
		os.Remove(part + ".png")
		return 0, 0, fmt.Errorf("pdftoppm: %w: %s", err, out)
	}
	if err := os.Rename(part+".png", outBase+".png"); err != nil {
		return 0, 0, err
	}
	return w, h, nil
}
