// publish signs a new Tempest or Neptune and puts it on a home server, where every device finds it.
//
//	go run ./tools/publish -newkey update.key                    (once: makes a key, prints its public half)
//	go run ./tools/publish -key update.key -app tempest -version 1.7.0 -to 192.168.1.20 -exe Tempest.exe -apk Tempest.apk
//
// With -out DIR it also writes update.json, which goes with Tempest.exe and Tempest-1.7.0.apk into the release on GitHub.
//
// The public half belongs in synchome/apps.go. Keep the key private and out of git: whoever has it can sign updates.
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"sollesssync/synchome"
)

func main() {
	newKey := flag.String("newkey", "", "make a new key in this file")
	key := flag.String("key", "update.key", "the private key file")
	app := flag.String("app", "", "tempest, neptune or plutonia")
	version := flag.String("version", "", "like 1.7.0")
	to := flag.String("to", "", "the home server's address")
	exe := flag.String("exe", "", "the Windows program")
	out := flag.String("out", "", "write update.json here, for a release on GitHub")
	apk := flag.String("apk", "", "the Android app")
	flag.Parse()
	if *newKey != "" {
		if _, err := os.Stat(*newKey); err == nil {
			stop("%s already exists; not replacing it", *newKey)
		}
		pub, priv, _ := ed25519.GenerateKey(rand.Reader)
		if err := os.WriteFile(*newKey, []byte(base64.StdEncoding.EncodeToString(priv.Seed())+"\n"), 0o600); err != nil {
			stop("%v", err)
		}
		fmt.Println(base64.StdEncoding.EncodeToString(pub))
		return
	}
	raw, err := os.ReadFile(*key)
	if err != nil {
		stop("%v", err)
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(seed) != ed25519.SeedSize {
		stop("%s isn't an update key", *key)
	}
	priv := ed25519.NewKeyFromSeed(seed)
	if base64.StdEncoding.EncodeToString(priv.Public().(ed25519.PublicKey)) != synchome.UpdateKey {
		stop("this isn't the key the apps know")
	}
	files, sums := map[string][]byte{}, map[string]string{}
	for n, p := range map[string]string{"windows.exe": *exe, "android.apk": *apk} {
		if p == "" {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			stop("%v", err)
		}
		h := sha256.Sum256(b)
		files[n], sums[n] = b, hex.EncodeToString(h[:])
	}
	if *app == "" || *version == "" || *to == "" && *out == "" || len(files) == 0 {
		stop("give -app, -version, -to or -out, and -exe or -apk")
	}
	list, _ := json.Marshal(synchome.List{App: *app, Version: *version, Files: sums})
	lb, sb := base64.StdEncoding.EncodeToString(list), base64.StdEncoding.EncodeToString(ed25519.Sign(priv, list))
	if *out != "" {
		b, _ := json.Marshal(map[string]string{"list": lb, "sig": sb})
		if err := os.WriteFile(filepath.Join(*out, "update.json"), b, 0o644); err != nil {
			stop("%v", err)
		}
		fmt.Println("update.json is made")
	}
	if *to == "" {
		return
	}
	at := strings.TrimRight(*to, "/")
	if !strings.Contains(at, "://") {
		if !strings.Contains(at, ":") {
			at += ":47931"
		}
		at = "http://" + at
	}
	for n, b := range files {
		q, err := http.NewRequest("PUT", at+"/v1/apps/"+*app+"/"+n, bytes.NewReader(b))
		if err != nil {
			stop("%v", err)
		}
		q.Header.Set("X-List", lb)
		q.Header.Set("X-Sig", sb)
		r, err := (&http.Client{Timeout: 10 * time.Minute}).Do(q)
		if err != nil {
			stop("%v", err)
		}
		m, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
		r.Body.Close()
		if r.StatusCode != 200 {
			stop("%s: the server answered %d %s", n, r.StatusCode, bytes.TrimSpace(m))
		}
		fmt.Println(n, "is there")
	}
	fmt.Println(*app, *version, "is on the home server.")
}

func stop(f string, a ...any) { fmt.Fprintf(os.Stderr, "publish: "+f+"\n", a...); os.Exit(1) }
