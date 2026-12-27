package main

// The commands for the library and the backups.

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"sollesssync/synchome"
)

const (
	account = "solless-sync" // systemd uses this account for the service once it exists, so it can own a folder elsewhere
	dropIns = service + ".d"
)

// dataDir is where the running server keeps everything.
func dataDir(dir string) string {
	if _, err := os.Stat(service); err == nil && !isSet("data") {
		return serviceData
	}
	return dir
}

// give gives the service a folder: for the library, to read only; for backups, to write in.
func give(kind, dir string) {
	needRoot()
	if _, err := os.Stat(service); err != nil {
		stop(fmt.Errorf("first run: sudo ./solless-sync install"))
	}
	conf := filepath.Join(dropIns, kind+".conf")
	if dir == "off" {
		if err := os.Remove(conf); err != nil && !os.IsNotExist(err) {
			stop(err)
		}
		run("systemctl", "daemon-reload")
		run("systemctl", "restart", "solless-sync")
		fmt.Println("Turned off. The folder and what's in it stay as they are.")
		return
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		stop(err)
	}
	if strings.ContainsAny(dir, "\"\\\n\r") {
		stop(fmt.Errorf("that folder's name has a character that can't be used here"))
	}
	if dir == "/home" || dir == "/root" || strings.HasPrefix(dir, "/home/") || strings.HasPrefix(dir, "/root/") {
		stop(fmt.Errorf("the service is kept out of /home and /root on purpose; choose a folder elsewhere, such as under /mnt or /srv"))
	}
	if kind == "backup" {
		if _, err := os.Stat(filepath.Dir(dir)); err != nil {
			stop(err) // a disk that isn't there, or a typing mistake
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			stop(err)
		}
	}
	i, err := os.Stat(dir)
	if err != nil {
		stop(err)
	}
	if !i.IsDir() {
		stop(fmt.Errorf("%s isn't a folder", dir))
	}
	if _, err := user.Lookup(account); err != nil {
		run("useradd", "--system", "--no-create-home", "--shell", "/usr/sbin/nologin", account)
	}
	line := strings.ReplaceAll(dir, "%", "%%")
	text := fmt.Sprintf("[Service]\nEnvironment=\"SOLLESS_%s=%s\"\n", strings.ToUpper(kind), line)
	if kind == "backup" {
		if es, err := os.ReadDir(dir); err != nil {
			stop(err)
		} else if _, e := os.Stat(filepath.Join(dir, "server-code.txt")); e != nil && len(es) > 0 {
			stop(fmt.Errorf("%s already has other things in it; choose a new, empty folder", dir))
		}
		run("chown", "-R", account+":", dir)
		// the - lets syncing start when that disk is away; the backup then says so by itself
		text += fmt.Sprintf("ReadWritePaths=\"-%s\"\n", line)
	} else {
		if g := groupOf(dir); g != "" && g != "0" {
			text += "SupplementaryGroups=" + g + "\n"
		}
		// new files from a tablet go into one folder. The service may write there and nowhere else in the library
		added := filepath.Join(dir, synchome.Added)
		if err := os.MkdirAll(added, 0o2775); err != nil {
			stop(err)
		}
		group := groupOf(dir)
		if group == "0" {
			group = ""
		}
		run("chown", account+":"+group, added)
		if err := os.Chmod(added, 0o775|os.ModeSetgid); err != nil {
			fmt.Println("Adding files from a tablet may not work:", err)
		}
		text += fmt.Sprintf("UMask=0002\nReadWritePaths=\"-%s\"\n", strings.ReplaceAll(added, "%", "%%"))
		if err := synchome.FreeLibrary(serviceData); err != nil {
			stop(err)
		}
	}
	if err := os.MkdirAll(dropIns, 0o755); err != nil {
		stop(err)
	}
	if err := os.WriteFile(conf, []byte(text), 0o644); err != nil {
		stop(err)
	}
	began := time.Now()
	run("systemctl", "daemon-reload")
	run("systemctl", "restart", "solless-sync")
	run("sleep", "2")
	run("systemctl", "is-active", "--quiet", "solless-sync")
	if kind == "library" {
		fmt.Println("The library is", dir)
		out, err := exec.Command("runuser", "-u", account, "-G", groupName(dir), "--", "find", dir, "!", "-readable").CombinedOutput()
		if err != nil || len(out) > 0 {
			fmt.Printf("\nSome of it can't be read by Solless Sync. To let it read (and never change) everything there:\n\n  sudo setfacl -R -m u:%s:rX -m d:u:%s:rX \"%s\"\n", account, account, dir)
		}
		return
	}
	for time.Since(began) < 10*time.Minute {
		if s, err := synchome.ReadState(serviceData); err == nil && s.Backups == dir {
			if s.BackupError != "" {
				stop(fmt.Errorf("the backup didn't work: %s", s.BackupError))
			}
			if !s.BackupAt.IsZero() {
				fmt.Println("The first backup is made, in", dir)
				return
			}
		}
		time.Sleep(time.Second)
	}
	fmt.Println("The first backup is still being made. To look later: sudo solless-sync status")
}

func groupName(dir string) string {
	if g, err := user.LookupGroupId(groupOf(dir)); err == nil {
		return g.Name
	}
	return account
}

func status(dir string) {
	s, err := synchome.ReadState(dataDir(dir))
	if err != nil {
		stop(err)
	}
	when := "none yet"
	if !s.BackupAt.IsZero() {
		when = s.BackupAt.Local().Format("Monday, January 2 2006, 15:04")
	}
	fmt.Printf("Backups      %s\nLast one     %s\n", s.Backups, when)
	if s.BackupError != "" {
		fmt.Println("Problem     ", s.BackupError)
	}
	if s.Restored != "" {
		fmt.Println("Went back   ", s.Restored)
	}
	if s.Library != "" {
		fmt.Printf("Library      %s\nFiles        %d\n", s.Library, s.Files)
		if s.Unreadable > 0 {
			fmt.Println("Not readable", s.Unreadable, "folders or files")
		}
		if s.LibError != "" {
			fmt.Println("Problem     ", s.LibError)
		}
	}
}

func restore(dir, stamp string) {
	dir = dataDir(dir)
	s, err := synchome.ReadState(dir)
	if err != nil {
		stop(err)
	}
	all := synchome.Moments(s.Backups)
	if stamp == "" {
		fmt.Println("You can go back to:")
		for _, m := range all {
			t, _ := time.Parse("20060102-150405", m)
			fmt.Printf("  %s   %s\n", m, t.Local().Format("Monday, January 2 2006, 15:04"))
		}
		fmt.Print("\nThis brings back every novel and notebook on every device. What was made since stays,\nand things as they are now are backed up first. To do it: solless-sync restore and the number.\n")
		return
	}
	for _, m := range all {
		if m == stamp {
			if err := synchome.AskBack(dir, stamp); err != nil {
				stop(err)
			}
			for i := 0; i < 600; i++ {
				time.Sleep(time.Second)
				if n, err := synchome.ReadState(dir); err == nil && n.Restored != s.Restored {
					fmt.Println(n.Restored)
					return
				}
			}
			fmt.Println("The server hasn't done it yet. It will when it runs.")
			return
		}
	}
	stop(fmt.Errorf("there's no backup called %s; run solless-sync restore to see them", stamp))
}
