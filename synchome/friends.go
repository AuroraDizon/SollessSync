package synchome

// Friends: people with words of their own, on the same server, who let each other read some of their things.
//
// Everyone has a friend code, made from a public key, so a device can check that the key it's given really
// belongs to the code somebody told it: this server can't put its own in between. A friend request is a
// letter, locked for the one it's for. What somebody shows a friend is copied by their own device into a
// space made for that friend alone (a "share"): the friend's key opens it, but only the owner's key can
// change it, and that is checked here. The server still sees only locked boxes. It does see which spaces
// write to each other.
//
//	GET    friends               {"code","mail":[{"from","pub","box","at"}],"at":[addresses]}
//	PUT    friends/me            the public key (65 bytes); gives {"code"}
//	GET    friends/who?code=     {"pub"}
//	PUT    friends/mail?to=      a letter; one from each sender, the newest
//	DELETE friends/mail?to=      takes back one's own; ?from= throws away one that came
//	PUT    friends/share?id=     makes a share; its two keys come locked with the space's own key
//	DELETE friends/share?id=     ends it, with everything in it

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

const (
	maxLetter  = 8 << 10
	maxLetters = 200
	maxShares  = 200
)

var goodFriend = regexp.MustCompile(`^[A-Z2-7]{4}-[A-Z2-7]{4}-[A-Z2-7]{4}$`)

type letter struct {
	From string `json:"from"`
	Pub  []byte `json:"pub"`
	Box  []byte `json:"box"`
	At   int64  `json:"at"`
}

// friendly is one space's friends.json.
type friendly struct {
	Code string            `json:"code"`
	Pub  []byte            `json:"pub"`
	Mail map[string]letter `json:"mail"`
}

// FriendCode is the first 60 bits of the key's fingerprint.
func FriendCode(pub []byte) string {
	h := sha256.Sum256(append([]byte("solless friend\n"), pub...))
	c := base32.StdEncoding.EncodeToString(h[:])
	return c[:4] + "-" + c[4:8] + "-" + c[8:12]
}

func (s *Server) friendsFile(id string) string {
	return filepath.Join(s.dir, "spaces", id, "friends.json")
}

func (s *Server) readFriends(id string) (f friendly, err error) {
	b, err := os.ReadFile(s.friendsFile(id))
	if os.IsNotExist(err) {
		err = nil
	} else if err == nil {
		err = json.Unmarshal(b, &f)
	}
	if f.Mail == nil {
		f.Mail = map[string]letter{}
	}
	return
}

func (s *Server) writeFriends(id string, f friendly) error {
	b, _ := json.Marshal(f)
	return putFile(s.friendsFile(id), b)
}

// spaceOf finds the space with this friend code. Hold friendsMu.
func (s *Server) spaceOf(code string) string {
	if s.codes == nil {
		s.codes = map[string]string{}
		es, _ := os.ReadDir(filepath.Join(s.dir, "spaces"))
		for _, e := range es {
			if f, err := s.readFriends(e.Name()); err == nil && f.Code != "" && goodName.MatchString(e.Name()) {
				s.codes[f.Code] = e.Name()
			}
		}
	}
	return s.codes[code]
}

// isShare: was this folder made for a friend? It can be made again from the owner's own space, so it needs no backup.
func isShare(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "owner"))
	return err == nil
}

func (s *Server) serveFriends(w http.ResponseWriter, r *http.Request, p *Space, id string, parts []string, hash string) {
	b, err := io.ReadAll(io.LimitReader(r.Body, maxLetter+1))
	if err != nil {
		return
	}
	if len(b) > maxLetter {
		no(w, 413, "That's too big.")
		return
	}
	// the signature covers the hash, not what came with it
	if h := sha256.Sum256(b); len(b) > 0 && hex.EncodeToString(h[:]) != hash {
		no(w, 400, "It didn't arrive whole.")
		return
	}
	s.friendsMu.Lock()
	defer s.friendsMu.Unlock()
	me, err := s.readFriends(id)
	if err != nil {
		no(w, 500, err.Error())
		return
	}
	done := func(err error) {
		if err != nil {
			no(w, 500, err.Error())
			return
		}
		say(w, 200, map[string]bool{"ok": true})
	}
	q := r.URL.Query()
	what := ""
	if len(parts) == 1 {
		what = parts[0]
	} else if len(parts) > 1 {
		no(w, 404, "Nothing here.")
		return
	}
	switch r.Method + " " + what {
	case "GET ":
		mail := []letter{}
		for _, l := range me.Mail {
			mail = append(mail, l)
		}
		sort.Slice(mail, func(a, b int) bool { return mail[a].At < mail[b].At })
		say(w, 200, map[string]any{"code": me.Code, "mail": mail, "at": reachable(r)})
	case "PUT me":
		if len(b) != 65 || b[0] != 4 {
			no(w, 400, "That isn't a key.")
			return
		}
		code := FriendCode(b)
		if o := s.spaceOf(code); o != "" && o != id {
			no(w, 409, "taken")
			return
		}
		if !bytes.Equal(me.Pub, b) {
			old := me.Code
			me.Code, me.Pub = code, b
			if err := s.writeFriends(id, me); err != nil {
				no(w, 500, err.Error())
				return
			}
			delete(s.codes, old)
			s.codes[code] = id
		}
		say(w, 200, map[string]string{"code": code})
	case "GET who":
		o := s.spaceOf(q.Get("code"))
		if o == "" {
			no(w, 404, "nobody")
			return
		}
		f, err := s.readFriends(o)
		if err != nil {
			no(w, 500, err.Error())
			return
		}
		say(w, 200, map[string][]byte{"pub": f.Pub})
	case "PUT mail", "DELETE mail":
		if from := q.Get("from"); r.Method == "DELETE" && from != "" {
			delete(me.Mail, from)
			done(s.writeFriends(id, me))
			return
		}
		to := q.Get("to")
		o := ""
		if goodFriend.MatchString(to) {
			o = s.spaceOf(to)
		}
		if o == "" {
			no(w, 404, "nobody")
			return
		}
		if me.Code == "" || o == id {
			no(w, 400, "That can't be sent.")
			return
		}
		f, err := s.readFriends(o)
		if err != nil {
			no(w, 500, err.Error())
			return
		}
		if r.Method == "DELETE" {
			delete(f.Mail, me.Code)
		} else {
			if _, had := f.Mail[me.Code]; !had && len(f.Mail) >= maxLetters {
				no(w, 507, "Their mailbox is full.")
				return
			}
			f.Mail[me.Code] = letter{me.Code, me.Pub, b, time.Now().UnixMilli()}
		}
		done(s.writeFriends(o, f))
	case "PUT share":
		done2 := s.makeShare(p, id, q.Get("id"), b)
		if errors.Is(done2, errShare) {
			no(w, 403, "share")
			return
		}
		done(done2)
	case "DELETE share":
		done(s.endShare(id, q.Get("id")))
	default:
		no(w, 404, "Nothing here.")
	}
}

// reachable is where other devices can find this server, for an invitation to somebody else.
func reachable(r *http.Request) []string {
	out := []string{}
	a, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if !ok {
		return out
	}
	_, port, err := net.SplitHostPort(a.String())
	if err != nil {
		return out
	}
	for _, ip := range Addresses() {
		out = append(out, net.JoinHostPort(ip.String(), port))
	}
	return out
}

var errShare = errors.New("share")

func (s *Server) makeShare(p *Space, id, share string, box []byte) error {
	raw, _ := base64.StdEncoding.DecodeString(string(box))
	c, err := aes.NewCipher(mac(p.key, "share"))
	if err != nil {
		return err
	}
	g, _ := cipher.NewGCM(c)
	var keys []byte
	if len(raw) > 12 && goodName.MatchString(share) {
		keys, err = g.Open(nil, raw[:12], raw[12:], []byte(share))
	}
	if err != nil || len(keys) != 64 {
		return errShare
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := filepath.Join(s.dir, "spaces", share)
	if _, err := os.Stat(dir); err == nil {
		o, _ := os.ReadFile(filepath.Join(dir, "owner"))
		k, _ := os.ReadFile(filepath.Join(dir, "key"))
		k2, _ := os.ReadFile(filepath.Join(dir, "write"))
		if string(o) == id && bytes.Equal(k, keys[:32]) && bytes.Equal(k2, keys[32:]) {
			return nil // it's there already
		}
		if string(o) != id {
			return errShare
		}
		os.RemoveAll(dir) // left half made by a power cut
		delete(s.spaces, share)
	}
	n := 0
	es, _ := os.ReadDir(filepath.Join(s.dir, "spaces"))
	for _, e := range es {
		if o, err := os.ReadFile(filepath.Join(s.dir, "spaces", e.Name(), "owner")); err == nil && string(o) == id {
			n++
		}
	}
	if n >= maxShares {
		return errShare
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// the key last: a space without one doesn't exist yet
	for _, f := range []struct {
		name string
		b    []byte
	}{{"owner", []byte(id)}, {"write", keys[32:]}, {"key", keys[:32]}} {
		if err := putFile(filepath.Join(dir, f.name), f.b); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) endShare(id, share string) error {
	if !goodName.MatchString(share) {
		return errShare
	}
	dir := filepath.Join(s.dir, "spaces", share)
	o, err := os.ReadFile(filepath.Join(dir, "owner"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if string(o) != id {
		return errShare
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if p := s.spaces[share]; p != nil {
		p.mu.Lock()
		p.log.Close() // so that Windows lets go of it, and a late change fails
		p.mu.Unlock()
		delete(s.spaces, share)
	}
	// first the key, so nobody can open what may take a moment to go
	if err := os.Remove(filepath.Join(dir, "key")); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.RemoveAll(dir)
}
