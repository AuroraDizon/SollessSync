// Solless Sync: a small home server that keeps Tempest and Neptune the same on every device.
// It holds only locked boxes: everything is encrypted on the devices, and the words that open it
// never reach this program. It numbers every change, so a device can ask for what's new.
package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"

	"sollesssync/synchome"
)

func main() {
	home, _ := os.UserHomeDir()
	def := filepath.Join(home, "solless-sync")
	if c, err := os.UserConfigDir(); err == nil && runtime.GOOS == "windows" {
		def = filepath.Join(c, "Solless Sync")
	}
	dir := flag.String("data", def, "folder to keep everything in")
	addr := flag.String("listen", ":47931", "where to listen")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Solless Sync %s\n\n  solless-sync                 run it\n  sudo ./solless-sync install  (Linux) keep it running, also after a restart\n  sudo solless-sync code       show the address and the server code again\n  sudo solless-sync remove     stop it and take it off; what it keeps stays\n\nOptions:\n", synchome.Version)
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
		s, err := synchome.Open(*dir)
		if err != nil {
			stop(err)
		}
		hello(s.Code, *addr)
		return
	default:
		flag.Usage()
		os.Exit(2)
	}
	s, err := synchome.Open(*dir)
	if err != nil {
		stop(err)
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		stop(fmt.Errorf("it couldn't start, maybe because it's already running: %w", err))
	}
	hello(s.Code, *addr)
	fmt.Println("Keep this window open while you want your devices to sync.")
	stop(s.Serve(ln))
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
	fmt.Printf("\nSolless Sync %s\n\nIn Tempest or Neptune, choose Sync and type:\n\n", synchome.Version)
	for _, ip := range synchome.Addresses() {
		note := ""
		if synchome.Tailscale(ip) {
			note = "   (Tailscale: works away from home too)"
		}
		fmt.Printf("  Address      %s:%s%s\n", ip, port, note)
	}
	fmt.Printf("  Server code  %s   (only for your first device)\n\n", code)
}
