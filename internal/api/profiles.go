package api

import (
	"context"
	"debug/buildinfo"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/result"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

// LLM-Proposed: bind routes to canonical installed executables at startup.
// A fake directory resolves only local builds of the project fakecli command.
func InstalledRoutes(fake string) (map[cli.Name]scheduler.Route, error) {
	routes := map[cli.Name]scheduler.Route{}
	for name := range cli.DefaultProfiles {
		var path string
		var err error
		if fake != "" {
			path = filepath.Join(fake, string(name))
			info, e := os.Stat(path)
			if errors.Is(e, os.ErrNotExist) {
				path = filepath.Join(fake, "fakecli")
				info, e = os.Stat(path)
				if errors.Is(e, os.ErrNotExist) {
					continue
				}
			}
			if e != nil {
				return nil, e
			}
			if !info.Mode().IsRegular() {
				return nil, errors.New("fake executable must be a regular file")
			}
			bi, e := buildinfo.ReadFile(path)
			if e != nil || bi.Path != "github.com/dohyun-jose-kim/Paper-EaTER-PANnel/cmd/fakecli" {
				return nil, fmt.Errorf("expected cmd/fakecli at %s", path)
			}
		} else {
			path, err = exec.LookPath(string(name))
			if err != nil {
				continue
			}
		}
		path, err = filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		path, err = filepath.EvalSymlinks(path)
		if err != nil {
			return nil, err
		}
		pinned := ""
		if fake != "" {
			fp, e := paperfs.FingerprintFile(path)
			if e != nil {
				return nil, e
			}
			pinned = fp.SHA256
		}
		routes[name] = scheduler.Route{PinnedSHA256: pinned, Executable: path, Validate: result.Validate, Verify: func(ctx context.Context, c scheduler.Call) error {
			// Confirmed 2026-12-20: installed CLIs have no version restriction. The
			// scheduler independently checks account continuity and the executable
			// hash. A fake route must still identify itself as the project fake.
			if c.Profile.CLI != name {
				return errors.New("route belongs to another CLI")
			}
			if fake != "" && !slices.Contains(strings.Fields(c.Account.Version), "fakecli/v1") {
				return errors.New("expected the fake CLI")
			}
			return nil
		}}
	}
	return routes, nil
}
