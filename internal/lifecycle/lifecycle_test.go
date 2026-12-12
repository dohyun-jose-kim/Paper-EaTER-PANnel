package lifecycle

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

type blockedWork struct{ stops, forced int }

func (*blockedWork) Snapshot() Progress                { return Progress{Phase: "processing"} }
func (w *blockedWork) StopOrderly(ctx context.Context) { w.stops++; <-ctx.Done() }
func (w *blockedWork) ForceStop()                      { w.forced++ }

func TestStopBounds(t *testing.T) {
	for _, tc := range []struct {
		name   string
		logout bool
		bound  time.Duration
	}{
		{"slow interactive", false, 10 * time.Second}, {"logout during stop", true, 5 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := new(blockedWork)
				l := New(w, nil)
				if err := l.Quit("force", "tab"); err != ErrChoice {
					t.Fatal(err)
				}
				l.Quit("stop", "tab")
				l.Quit("stop", "dock")
				if tc.logout {
					time.Sleep(time.Second)
					l.Logout()
				}
				time.Sleep(tc.bound - time.Millisecond)
				synctest.Wait()
				if st := l.Snapshot(); st.ForceAvailable || st.Phase != "stopping" {
					t.Fatal(st)
				}
				time.Sleep(time.Millisecond)
				synctest.Wait()
				if !tc.logout {
					if !l.Snapshot().ForceAvailable {
						t.Fatal("force unavailable")
					}
					l.Quit("force", "tab")
				}
				<-l.Done()
				synctest.Wait()
				if w.stops != 1 || w.forced != 1 || l.Snapshot().Phase != "stopped" || l.Snapshot().ForceAvailable {
					t.Fatal(w, l.Snapshot())
				}
			})
		})
	}
}
func TestOrderlyAndProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(NewFakeRun(nil), nil)
		for _, tc := range []struct {
			advance time.Duration
			phase   string
			done    int
			long    bool
		}{
			{0, "processing", 0, false}, {30 * time.Second, "processing", 2, false}, {LongCallThreshold, "processing", 2, true}, {45 * time.Second, "waiting", 5, false},
		} {
			time.Sleep(tc.advance)
			s := l.Snapshot()
			if s.Phase != tc.phase || s.Done != tc.done || s.ReviewsWaiting != tc.done || s.LongCall != tc.long || s.Planned != 5 {
				t.Fatal(s)
			}
		}
		l.Logout()
		time.Sleep(time.Second)
		if l.Snapshot().Phase != "stopping" {
			t.Fatal(l.Snapshot())
		}
		<-l.Done()
	})
}

func TestQuitQuestions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		idle := New(nil, nil)
		idle.Connect("tab")
		if got := idle.Ask(t.Context(), "dock"); got.Choice != "stop" || idle.Snapshot().Phase != "stopped" {
			t.Fatal(got)
		}
		l := New(NewFakeRun(nil), nil)
		if got := l.Ask(t.Context(), "dock"); got != (Result{Via: "none"}) {
			t.Fatal(got)
		}
		l.Connect("tab")
		for _, choice := range []string{"cancel", "background", "disconnect", "withdraw"} {
			ctx, cancel := context.WithCancel(t.Context())
			result := make(chan Result, 1)
			go func() { result <- l.Ask(ctx, "dock") }()
			synctest.Wait()
			q := l.Snapshot().Ask
			if q == nil || q.Source != "dock" {
				t.Fatal(q)
			}
			if err := l.Answer(q.ID, "force"); err != ErrChoice {
				t.Fatal(err)
			}
			switch choice {
			case "disconnect":
				l.Disconnect("tab")
				if (<-result).Via != "none" {
					t.Fatal("no fallback")
				}
				l.Connect("tab")
			case "withdraw":
				cancel()
				<-result
			default:
				if err := l.Answer(q.ID, choice); err != nil {
					t.Fatal(err)
				}
				if got := <-result; got != (Result{Via: "tab", Choice: choice}) {
					t.Fatal(got)
				}
				if err := l.Quit(choice, "dock"); err != nil || l.Snapshot().Phase != "processing" || l.Snapshot().Background != (choice == "background") {
					t.Fatal(err, l.Snapshot())
				}
			}
			cancel()
			if err := l.Answer(q.ID, "stop"); err != ErrQuestion {
				t.Fatal(err)
			}
		}
	})
}
func TestPresence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(NewFakeRun(nil), nil)
		notices := make(chan bool, 4)
		l.SetPublisher(func(kind string, v any) {
			if kind == "tab-closed" {
				notices <- v.(map[string]any)["closingBeacon"].(bool)
			}
		})
		l.Connect("tab")
		l.Connect("tab")
		l.Disconnect("tab")
		time.Sleep(TabGrace)
		l.Disconnect("tab")
		time.Sleep(TabGrace - time.Millisecond)
		l.Connect("tab")
		time.Sleep(TabGrace)
		l.Closing()
		l.Disconnect("tab")
		l.Connect("spine")
		time.Sleep(TabGrace - time.Millisecond)
		synctest.Wait()
		if len(notices) != 0 {
			t.Fatal("premature notice")
		}
		time.Sleep(time.Millisecond)
		synctest.Wait()
		if len(notices) != 1 || !<-notices {
			t.Fatal("missing intentional close")
		}
		if s := l.Snapshot(); s.Tabs != 0 || s.Spines != 1 || s.Phase != "processing" {
			t.Fatal(s)
		}
		l.Connect("tab")
		l.Disconnect("tab")
		l.Quit("background", "spine")
		time.Sleep(TabGrace)
		synctest.Wait()
		if len(notices) != 0 {
			t.Fatal("background close notice")
		}
	})
}

func TestCancelDisplayedCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(NewFakeRun(nil), nil)
		time.Sleep(3*time.Second + 9*time.Nanosecond)
		current := l.Snapshot().Current
		if !l.CancelCall(current) || l.CancelCall(current) {
			t.Fatal("expected only the displayed call to be cancelled")
		}
		s := l.Snapshot()
		if s.Done != 1 || s.ReviewsWaiting != 0 || s.Current == current || s.ElapsedS >= 4 {
			t.Fatal(s)
		}
	})
}
