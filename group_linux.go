package main

import (
	"os"
	"strconv"
	"syscall"
)

// groupOf: the number of the group a folder belongs to.
func groupOf(dir string) string {
	if i, err := os.Stat(dir); err == nil {
		if s, ok := i.Sys().(*syscall.Stat_t); ok {
			return strconv.Itoa(int(s.Gid))
		}
	}
	return ""
}
