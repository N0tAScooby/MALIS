// Command entrypoint replaces a shell script in the distroless backend image. If
// started as root it fixes ownership of the writable directories (bind mounts
// from older root-running images), drops privileges and execs the backend.
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

const (
	appUID  = 65532 // "nonroot" user of the distroless images
	appGID  = 65532
	backend = "/malis-backend"
)

func main() {
	if os.Getuid() == 0 {
		for _, dir := range writableDirs() {
			if err := ensureOwned(dir, appUID, appGID); err != nil {
				fatal("preparing %s: %v", dir, err)
			}
		}
		if err := dropPrivileges(appUID, appGID); err != nil {
			fatal("dropping privileges: %v", err)
		}
	}

	if err := syscall.Exec(backend, append([]string{backend}, os.Args[1:]...), os.Environ()); err != nil { // #nosec G204 G702 -- fixed binary, arguments and environment come from whoever starts the container
		fatal("exec %s: %v", backend, err)
	}
}

// writableDirs returns the directories the backend writes to: its working
// directory (Rechnungen/, Inventurausdrucke/, relative log path) and the log
// directory from SERVER_LOGPATH.
func writableDirs() []string {
	wd, err := os.Getwd()
	if err != nil {
		wd = "/app"
	}
	dirs := []string{wd}
	if lp := os.Getenv("SERVER_LOGPATH"); lp != "" {
		if !filepath.IsAbs(lp) {
			lp = filepath.Join(wd, lp)
		}
		dirs = append(dirs, filepath.Clean(lp))
	}
	for i, d := range dirs {
		dirs[i] = resolveLink(d)
	}
	return dirs
}

// resolveLink returns the target of dir if dir is a symlink (e.g. the image's
// /app/logs -> /logs), so the target gets created and chowned rather than the
// link itself. The target may not exist yet, so EvalSymlinks can't be used.
func resolveLink(dir string) string {
	fi, err := os.Lstat(dir) // #nosec G703 -- directory comes from the operator settings
	if err != nil || fi.Mode()&os.ModeSymlink == 0 {
		return dir
	}
	target, err := os.Readlink(dir)
	if err != nil {
		return dir
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(dir), target)
	}
	return filepath.Clean(target)
}

// ensureOwned creates dir if needed and chowns every entry below it (without
// following symlinks) that is not already owned by uid:gid.
func ensureOwned(dir string, uid, gid int) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok && int(st.Uid) == uid && int(st.Gid) == gid {
			return nil
		}
		return os.Lchown(path, uid, gid) // #nosec G122 -- Lchown does not follow symlinks
	})
}

func dropPrivileges(uid, gid int) error {
	if err := syscall.Setgroups([]int{}); err != nil {
		return fmt.Errorf("setgroups: %w", err)
	}
	if err := syscall.Setgid(gid); err != nil {
		return fmt.Errorf("setgid: %w", err)
	}
	if err := syscall.Setuid(uid); err != nil {
		return fmt.Errorf("setuid: %w", err)
	}
	if os.Getuid() == 0 || os.Geteuid() == 0 {
		return fmt.Errorf("still root after setuid")
	}
	return nil
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "entrypoint: "+format+"\n", args...)
	os.Exit(1)
}
