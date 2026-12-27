package synchome

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

const sp = "00000000000000000000000000000001"

func name(c byte) string { return "0000000000000000000000000000000" + string(c) }

func setup(t *testing.T, dir string) (*Server, *Space) {
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	d := filepath.Join(dir, "spaces", sp)
	os.MkdirAll(d, 0o700)
	os.WriteFile(filepath.Join(d, "key"), make([]byte, 32), 0o600)
	p, err := s.space(sp)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.log.Close() })
	return s, p
}

func put(t *testing.T, p *Space, n, text string) {
	tmp := filepath.Join(p.dir, "items", "new-x")
	os.WriteFile(tmp, []byte(text), 0o600)
	old := p.items[n]
	base := old.Rev
	if old.Gone {
		base = 0
	}
	if _, err := p.set(Item{Name: n, Size: int64(len(text))}, base, tmp); err != nil {
		t.Fatal(err)
	}
}

func text(p *Space, n string) string {
	i, ok := p.items[n]
	if !ok || i.Gone {
		return "-"
	}
	b, err := os.ReadFile(p.file(i))
	if err != nil {
		return err.Error()
	}
	return string(b)
}

func TestGoBack(t *testing.T) {
	for _, apart := range []bool{false, true} {
		s, p := setup(t, t.TempDir())
		if apart {
			s.Backup = t.TempDir()
		}
		now := time.Now().Add(-3 * time.Hour)
		put(t, p, name('a'), "one")
		put(t, p, name('b'), "two")
		if err := s.keepAll(now); err != nil {
			t.Fatal(err)
		}
		if s.keepAll(now.Add(time.Hour)); len(Moments(s.backups())) != 1 {
			t.Fatal("a backup without a change")
		}
		put(t, p, name('a'), "ruined")
		if _, err := p.set(Item{Name: name('b'), Gone: true}, p.items[name('b')].Rev, ""); err != nil {
			t.Fatal(err)
		}
		put(t, p, name('c'), "later")
		at, seq := Moments(s.backups())[0], p.seq
		n, err := s.goBack(at)
		if err != nil || n != 2 {
			t.Fatal(n, err)
		}
		if a, b, c := text(p, name('a')), text(p, name('b')), text(p, name('c')); a != "one" || b != "two" || c != "later" {
			t.Fatal(a, b, c)
		}
		if p.items[name('a')].Rev <= seq {
			t.Fatal("devices wouldn't hear of it")
		}
		m := Moments(s.backups())
		if len(m) != 2 {
			t.Fatal("nothing kept before going back", m)
		}
		if n, err := s.goBack(m[1]); err != nil || n != 1 || text(p, name('a')) != "ruined" {
			t.Fatal("going back can't be undone", n, err, text(p, name('a')))
		}
	}
}

// The server's disk is lost; a new one gets the backups folder.
func TestNewServer(t *testing.T) {
	keep := t.TempDir()
	s, p := setup(t, t.TempDir())
	s.Backup = keep
	put(t, p, name('a'), "one")
	put(t, p, name('a'), "two")
	if err := s.keepAll(time.Now()); err != nil {
		t.Fatal(err)
	}
	was := p.seq
	n, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	n.Backup = keep
	if k, err := n.goBack(Moments(keep)[0]); err != nil || k != 1 {
		t.Fatal(k, err)
	}
	q, err := n.space(sp)
	if err != nil {
		t.Fatal(err)
	}
	defer q.log.Close()
	if text(q, name('a')) != "two" || q.seq <= was {
		t.Fatal(text(q, name('a')), q.seq)
	}
	// the same numbers with other things in them don't get mixed up
	r, p2 := setup(t, t.TempDir())
	r.Backup = keep
	put(t, p2, name('a'), "xxx")
	put(t, p2, name('a'), "yyy")
	if err := r.keepAll(time.Now()); err != nil {
		t.Fatal(err)
	}
	m := Moments(keep)
	put(t, p2, name('a'), "zzz")
	if _, err := r.goBack(m[len(m)-1]); err != nil || text(p2, name('a')) != "yyy" {
		t.Fatal(err, text(p2, name('a')))
	}
}

func TestThin(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	all := []string{}
	for h := 24 * 100; h >= 0; h-- {
		all = append(all, now.Add(-time.Duration(h)*time.Hour).Format(stampForm))
	}
	left := len(all) - len(spare(all, now))
	if left < 24+30+2 || left > 24+32+5 {
		t.Fatal(left)
	}
	s, p := setup(t, t.TempDir())
	for d := 60; d >= 40; d-- { // three weeks of daily changes, long ago
		put(t, p, name('a'), time.Duration(d).String())
		if err := p.keep(filepath.Join(s.backups(), sp), now.AddDate(0, 0, -d)); err != nil {
			t.Fatal(err)
		}
	}
	d := filepath.Join(s.backups(), sp)
	if err := thin(d, now); err != nil {
		t.Fatal(err)
	}
	es, _ := os.ReadDir(filepath.Join(d, "boxes"))
	if len(es) != len(stamps(d)) || len(es) > 2 {
		t.Fatal(len(es), stamps(d))
	}
	if text(p, name('a')) != time.Duration(40).String() {
		t.Fatal("thinning took a live box")
	}
}

func TestMissingDisk(t *testing.T) {
	s, _ := setup(t, t.TempDir())
	s.Backup = filepath.Join(t.TempDir(), "not mounted")
	if s.keepAll(time.Now()) == nil {
		t.Fatal("filled the place of a missing disk")
	}
}
