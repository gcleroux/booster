package main

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

const (
	volatileNo = iota
	volatileOverlay
	volatileState
)

var boosterVolatile = volatileNo

func mountRootPlain(dev, fstype string, flags uintptr, options string) error {
	info("mounting %s->%s, fs=%s, flags=0x%x, options=%s", dev, newRoot, fstype, flags, options)
	if err := mount(dev, newRoot, fstype, flags, options); err != nil {
		return err
	}
	return nil
}

func mountRootOverlay(dev, fstype string, flags uintptr, options string) error {
	info("mounting %s->%s, fs=%s, flags=0x%x, options=%s", dev, lowerRoot, fstype, flags, options)
	if err := mount(dev, lowerRoot, fstype, flags, options); err != nil {
		return err
	}

	loadModules("overlay").Wait()

	// Upper/work on tmpfs under /run
	if err := os.MkdirAll("/run/booster-upper", 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll("/run/booster-work", 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(newRoot, 0o755); err != nil {
		return err
	}

	opts := "lowerdir=" + lowerRoot + ",upperdir=/run/booster-upper,workdir=/run/booster-work,redirect_dir=on,index=off"
	info("mounting overlay -> %s (opts=%s)", newRoot, opts)
	if err := mount("overlay", newRoot, "overlay", 0, opts); err != nil {
		return fmt.Errorf("overlay: mount merged root: %w", err)
	}
	return nil
}

func mountVarVolatile(root string) error {
	varPath := filepath.Join(root, "var")
	if err := os.MkdirAll(varPath, 0o755); err != nil {
		return err
	}
	if err := mount("tmpfs", varPath, "tmpfs", unix.MS_NOSUID|unix.MS_NODEV, "mode=755"); err != nil {
		return fmt.Errorf("volatile state: mount /var tmpfs: %w", err)
	}
	return nil
}
