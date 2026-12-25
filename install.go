package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"runtime"

	"sollesssync/synchome"
)

const (
	service     = "/etc/systemd/system/solless-sync.service"
	program     = "/usr/local/bin/solless-sync"
	serviceData = "/var/lib/solless-sync"
)

const unit = `[Unit]
Description=Solless Sync, keeps Tempest and Neptune the same on every device
After=network.target

[Service]
ExecStart=/usr/local/bin/solless-sync -data /var/lib/solless-sync
DynamicUser=yes
StateDirectory=solless-sync
StateDirectoryMode=0700
Restart=always
RestartSec=3
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
PrivateDevices=yes
ProtectKernelTunables=yes
ProtectControlGroups=yes
RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX

[Install]
WantedBy=multi-user.target
`

func needRoot() {
	if runtime.GOOS != "linux" {
		stop(fmt.Errorf("this only works on Linux; on Windows, just open the program"))
	}
	if u, err := user.Current(); err != nil || u.Uid != "0" {
		stop(fmt.Errorf("put sudo in front of it"))
	}
	if _, err := exec.LookPath("systemctl"); err != nil {
		stop(fmt.Errorf("this Linux has no systemd; run solless-sync yourself instead"))
	}
}

func run(args ...string) {
	c := exec.Command(args[0], args[1:]...)
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		stop(fmt.Errorf("%v: %w", args, err))
	}
}

func install() {
	needRoot()
	me, err := os.Executable()
	if err != nil {
		stop(err)
	}
	if me != program {
		in, err := os.Open(me)
		if err != nil {
			stop(err)
		}
		defer in.Close()
		out, err := os.OpenFile(program+".new", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
		if err != nil {
			stop(err)
		}
		if _, err = io.Copy(out, in); err == nil {
			err = out.Close()
		}
		if err == nil {
			err = os.Rename(program+".new", program)
		}
		if err != nil {
			stop(err)
		}
	}
	if err := os.WriteFile(service, []byte(unit), 0o644); err != nil {
		stop(err)
	}
	run("systemctl", "daemon-reload")
	run("systemctl", "enable", "solless-sync")
	run("systemctl", "restart", "solless-sync")
	run("sleep", "1")
	run("systemctl", "is-active", "--quiet", "solless-sync")
	s, err := synchome.Open(serviceData)
	if err != nil {
		stop(err)
	}
	fmt.Println("It's running, and starts by itself after a restart.")
	hello(s.Code, ":47931")
}

func remove() {
	needRoot()
	run("systemctl", "disable", "--now", "solless-sync")
	os.Remove(service)
	os.Remove(program)
	run("systemctl", "daemon-reload")
	fmt.Println("Solless Sync is off this computer. What it kept is still in", serviceData)
}
