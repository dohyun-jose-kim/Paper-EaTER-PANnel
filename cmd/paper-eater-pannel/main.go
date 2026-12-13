// Command paper-eater-pannel starts the local backend and opens the UI in
// Chrome, with scheduler-backed lifecycle and an optional native launcher.
package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/api"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/lifecycle"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/benchmark"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
)

func main() {
	dataRoot := flag.String("data-root", "", "application data directory")
	fakeDir := flag.String("dev-fake-cli", "", "directory containing fake provider binaries")
	browser := flag.String("browser", "chrome", "chrome: open Google Chrome; none: print the launch URL on stdout")
	launcher := flag.Bool("launcher", false, "print launcher credentials on stdout without opening a browser")
	referenceFile := flag.String("benchmark-reference", "", "optional JSON reference transcripts by paper digest and page")
	flag.Parse()
	support, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	productRoot := filepath.Join(support, "Paper-EaTER-PANnel")
	support = productRoot
	if *fakeDir != "" {
		support += "-dev"
	}
	if *dataRoot == "" {
		*dataRoot = support
	}
	*dataRoot, err = filepath.Abs(*dataRoot)
	if err != nil {
		log.Fatal(err)
	}
	if *fakeDir != "" {
		support = *dataRoot
		if err := separateDevRoot(productRoot, support); err != nil {
			log.Fatal(err)
		}
	}
	papers := filepath.Join(*dataRoot, "papers")
	tmp := filepath.Join(*dataRoot, "tmp")
	for _, dir := range []string{*dataRoot, papers, tmp} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			log.Fatal(err)
		}
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sig)
	cfg := api.Config{Root: papers}
	if err := os.MkdirAll(support, 0700); err != nil {
		log.Fatal(err)
	}
	db, err := sqlite.Open(context.Background(), filepath.Join(support, "app.sqlite"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	routes, err := api.InstalledRoutes(*fakeDir)
	if err != nil {
		log.Fatal(err)
	}
	sched, err := scheduler.Open(db, scheduler.Config{Root: papers, Routes: routes})
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := sched.Close(); err != nil {
			log.Print(err)
		}
	}()
	var reference benchmark.Reference
	if *referenceFile != "" {
		data, err := os.ReadFile(*referenceFile)
		if err != nil {
			log.Fatal(err)
		}
		if err := json.Unmarshal(data, &reference); err != nil {
			log.Fatalf("benchmark reference: %v", err)
		}
	}
	cfg.Benchmark = func(ctx context.Context) ([]benchmark.Record, error) { return benchmark.Read(ctx, sched, reference) }
	cfg.Loop = &api.Loop{Scheduler: sched, Routes: routes, TempDir: tmp}
	lc := lifecycle.New(sched, nil)
	cfg.Lifecycle = lc
	if err := checkFileVault(*dataRoot, fileVaultStatus); err != nil {
		log.Printf("FileVault status: %v", err)
	}
	cfg.AckWarning = func(id string) error { return ackWarning(*dataRoot, id) }
	cfg.PendingWarning = func() (*api.FileVaultNotice, error) { return pendingWarning(*dataRoot) }
	s, err := api.Start(cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on %s", s.Origin())
	if *launcher {
		if err := json.NewEncoder(os.Stdout).Encode(map[string]string{"origin": s.Origin(), "token": s.Token()}); err != nil {
			log.Fatal(err)
		}
	} else {
		switch *browser {
		case "chrome":
			if err := exec.Command("open", "-a", "Google Chrome", s.URL()).Run(); err != nil {
				log.Printf("open Chrome failed: %v; open the launch URL manually", err)
			}
		case "none":
			fmt.Println(s.URL())
		default:
			log.Fatalf("unknown -browser %q", *browser)
		}
	}
	select {
	case <-sig:
		lc.Logout()
		<-lc.Done()
	case <-lc.Done():
	}
	if err := s.Close(); err != nil {
		log.Print(err)
	}
}

// Resolve existing ancestors before creating either root. A first launch may
// have no Application Support directory or database yet.
func resolvedPath(path string) (string, error) {
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		parent, err := resolvedPath(filepath.Dir(path))
		if err != nil {
			return "", err
		}
		return filepath.Join(parent, filepath.Base(path)), nil
	}
	return filepath.EvalSymlinks(path)
}

func separateDevRoot(product, dev string) error {
	product, err := resolvedPath(product)
	if err != nil {
		return err
	}
	dev, err = resolvedPath(dev)
	if err != nil {
		return err
	}
	// Default macOS volumes compare filenames without regard to case.
	p := strings.TrimRight(strings.ToLower(product), "/") + "/"
	d := strings.TrimRight(strings.ToLower(dev), "/") + "/"
	overlap := errors.New("fake mode requires a separate data root")
	if strings.HasPrefix(d, p) || strings.HasPrefix(p, d) {
		return overlap
	}
	// A separate root can still redirect its database or working directories.
	for _, name := range []string{"papers", "tmp", "app.sqlite", "app.sqlite-shm", "app.sqlite-wal"} {
		path, err := resolvedPath(filepath.Join(dev, name))
		if err != nil {
			return err
		}
		if strings.HasPrefix(strings.ToLower(path)+"/", p) {
			return overlap
		}
	}
	productDB, err := os.Stat(filepath.Join(product, "app.sqlite"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	devDB, err := os.Stat(filepath.Join(dev, "app.sqlite"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if os.SameFile(productDB, devDB) {
		return overlap
	}
	return nil
}

func fileVaultStatus() (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/fdesetup", "status").CombinedOutput()
	off := strings.Contains(string(out), "FileVault is Off")
	if !off && !strings.Contains(string(out), "FileVault is On") {
		return false, fmt.Errorf("unknown status (%v)", err)
	}
	return off, nil
}

func readNotice(root string) (api.FileVaultNotice, error) {
	var notice api.FileVaultNotice
	data, err := os.ReadFile(filepath.Join(root, "filevault.json"))
	if errors.Is(err, os.ErrNotExist) {
		return notice, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &notice)
		if notice.Off && notice.ID == "" {
			notice.ID = "filevault-legacy"
		}
	}
	return notice, err
}
func checkFileVault(root string, status func() (bool, error)) error {
	off, err := status()
	if err != nil {
		return err
	}
	old, err := readNotice(root)
	if err != nil {
		return err
	}
	n := api.FileVaultNotice{Off: off}
	if off {
		n.ID = old.ID
		if !old.Off || n.ID == "" {
			n.ID = "filevault-" + rand.Text()
		}
		n.Warning = "FileVault is off. Paper data is stored without FileVault protection."
	} else {
		if err := os.Remove(filepath.Join(root, "filevault-warning-issued")); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	b, err := json.Marshal(n)
	if err != nil {
		return err
	}
	return paperfs.WriteAtomic(filepath.Join(root, "filevault.json"), b, 0600)
}
func pendingWarning(root string) (*api.FileVaultNotice, error) {
	n, err := readNotice(root)
	if err != nil || !n.Off {
		return nil, err
	}
	_, err = os.Stat(filepath.Join(root, "filevault-warning-issued"))
	if errors.Is(err, os.ErrNotExist) {
		return &n, nil
	}
	return nil, err
}
func ackWarning(root, id string) error {
	n, err := readNotice(root)
	if err != nil {
		return err
	}
	if !n.Off || id == "" || n.ID != id {
		return os.ErrNotExist
	}
	return paperfs.WriteImmutable(filepath.Join(root, "filevault-warning-issued"), []byte(id))
}
