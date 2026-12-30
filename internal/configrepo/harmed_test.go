package configrepo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// What an upload brings is harmed by something else at each step of its way to
// its place, up to the last look at it, in every form that can be published. It is
// never taken for what was tried, and what could be published before can be after:
// nothing that was there goes for something that did not come whole.
func TestWhatIsHarmedOnItsWayTakesNothingAway(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	whole, sent := inFiles(t, w.objects()), w.uploaded(t, w.bundle)
	half := func(ext string) func(string) error {
		return func(file string) error {
			raw, err := os.ReadFile(file)
			if err != nil || filepath.Ext(file) != ext {
				return err
			}
			_ = os.Chmod(file, 0o600)
			return os.WriteFile(file, raw[:len(raw)/2], 0o600)
		}
	}
	harms := map[string]func(file string) error{
		"its pack is cut":  half(".pack"),
		"its index is cut": half(".idx"),
		"its pack goes": func(file string) error {
			if filepath.Ext(file) != ".pack" {
				return nil
			}
			return os.Remove(file)
		},
		"all of it goes": os.Remove,
	}
	for _, form := range forms {
		t.Run(form, func(t *testing.T) {
			t.Parallel()
			base := w.inForm(t, form, false)
			if w.publishes(photo(t, base)) != nil {
				return
			}
			times := 0
			for name, harm := range harms {
				for n, harmed := 0, true; harmed; n++ {
					s, at, step, looked := photo(t, base), 0, "", false
					harmed = false
					place := filepath.Join(s.stagingDir(testKey), w.staged.Commit)
					was := looksLike(place)
					still(s).step = func(is, path string) {
						if !slices.Contains(places, is) || step == "mended" {
							return
						}
						if at++; at != n+1 {
							// A file in the place of a directory has to go first: it holds nothing.
							if harmed && !looked && is == "mend" && strings.HasPrefix(path, place) && path != filepath.Join(place, "objects", "pack") {
								t.Errorf("%s at %d %s: then %s goes", name, n, step, filepath.Base(path))
							}
							if !harmed && is == "mended" { // the last look is over
								step = is
							}
							looked = looked || !harmed && is == "synced"
							return
						}
						harmed, step = true, is
						files, _ := filepath.Glob(filepath.Join(s.stagingDir(testKey), incomingPrefix+"*", "objects", "pack", "*"))
						there, _ := filepath.Glob(filepath.Join(place, "objects", "pack", "*"))
						for _, file := range there {
							if _, old := was[file[len(place):]]; !old {
								files = append(files, file)
							}
						}
						for _, file := range files {
							if err := harm(file); err != nil {
								t.Error(err)
							}
						}
					}
					_, err := sent.comes(t, s)
					still(s).step = func(string, string) {}
					if !harmed {
						break
					}
					times++
					how := fmt.Sprintf("%s at %d %s, answered %v", name, n, step, err)
					if violationsOf(err) != nil {
						t.Errorf("%s: refused", how)
					}
					if err == nil && inFiles(t, filepath.Join(place, "objects")) != whole {
						t.Errorf("%s: it is not what was sent", how)
					}
					if !maps.Equal(looksLike(place), was) {
						if err := w.publishes(photo(t, s)); err != nil {
							t.Errorf("%s: published: %v", how, err)
						}
						if _, err := sent.comes(t, s); err != nil || inFiles(t, filepath.Join(place, "objects")) != whole {
							t.Errorf("%s: sent again: %v", how, err)
						}
					}
					if names := waiting(t, s); strings.Join(names, " ") != w.staged.Commit {
						t.Errorf("%s: there is %v", how, names)
					}
				}
			}
			t.Logf("%d times", times)
		})
	}
}

// What was there cannot go back to its place, and what came is harmed: then it is
// not removed with the request's directory, but by a sweep a quarter of an hour
// later. The next upload mends the commit all the same.
func TestWhatCannotGoBackIsNotRemoved(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	s := w.inForm(t, "loose", false)
	was := bytesUnder(w.placeIn(s))
	var stuck []string
	when(t, s, "mended", "", func(string) {
		stuck, _ = filepath.Glob(filepath.Join(s.stagingDir(testKey), incomingPrefix+"*", "out", "*"))
		for _, path := range stuck {
			refused.Store(path, true)
		}
		packs, _ := filepath.Glob(filepath.Join(w.placeIn(s), "pack", "*.pack"))
		if len(stuck) == 0 || len(packs) != 1 || os.Remove(packs[0]) != nil {
			t.Errorf("%d are out, %d packs", len(stuck), len(packs))
		}
	})
	var log bytes.Buffer
	service := &Service{store: s, log: slog.New(slog.NewTextHandler(&log, nil))}
	again := func() error {
		_, err := service.receive(context.Background(), tenant.Scope{TenantID: testKey.TenantID}, testKey.ScopeID, w.head.Commit, bytes.NewReader(w.bundle))
		return err
	}
	if err := again(); err == nil || violationsOf(err) != nil {
		t.Errorf("answered %v", err)
	}
	still(s).step = func(string, string) {}
	if said := log.String(); strings.Count(said, "\n") != 1 || !strings.Contains(said, "level=ERROR") ||
		!strings.Contains(said, "could not be put back\" scope="+filepath.Base(s.stagingDir(testKey))+" count=1\n") {
		t.Errorf("said: %s", said)
	}
	if err := w.publishes(photo(t, s)); err == nil || violationsOf(err) != nil {
		t.Errorf("published: %v", err)
	}
	if len(stuck) == 0 {
		t.Fatal("nothing went")
	}
	is := slices.Collect(maps.Values(bytesUnder(filepath.Dir(stuck[0]))))
	for name, raw := range was {
		if !slices.Contains(is, raw) {
			t.Errorf("%s is removed", name)
		}
	}
	log.Reset()
	if err := again(); err != nil || inFiles(t, w.placeIn(s)) != inFiles(t, w.objects()) || log.Len() > 0 {
		t.Errorf("sent again: %v, and said: %s", err, log.String())
	}
	at := time.Now().Add(unfinished + time.Minute)
	s.now = fixedClock(at)
	s.sweep(s.stagingDir(testKey))
	if names := waiting(t, s); len(names) > 1 {
		t.Errorf("there is %v", names)
	}
}

// What came is harmed, and one of its files cannot go away again: it stays beside
// what was there, all of which is back. The log is told, and the next upload has
// the commit whole.
func TestWhatCameAndCannotGoIsTold(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	for _, form := range []string{"loose", "v1 index", "a .keep", "no pack"} {
		for _, ext := range []string{".pack", ".idx"} {
			t.Run(form+", "+ext, func(t *testing.T) {
				t.Parallel()
				s := w.inForm(t, form, false)
				was := looksLike(w.placeIn(s))
				var stays string
				when(t, s, "synced", "", func(string) {
					files, _ := filepath.Glob(filepath.Join(w.placeIn(s), "pack", "*"))
					for _, file := range files {
						if _, old := was[file[len(w.placeIn(s)):]]; old {
							continue
						}
						if filepath.Ext(file) == ext {
							stays = file
							refused.Store(file, true)
						}
						if filepath.Ext(file) == ".pack" {
							if err := errors.Join(os.Chmod(file, 0o600), os.WriteFile(file, []byte("PACK"), 0o600)); err != nil {
								t.Error(err)
							}
						}
					}
				})
				var log bytes.Buffer
				service := &Service{store: s, log: slog.New(slog.NewTextHandler(&log, nil))}
				again := func() error {
					_, err := service.receive(context.Background(), tenant.Scope{TenantID: testKey.TenantID}, testKey.ScopeID, w.head.Commit, bytes.NewReader(w.bundle))
					return err
				}
				if err := again(); err == nil || violationsOf(err) != nil || stays == "" {
					t.Fatalf("answered %v, %q stays", err, stays)
				}
				still(s).step = func(string, string) {}
				if said := log.String(); strings.Count(said, "level=ERROR") != 1 || strings.Count(said, "\n") != 1 || !strings.Contains(said, " count=1\n") {
					t.Errorf("said: %s", said)
				}
				now := looksLike(w.placeIn(s))
				for name, is := range was {
					if now[name] != is && name != "" && name != "/pack" {
						t.Errorf("%q is not as it was", name)
					}
				}
				log.Reset()
				refused.Delete(stays)
				if err := again(); err != nil || inFiles(t, w.placeIn(s)) != inFiles(t, w.objects()) || log.Len() > 0 {
					t.Errorf("sent again: %v, and said: %s", err, log.String())
				}
				if err := w.publishes(s); err != nil {
					t.Errorf("published: %v", err)
				}
			})
		}
	}
}

// The process ends while everything goes back. What waits is then what was there,
// what came, harmed, or some of both: it can be published or the server says that
// this is its fault, and one more upload makes it whole.
func TestTheProcessEndsWhileItGoesBack(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	whole, sent := inFiles(t, w.objects()), w.uploaded(t, w.bundle)
	for _, form := range []string{"loose", "v1 index", "another pack under its name", "a .keep"} {
		for _, step := range []string{"synced", "mended"} {
			for _, ext := range []string{".pack", ".idx"} {
				t.Run(form+", "+step+", "+ext, func(t *testing.T) {
					t.Parallel()
					s := w.inForm(t, form, false)
					was := looksLike(w.placeIn(s))
					when(t, s, step, "", func(string) {
						files, _ := filepath.Glob(filepath.Join(w.placeIn(s), "pack", "*"+ext))
						for _, file := range files {
							if _, old := was[file[len(w.placeIn(s)):]]; !old {
								if err := errors.Join(os.Chmod(file, 0o600), os.Truncate(file, 40)); err != nil {
									t.Error(err)
								}
							}
						}
					})
					var ended []*Store
					when(t, s, "undo", "", func(string) { ended = append(ended, photo(t, s)) })
					if _, err := sent.comes(t, s); err == nil {
						t.Error("it was taken for what was tried")
					}
					still(s).step = func(string, string) {}
					could := 0
					for n, next := range append(ended, s) {
						err := w.publishes(photo(t, next))
						if err == nil {
							could++
						} else if n == len(ended) || violationsOf(err) != nil || errors.Is(err, ErrUnknownCommit) {
							t.Errorf("ended before %d of %d: published: %v", n+1, len(ended), err)
						}
						if _, err := sent.comes(t, next); err != nil || inFiles(t, w.placeIn(next)) != whole {
							t.Errorf("ended before %d of %d: sent again: %v", n+1, len(ended), err)
						}
					}
					t.Logf("%d of %d can be published without that", could, len(ended)+1)
				})
			}
		}
	}
}

// At each step of an upload the same commit is published, which waits for no lock,
// and sent once more to another server, which waits for the lock of staging: it
// begins when the first is done.
func TestTwoUploadsMendOneAfterTheOther(t *testing.T) {
	t.Parallel()
	w := aWaitingScope(t)
	whole, sent := inFiles(t, w.objects()), w.uploaded(t, w.bundle)
	server := func(s *Store) *Store {
		other := newStoreOn(t, s.root, &fakeScanner{})
		other.now = s.now
		return other
	}
	for _, form := range []string{"loose", "v1 index", "another pack under its name"} {
		t.Run(form, func(t *testing.T) {
			t.Parallel()
			for n, came := 0, true; came; n++ {
				s := w.inForm(t, form, false)
				second, publisher := server(s), server(s)
				var first atomic.Bool // it holds the lock
				second.step = func(is, _ string) {
					if first.Load() && slices.Contains(places, is) {
						t.Errorf("at %d the second is at %s", n, is)
					}
				}
				at, waits, answer := 0, make(chan struct{}), make(chan error, 1)
				came = false
				still(s).step = func(is, _ string) {
					if !slices.Contains(places, is) {
						return
					}
					first.Store(is != "mended" && is != "placed")
					if at++; at != n+1 {
						return
					}
					came = true
					if err := w.publishes(publisher); err != nil {
						t.Errorf("published at %d %s: %v", n, is, err)
					}
					own, step := second.step, sync.OnceFunc(func() { close(waits) })
					second.step = func(is, path string) {
						if own(is, path); is == "wait" {
							step()
						}
					}
					go func() {
						_, err := sent.comes(t, second)
						answer <- err
					}()
					<-waits
				}
				if _, err := sent.comes(t, s); err != nil {
					t.Errorf("the first at %d: %v", n, err)
				}
				if !came {
					break
				}
				if err := <-answer; err != nil {
					t.Errorf("the second at %d: %v", n, err)
				}
				if is := inFiles(t, w.placeIn(s)); is != whole {
					t.Errorf("at %d it is not what was sent", n)
				}
				if err := w.publishes(server(s)); err != nil {
					t.Errorf("published after %d: %v", n, err)
				}
			}
		})
	}
}

func (w waitingScope) placeIn(s *Store) string { return s.stagedObjects(testKey, w.staged.Commit) }
