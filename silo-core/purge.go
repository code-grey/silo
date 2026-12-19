package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
)

// PurgeFlags configures which storage categories to clean
type PurgeFlags struct {
	All       bool
	Images    bool
	Instances bool
	Crashes   bool
	Force     bool
}

// removeAllSafe robustly deletes a directory tree, ensuring write permissions on read-only
// non-symlink files/directories first while never following symlinks onto host targets.
func removeAllSafe(path string) error {
	_ = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			_ = os.Chmod(p, 0700)
		} else {
			_ = os.Chmod(p, 0600)
		}
		return nil
	})
	return os.RemoveAll(path)
}

// fixSudoOwnership ensures that if Silo was executed under sudo, any created path inside
// the user's home directory is owned by the real invoking user (SUDO_USER) rather than root.
func fixSudoOwnership(path string) {
	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" && os.Geteuid() == 0 {
		if u, err := user.Lookup(sudoUser); err == nil {
			uid, _ := strconv.Atoi(u.Uid)
			gid, _ := strconv.Atoi(u.Gid)
			_ = os.Lchown(path, uid, gid)
			if parent := filepath.Dir(path); parent != "" && parent != "/" {
				_ = os.Lchown(parent, uid, gid)
			}
		}
	}
}

// formatBytes returns human-readable formatted file size strings
func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

// getDirSize recursively calculates the total disk usage of a directory in bytes
func getDirSize(path string) (int64, error) {
	var size int64
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size, err
}

// listImages scans and displays all cached container rootfs environments
func listImages() {
	imagesDir := GetImagesDir()
	entries, err := os.ReadDir(imagesDir)
	if err != nil || len(entries) == 0 {
		fmt.Printf("No cached container images found in %s\n", imagesDir)
		return
	}

	fmt.Printf("%-12s %-12s %-14s %-10s %s\n", "IMAGE", "STATUS", "TYPE", "SIZE", "PATH")
	fmt.Println(strings.Repeat("-", 75))

	var totalSize int64
	count := 0

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		imgPath := filepath.Join(imagesDir, name)
		rootfsPath := filepath.Join(imgPath, "rootfs")
		sizePath := rootfsPath
		if _, err := os.Stat(rootfsPath); err != nil {
			sizePath = imgPath
		}
		size, _ := getDirSize(sizePath)
		totalSize += size

		hasStagingLeftover := false
		if subEntries, err := os.ReadDir(imgPath); err == nil {
			for _, se := range subEntries {
				if strings.HasPrefix(se.Name(), "rootfs.tmp-") || strings.HasPrefix(se.Name(), "rootfs.old-") {
					hasStagingLeftover = true
					break
				}
			}
		}

		imgType := "Custom"
		if spec, ok := ImageCatalog[name]; ok {
			if spec.ApkPackage != "" {
				imgType = "Synthesized"
			} else {
				imgType = "Official"
			}
		}

		status := "Valid"
		if !isRootfsValid(rootfsPath) {
			status = "Incomplete"
		}
		if hasStagingLeftover {
			status += " (+tmp)"
		}

		fmt.Printf("%-12s %-12s %-14s %-10s %s\n", name, status, imgType, formatBytes(size), imgPath)
		count++
	}

	fmt.Println(strings.Repeat("-", 75))
	fmt.Printf("Total cached images: %d (%s)\n", count, formatBytes(totalSize))
}

// purgeInactiveDirEntries removes all child entries in dir except those in skipPaths, returning total bytes reclaimed.
func purgeInactiveDirEntries(dir string, skipPaths map[string]bool) (int64, int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, 0, nil
		}
		return 0, 0, err
	}
	var reclaimed int64
	var skipped int
	var firstErr error
	for _, entry := range entries {
		fullPath := filepath.Clean(filepath.Join(dir, entry.Name()))
		if skipPaths[fullPath] {
			skipped++
			continue
		}
		sz, _ := getDirSize(fullPath)
		if err := removeAllSafe(fullPath); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		reclaimed += sz
	}
	return reclaimed, skipped, firstErr
}

// purge cleans cached images, ephemeral instance layers, and crash dumps
func purge(flags PurgeFlags) int {
	fmt.Println("[silo:purge] 🧹 Reclaiming storage and cleaning artifacts...")
	var totalReclaimed int64
	exitCode := 0

	// 1. Purge Images if requested (per-image locked so concurrent pulls/synthesis cannot race)
	if flags.All || flags.Images {
		imagesDir := GetImagesDir()
		entries, readErr := os.ReadDir(imagesDir)
		if readErr != nil || len(entries) == 0 {
			fixSudoOwnership(imagesDir)
			fmt.Println("• No image caches to purge.")
		} else {
			var imgReclaimed int64
			for _, entry := range entries {
				name := entry.Name()
				if !entry.IsDir() || strings.HasPrefix(name, ".") {
					continue
				}
				imgPath := filepath.Join(imagesDir, name)
				sz, _ := getDirSize(imgPath)
				err := withImageLock(imagesDir, name, func() error {
					return removeAllSafe(imgPath)
				})
				if err != nil {
					fmt.Printf("⚠️ Failed to purge image '%s': %v\n", name, err)
					exitCode = 1
					continue
				}
				imgReclaimed += sz
			}
			fixSudoOwnership(imagesDir)
			if imgReclaimed > 0 {
				fmt.Printf("✓ Purged image cache (%s) [%s]\n", imagesDir, formatBytes(imgReclaimed))
				totalReclaimed += imgReclaimed
			} else if exitCode == 0 {
				fmt.Println("• No image caches to purge.")
			}
		}
	}

	// 2. Purge Abandoned Instances, State & Logs (skipping live containers unless --force)
	if flags.All || flags.Instances {
		activeInstances := make(map[string]bool)
		activeLogs := make(map[string]bool)
		activeStates := make(map[string]bool)
		if !flags.Force {
			for _, snap := range collectLiveContainers() {
				if snap.State.InstanceDir != "" {
					activeInstances[filepath.Clean(snap.State.InstanceDir)] = true
				}
				if snap.State.LogPath != "" {
					activeLogs[filepath.Clean(snap.State.LogPath)] = true
				}
				activeStates[filepath.Clean(filepath.Join(GetStateDir(), fmt.Sprintf("state-%d.json", snap.State.PID)))] = true
			}
		}

		instancesDir := filepath.Join(GetRuntimeDir(), "instances")
		reclaimedInst, skippedInst, err := purgeInactiveDirEntries(instancesDir, activeInstances)
		if err != nil {
			fmt.Printf("⚠️ Failed to purge instances: %v\n", err)
			exitCode = 1
		} else if reclaimedInst > 0 {
			fmt.Printf("✓ Purged ephemeral instance layers [%s]\n", formatBytes(reclaimedInst))
			totalReclaimed += reclaimedInst
		} else if skippedInst == 0 {
			fmt.Println("• No abandoned instance layers found.")
		}
		if skippedInst > 0 {
			fmt.Printf("• Skipped %d active container instance(s) (pass --force to override).\n", skippedInst)
		}

		if _, _, err := purgeInactiveDirEntries(GetStateDir(), activeStates); err != nil {
			fmt.Printf("⚠️ Failed to purge state manifests: %v\n", err)
			exitCode = 1
		}

		reclaimedLogs, skippedLogs, err := purgeInactiveDirEntries(GetLogsDir(), activeLogs)
		if err != nil {
			fmt.Printf("⚠️ Failed to purge container logs: %v\n", err)
			exitCode = 1
		} else if reclaimedLogs > 0 {
			fmt.Printf("✓ Purged captured container logs [%s]\n", formatBytes(reclaimedLogs))
			totalReclaimed += reclaimedLogs
		}
		if skippedLogs > 0 {
			fmt.Printf("• Skipped %d active container log file(s).\n", skippedLogs)
		}

		// Clean legacy test rootfs only during full or instance cleanup
		legacy := "/tmp/silo-container"
		if size, err := getDirSize(legacy); err == nil && size > 0 {
			if err := removeAllSafe(legacy); err == nil {
				fmt.Printf("✓ Cleaned legacy test rootfs [%s]\n", formatBytes(size))
				totalReclaimed += size
			} else {
				fmt.Printf("⚠️ Failed to clean legacy test rootfs: %v\n", err)
				exitCode = 1
			}
		}
	}

	// 3. Purge Historical Crash Dumps
	if flags.All || flags.Crashes {
		crashesDir := filepath.Join(GetRuntimeDir(), "crashes")
		if size, err := getDirSize(crashesDir); err == nil && size > 0 {
			if err := removeAllSafe(crashesDir); err == nil {
				_ = os.MkdirAll(crashesDir, 0755)
				fixSudoOwnership(crashesDir)
				fmt.Printf("✓ Purged historical crash reports [%s]\n", formatBytes(size))
				totalReclaimed += size
			} else {
				fmt.Printf("⚠️ Failed to purge crashes: %v\n", err)
				exitCode = 1
			}
		} else {
			fmt.Println("• No crash reports found.")
		}

		// Also clear exit event markers tied to historical runs.
		eventsDir := exitEventsDir()
		if size, err := getDirSize(eventsDir); err == nil && size > 0 {
			if err := removeAllSafe(eventsDir); err == nil {
				_ = os.MkdirAll(eventsDir, 0700)
				fixSudoOwnership(eventsDir)
				totalReclaimed += size
			} else {
				fmt.Printf("⚠️ Failed to purge exit events: %v\n", err)
				exitCode = 1
			}
		}
	}

	fmt.Printf("\nTotal disk space reclaimed: %s\n", formatBytes(totalReclaimed))
	return exitCode
}
