// Solless Sync: a small home server that keeps Tempest and Neptune the same on every device.
// It holds only locked boxes: everything is encrypted on the devices, and the words that open it
// never reach this program. It numbers every change, so a device can ask for what's new.
package main

import (
	"crypto/rand"
	"encoding/base32"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const version = "1.0.0"

func main() {
	home, _ := os.UserHomeDir()
	def := filepath.Join(home, "solless-sync")
	if c, err := os.UserConfigDir(); err == nil && runtime.GOOS == "windows" {
		def = filepath.Join(c, "Solless Sync")
	}
	dir := flag.String("data", def, "folder to keep everything in")
	addr := flag.String("listen", ":47931", "where to listen")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Solless Sync %s\n\n  solless-sync                 run it\n  sudo ./solless-sync install  (Linux) keep it running, also after a restart\n  sudo solless-sync code       show the address and the server code again\n  sudo solless-sync remove     stop it and take it off; what it keeps stays\n\nOptions:\n", version)
		flag.PrintDefaults()
	}
	flag.Parse()
	switch flag.Arg(0) {
	case "":
	case "install":
		install()
		return
	case "remove":
		remove()
		return
	case "code":
		if _, err := os.Stat(service); err == nil && !isSet("data") {
			*dir = serviceData
		}
		s, err := openServer(*dir)
		if err != nil {
			stop(err)
		}
		hello(s.code, *addr)
		return
	default:
		flag.Usage()
		os.Exit(2)
	}
	s, err := openServer(*dir)
	if err != nil {
		stop(err)
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		stop(fmt.Errorf("it couldn't start, maybe because it's already running: %w", err))
	}
	hello(s.code, *addr)
	fmt.Println("Keep this window open while you want your devices to sync.")
	srv := &http.Server{Handler: s, ReadHeaderTimeout: 15 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 64 << 10}
	stop(srv.Serve(ln))
}

func isSet(name string) (ok bool) {
	flag.Visit(func(f *flag.Flag) { ok = ok || f.Name == name })
	return
}

func stop(err error) {
	fmt.Fprintln(os.Stderr, "Solless Sync stopped:", err)
	if runtime.GOOS == "windows" {
		fmt.Fprintln(os.Stderr, "Press Enter to close.")
		fmt.Scanln()
	}
	os.Exit(1)
}

func hello(code, addr string) {
	_, port, _ := net.SplitHostPort(addr)
	fmt.Printf("\nSolless Sync %s\n\nIn Tempest or Neptune, choose Sync and type:\n\n", version)
	for _, ip := range addresses() {
		note := ""
		if tailscale(ip) {
			note = "   (Tailscale: works away from home too)"
		}
		fmt.Printf("  Address      %s:%s%s\n", ip, port, note)
	}
	fmt.Printf("  Server code  %s   (only for your first device)\n\n", code)
}

func tailscale(ip net.IP) bool { return ip[0] == 100 && ip[1]&0xc0 == 64 }

func addresses() (out []net.IP) {
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || strings.HasPrefix(i.Name, "docker") || strings.HasPrefix(i.Name, "br-") || strings.HasPrefix(i.Name, "veth") || strings.HasPrefix(i.Name, "virbr") {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			if n, ok := a.(*net.IPNet); ok {
				if ip := n.IP.To4(); ip != nil && !ip.IsLinkLocalUnicast() {
					out = append(out, ip)
				}
			}
		}
	}
	return
}

// newCode is 80 bits, so it can't be guessed; without 0, 1, 8 and 9, which look like letters
func newCode() string {
	b := make([]byte, 10)
	rand.Read(b)
	s := base32.StdEncoding.EncodeToString(b)
	return s[:4] + "-" + s[4:8] + "-" + s[8:12] + "-" + s[12:]
}
