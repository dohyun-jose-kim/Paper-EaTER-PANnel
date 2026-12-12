// Command paper-eater-pannel starts the local backend and opens the UI in
// Chrome. This is the EV-06 packaging entry point; product features are not
// wired in yet.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/api"
)

func main() {
	root := flag.String("root", "", "paper root directory served read-only")
	browser := flag.String("browser", "chrome", "chrome: open Google Chrome; none: print the launch URL on stdout")
	flag.Parse()
	if *root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			log.Fatal(err)
		}
		*root = home
	}
	s, err := api.Start(api.Config{Root: *root})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on %s", s.Origin())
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
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	got := <-sig
	start := time.Now()
	err = s.Close()
	log.Printf("received %v; shutdown in %v err=%v", got, time.Since(start).Round(time.Millisecond), err)
}
