package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// ImageSpec defines the metadata and provisioner for a container image
type ImageSpec struct {
	Name        string
	Description string
	URLTemplate string // For standalone rootfs tarballs (like Alpine or Ubuntu/Debian base)
	Version     string
	ApkPackage  string            // For language runtimes synthesized on top of Alpine
	SHA256      map[string]string // Expected SHA256 hex digest keyed by runtime.GOARCH
}

// ImageCatalog defines the curated list of supported official runtime environments
var ImageCatalog = map[string]ImageSpec{
	"alpine": {
		Name:        "alpine",
		Description: "Ultra-compact Alpine Linux minirootfs (musl libc, ~3.6MB)",
		URLTemplate: "https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/%s/alpine-minirootfs-3.21.3-%s.tar.gz",
		Version:     "3.21.3",
		SHA256: map[string]string{
			"amd64": "1a694899e406ce55d32334c47ac0b2efb6c06d7e878102d1840892ad44cd5239",
			"arm64": "ead8a4b37867bd19e7417dd078748e2312c0aea364403d96758d63ea8ff261ea",
		},
	},
	"debian": {
		Name:        "debian",
		Description: "Official minimal glibc Linux rootfs (Ubuntu/Debian base ~28MB)",
		URLTemplate: "https://cdimage.ubuntu.com/ubuntu-base/releases/22.04/release/ubuntu-base-22.04.4-base-%s.tar.gz",
		Version:     "22.04",
		SHA256: map[string]string{
			"amd64": "997399beda0c27d3cc2a94b3fafbce03dee5fef2550e09fb1c66805a0aa432a2",
			"arm64": "e48adafaa53f19f648da1894afe02b8347b4f8d821747ae3eae5181be96476c9",
		},
	},
	"ubuntu": {
		Name:        "ubuntu",
		Description: "Official Ubuntu 22.04 LTS minimal rootfs (glibc)",
		URLTemplate: "https://cdimage.ubuntu.com/ubuntu-base/releases/22.04/release/ubuntu-base-22.04.4-base-%s.tar.gz",
		Version:     "22.04",
		SHA256: map[string]string{
			"amd64": "997399beda0c27d3cc2a94b3fafbce03dee5fef2550e09fb1c66805a0aa432a2",
			"arm64": "e48adafaa53f19f648da1894afe02b8347b4f8d821747ae3eae5181be96476c9",
		},
	},
	"python": {
		Name:        "python",
		Description: "Alpine Linux with Python 3 runtime pre-installed",
		ApkPackage:  "python3",
	},
	"node": {
		Name:        "node",
		Description: "Alpine Linux with Node.js runtime pre-installed",
		ApkPackage:  "nodejs",
	},
	"ruby": {
		Name:        "ruby",
		Description: "Alpine Linux with Ruby runtime pre-installed",
		ApkPackage:  "ruby",
	},
	"perl": {
		Name:        "perl",
		Description: "Alpine Linux with Perl runtime pre-installed",
		ApkPackage:  "perl",
	},
	"php": {
		Name:        "php",
		Description: "Alpine Linux with PHP runtime pre-installed",
		ApkPackage:  "php83",
	},
	"java": {
		Name:        "java",
		Description: "Alpine Linux with OpenJDK 17 runtime pre-installed",
		ApkPackage:  "openjdk17-jre-headless",
	},
}

// GetImagesDir resolves the persistent image cache directory on the host.
// It prioritizes the invoking non-root user's home (via SUDO_USER) to ensure rootless compatibility.
func GetImagesDir() string {
	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" {
		if u, err := user.Lookup(sudoUser); err == nil && u.HomeDir != "" {
			return filepath.Join(u.HomeDir, ".silo", "images")
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".silo", "images")
	}
	return "/tmp/silo/images"
}

// rootfsFileExists resolves relPath relative to root, re-anchoring absolute symlinks
// inside root (matching post-pivot_root container lookup) rather than following them onto the host.
func rootfsFileExists(root, relPath string) bool {
	cleanRoot := filepath.Clean(root)
	curRel := strings.TrimLeft(filepath.Clean(relPath), string(filepath.Separator))
	for hops := 0; hops < 16; hops++ {
		if curRel == "" || curRel == "." || curRel == ".." || strings.HasPrefix(curRel, ".."+string(filepath.Separator)) {
			return false
		}
		parts := strings.Split(curRel, string(filepath.Separator))
		curPath := cleanRoot
		followed := false
		for i, part := range parts {
			if part == "" || part == "." {
				continue
			}
			nextPath := filepath.Join(curPath, part)
			info, err := os.Lstat(nextPath)
			if err != nil {
				return false
			}
			if info.Mode()&os.ModeSymlink != 0 {
				target, err := os.Readlink(nextPath)
				if err != nil {
					return false
				}
				rem := strings.Join(parts[i+1:], string(filepath.Separator))
				var joined string
				if filepath.IsAbs(target) {
					joined = filepath.Join(strings.TrimLeft(filepath.Clean(target), string(filepath.Separator)), rem)
				} else {
					parentRel, err := filepath.Rel(cleanRoot, curPath)
					if err != nil {
						return false
					}
					joined = filepath.Clean(filepath.Join(parentRel, target, rem))
				}
				if joined == ".." || strings.HasPrefix(joined, ".."+string(filepath.Separator)) {
					return false
				}
				curRel = strings.TrimLeft(joined, string(filepath.Separator))
				followed = true
				break
			}
			curPath = nextPath
			if i == len(parts)-1 {
				return info.Mode().IsRegular()
			}
		}
		if !followed {
			return false
		}
	}
	return false
}

// isRootfsValid checks if the given directory contains a runnable shell binary inside rootfs.
func isRootfsValid(dir string) bool {
	return rootfsFileExists(dir, "bin/sh") || rootfsFileExists(dir, "bin/bash")
}

// validateImageName enforces safe single-segment image names without path traversal.
func validateImageName(imageName string) error {
	if imageName == "" || imageName == "." || imageName == ".." {
		return fmt.Errorf("invalid image name %q", imageName)
	}
	if strings.ContainsAny(imageName, "/\\") || strings.Contains(imageName, "..") {
		return fmt.Errorf("invalid image name %q: path separators and traversal segments are not allowed", imageName)
	}
	return nil
}

// withImageLock acquires an exclusive file lock per image to prevent concurrent downloads or synthesis races.
func withImageLock(imagesBase, lockKey string, fn func() error) error {
	if err := os.MkdirAll(imagesBase, 0755); err != nil {
		return err
	}
	lockPath := filepath.Join(imagesBase, "."+lockKey+".lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return fmt.Errorf("failed to open image lock %s: %w", lockPath, err)
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("failed to lock image %s: %w", lockKey, err)
	}
	defer func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }()
	return fn()
}

// EnsureImage checks the local cache for the requested image, automatically pulling or synthesizing it if missing.
func EnsureImage(imageName string) (string, error) {
	if err := validateImageName(imageName); err != nil {
		return "", err
	}

	imagesBase := GetImagesDir()
	targetRootfs := filepath.Join(imagesBase, imageName, "rootfs")

	// Tier 1: Check Local Disk Cache (Sub-millisecond fast path)
	if isRootfsValid(targetRootfs) {
		Thought("Image", "Found cached image '%s' at %s", imageName, targetRootfs)
		return targetRootfs, nil
	}

	Thought("Image", "Image '%s' not found locally in %s. Resolving...", imageName, imagesBase)

	spec, exists := ImageCatalog[imageName]
	if !exists {
		return "", fmt.Errorf("unknown image %q (valid catalog images: alpine, debian, ubuntu, python, node, ruby, perl, php, java)", imageName)
	}

	// Standalone rootfs download (Alpine or Debian/Ubuntu glibc)
	if spec.URLTemplate != "" {
		var resolved string
		err := withImageLock(imagesBase, imageName, func() error {
			if isRootfsValid(targetRootfs) {
				resolved = targetRootfs
				return nil
			}
			Thought("Image", "Downloading %s from official mirror...", spec.Description)
			if err := downloadAndExtractRootfs(spec, targetRootfs); err != nil {
				Thought("Image", "⚠️ Download failed: %v", err)
				return err
			}
			Thought("Image", "Cached image '%s' successfully at %s", imageName, targetRootfs)
			resolved = targetRootfs
			return nil
		})
		if err != nil {
			return "", fmt.Errorf("no cached image and failed to provision '%s': %w", imageName, err)
		}
		return resolved, nil
	}

	// Tier 2: Base Alpine Image Download (Prerequisite for dynamic synthesis)
	alpineRootfs := filepath.Join(imagesBase, "alpine", "rootfs")
	if !isRootfsValid(alpineRootfs) {
		err := withImageLock(imagesBase, "alpine", func() error {
			if isRootfsValid(alpineRootfs) {
				return nil
			}
			Thought("Image", "Downloading Alpine v%s minirootfs from official mirror...", ImageCatalog["alpine"].Version)
			if err := downloadAndExtractRootfs(ImageCatalog["alpine"], alpineRootfs); err != nil {
				Thought("Image", "⚠️ Base Alpine download failed: %v", err)
				return err
			}
			Thought("Image", "Cached base Alpine image successfully at %s", alpineRootfs)
			return nil
		})
		if err != nil {
			return "", fmt.Errorf("no cached image and failed to download base Alpine image: %w", err)
		}
	}

	// Tier 3: Dynamic Language Image Synthesis (apk snapshot)
	if spec.ApkPackage != "" {
		var resolved string
		err := withImageLock(imagesBase, imageName, func() error {
			if isRootfsValid(targetRootfs) {
				resolved = targetRootfs
				return nil
			}
			Thought("Image", "Synthesizing '%s' image on-demand by installing '%s'...", imageName, spec.ApkPackage)
			if err := synthesizeLanguageImage(alpineRootfs, targetRootfs, spec.ApkPackage); err != nil {
				return fmt.Errorf("failed to synthesize %q image (%s): %w", imageName, spec.ApkPackage, err)
			}
			Thought("Image", "Successfully synthesized and cached '%s' at %s", imageName, targetRootfs)
			resolved = targetRootfs
			return nil
		})
		if err != nil {
			return "", err
		}
		return resolved, nil
	}

	return alpineRootfs, nil
}

// downloadAndExtractRootfs streams the tarball directly to disk with zero temp files and retries
func downloadAndExtractRootfs(spec ImageSpec, targetDir string) error {
	arch := runtime.GOARCH
	var url string

	if spec.Name == "alpine" {
		alpineArch := arch
		switch arch {
		case "amd64":
			alpineArch = "x86_64"
		case "arm64":
			alpineArch = "aarch64"
		}
		url = fmt.Sprintf(spec.URLTemplate, alpineArch, alpineArch)
	} else {
		// Ubuntu/Debian base naming convention
		url = fmt.Sprintf(spec.URLTemplate, arch)
	}

	// Optimized, non-blocking HTTP client with connection pooling and generous handshake timeouts
	client := &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   15 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   15 * time.Second,
			ResponseHeaderTimeout: 20 * time.Second,
			DisableKeepAlives:     false,
			MaxIdleConns:          10,
		},
		Timeout: 90 * time.Second,
	}

	var resp *http.Response
	var err error

	// Retry loop for transient handshake/TLS hiccups
	for attempt := 1; attempt <= 2; attempt++ {
		resp, err = client.Get(url)
		if err == nil && resp.StatusCode == http.StatusOK {
			break
		}
		if resp != nil {
			resp.Body.Close()
		}
		if attempt < 2 {
			time.Sleep(1 * time.Second)
		}
	}

	if err != nil {
		return fmt.Errorf("HTTP request failed after retries: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("mirror returned HTTP %d for %s", resp.StatusCode, url)
	}

	expectedSHA := spec.SHA256[arch]
	hasher := sha256.New()
	hashedBody := io.TeeReader(resp.Body, hasher)

	// Decompress gzip on the fly without intermediate disk writing, extracting atomically
	gzReader, err := gzip.NewReader(hashedBody)
	if err != nil {
		return fmt.Errorf("gzip decompression failed: %w", err)
	}
	defer gzReader.Close()

	return extractTarGzSecureWithVerify(gzReader, targetDir, func() error {
		if expectedSHA == "" {
			return nil
		}
		// Drain trailing gzip/HTTP bytes so SHA256 covers the full stream.
		_, _ = io.Copy(io.Discard, hashedBody)
		actualSHA := hex.EncodeToString(hasher.Sum(nil))
		if actualSHA != expectedSHA {
			return fmt.Errorf("SHA256 mismatch for %s (%s): got %s, want %s", spec.Name, arch, actualSHA, expectedSHA)
		}
		Thought("Image", "Verified SHA256 digest for '%s': %s...", spec.Name, actualSHA[:16])
		return nil
	})
}

// isWithinDir returns true when target resolves inside base without escaping via "..".
func isWithinDir(base, target string) bool {
	cleanBase := filepath.Clean(base)
	cleanTarget := filepath.Clean(target)
	rel, err := filepath.Rel(cleanBase, cleanTarget)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// ensureSafeArchiveAncestors rejects traversal through absolute or escaping symlinks during extraction.
func ensureSafeArchiveAncestors(root, dir string) error {
	rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(dir))
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("archive entry escapes rootfs: %s", dir)
	}
	if rel == "." {
		return nil
	}
	cur := filepath.Clean(root)
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		if part == "" || part == "." {
			continue
		}
		cur = filepath.Join(cur, part)
		info, err := os.Lstat(cur)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			linkTarget, err := os.Readlink(cur)
			if err != nil {
				return err
			}
			if filepath.IsAbs(linkTarget) {
				return fmt.Errorf("refusing extraction through absolute symlink %s -> %s", cur, linkTarget)
			}
			resolved := filepath.Clean(filepath.Join(filepath.Dir(cur), linkTarget))
			if !isWithinDir(root, resolved) {
				return fmt.Errorf("refusing extraction through escaping symlink %s -> %s", cur, linkTarget)
			}
		}
	}
	return nil
}

const (
	// Generous extraction bounds to block decompression bombs / corrupt tar streams
	// while giving ~8x+ headroom over Ubuntu/Debian base rootfs images (~80-120 MiB extracted).
	maxArchiveFileBytes  int64 = 512 << 20 // 512 MiB per file
	maxArchiveTotalBytes int64 = 1 << 30   // 1 GiB total extracted
	maxArchiveEntries          = 100000
)

// swapDirectoryAtomic replaces targetDir with stagingDir while preserving targetDir if rename fails.
func swapDirectoryAtomic(stagingDir, targetDir string) error {
	parentDir := filepath.Dir(targetDir)
	var backupDir string
	if _, err := os.Lstat(targetDir); err == nil {
		tmpBackup, err := os.MkdirTemp(parentDir, "rootfs.old-*")
		if err != nil {
			return fmt.Errorf("failed to prepare backup directory: %w", err)
		}
		_ = os.Remove(tmpBackup)
		if err := os.Rename(targetDir, tmpBackup); err != nil {
			return fmt.Errorf("failed to move previous rootfs aside: %w", err)
		}
		backupDir = tmpBackup
	}
	if err := os.Rename(stagingDir, targetDir); err != nil {
		if backupDir != "" {
			_ = os.Rename(backupDir, targetDir)
		}
		return fmt.Errorf("failed to finalize rootfs directory: %w", err)
	}
	if backupDir != "" {
		_ = removeAllSafe(backupDir)
	}
	return nil
}

// extractTarGzSecure extracts a tar stream atomically into targetDir via a unique staging directory.
func extractTarGzSecure(r io.Reader, targetDir string) error {
	return extractTarGzSecureWithVerify(r, targetDir, nil)
}

// extractTarGzSecureWithVerify extracts a tar stream atomically into targetDir via a unique staging
// directory, running an optional post-extract verification hook (e.g. SHA256 digest) before rename.
func extractTarGzSecureWithVerify(r io.Reader, targetDir string, verifyFn func() error) error {
	parentDir := filepath.Dir(targetDir)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return err
	}

	tmpDir, err := os.MkdirTemp(parentDir, "rootfs.tmp-*")
	if err != nil {
		return fmt.Errorf("failed to create staging rootfs directory: %w", err)
	}
	success := false
	defer func() {
		if !success {
			_ = removeAllSafe(tmpDir)
		}
	}()

	tarReader := tar.NewReader(r)
	copyBuf := make([]byte, 64*1024)
	var entryCount int
	var totalExtracted int64

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("tar read error: %w", err)
		}
		entryCount++
		if entryCount > maxArchiveEntries {
			return fmt.Errorf("archive exceeds maximum entry limit (%d)", maxArchiveEntries)
		}

		cleanName := filepath.Clean(header.Name)
		if cleanName == "." {
			continue
		}
		if filepath.IsAbs(cleanName) {
			cleanName = strings.TrimLeft(cleanName, string(filepath.Separator))
		}
		targetPath := filepath.Join(tmpDir, cleanName)
		if !isWithinDir(tmpDir, targetPath) || targetPath == tmpDir {
			return fmt.Errorf("blocked unsafe tar path: %q", header.Name)
		}
		if err := ensureSafeArchiveAncestors(tmpDir, filepath.Dir(targetPath)); err != nil {
			return err
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if info, err := os.Lstat(targetPath); err == nil && info.Mode()&os.ModeSymlink != 0 {
				if err := ensureSafeArchiveAncestors(tmpDir, targetPath); err != nil {
					return err
				}
			} else if err := os.MkdirAll(targetPath, 0755); err != nil {
				return fmt.Errorf("failed to create directory %s: %w", cleanName, err)
			}
		case tar.TypeReg, tar.TypeRegA:
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return fmt.Errorf("failed to create parent directory for %s: %w", cleanName, err)
			}
			_ = os.Remove(targetPath)
			outFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, header.FileInfo().Mode().Perm())
			if err != nil {
				return fmt.Errorf("failed to create file %s: %w", cleanName, err)
			}
			fileLimit := maxArchiveFileBytes
			if rem := maxArchiveTotalBytes - totalExtracted; rem < fileLimit {
				fileLimit = rem
			}
			if fileLimit < 0 {
				return fmt.Errorf("archive exceeds maximum extracted size (%d bytes)", maxArchiveTotalBytes)
			}
			written, copyErr := io.CopyBuffer(outFile, io.LimitReader(tarReader, fileLimit+1), copyBuf)
			if copyErr != nil {
				_ = outFile.Close()
				return fmt.Errorf("failed to write file %s: %w", cleanName, copyErr)
			}
			if written > fileLimit {
				_ = outFile.Close()
				return fmt.Errorf("archive entry %s exceeds extraction size limit (%d bytes file / %d bytes total)", cleanName, maxArchiveFileBytes, maxArchiveTotalBytes)
			}
			totalExtracted += written
			if closeErr := outFile.Close(); closeErr != nil {
				return fmt.Errorf("failed to close file %s: %w", cleanName, closeErr)
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return fmt.Errorf("failed to create parent directory for symlink %s: %w", cleanName, err)
			}
			_ = os.Remove(targetPath)
			if err := os.Symlink(header.Linkname, targetPath); err != nil {
				return fmt.Errorf("failed to create symlink %s: %w", cleanName, err)
			}
		case tar.TypeLink:
			linkClean := strings.TrimLeft(filepath.Clean(header.Linkname), string(filepath.Separator))
			oldPath := filepath.Join(tmpDir, linkClean)
			if !isWithinDir(tmpDir, oldPath) || strings.HasPrefix(filepath.Clean(header.Linkname), "..") {
				return fmt.Errorf("blocked unsafe tar hardlink %q -> %q", header.Name, header.Linkname)
			}
			if err := ensureSafeArchiveAncestors(tmpDir, oldPath); err != nil {
				return err
			}
			if info, err := os.Lstat(oldPath); err != nil || info.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("unsafe hardlink target %q -> %q", header.Name, header.Linkname)
			}
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return fmt.Errorf("failed to create parent directory for hardlink %s: %w", cleanName, err)
			}
			_ = os.Remove(targetPath)
			if err := os.Link(oldPath, targetPath); err != nil {
				return fmt.Errorf("failed to create hardlink %s -> %s: %w", cleanName, linkClean, err)
			}
		}
	}

	if !isRootfsValid(tmpDir) {
		return fmt.Errorf("extracted archive does not contain a runnable shell (/bin/sh or /bin/bash)")
	}
	if verifyFn != nil {
		if err := verifyFn(); err != nil {
			return err
		}
	}

	// If executed under sudo, restore ownership using Lchown so symlinks never modify host targets.
	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" && os.Geteuid() == 0 {
		if u, err := user.Lookup(sudoUser); err == nil {
			uid, _ := strconv.Atoi(u.Uid)
			gid, _ := strconv.Atoi(u.Gid)
			_ = os.Lchown(parentDir, uid, gid)
			_ = filepath.WalkDir(tmpDir, func(p string, d fs.DirEntry, err error) error {
				if err == nil {
					_ = os.Lchown(p, uid, gid)
				}
				return nil
			})
		}
	}

	if err := swapDirectoryAtomic(tmpDir, targetDir); err != nil {
		return err
	}
	success = true
	return nil
}

// synthesizeLanguageImage clones base Alpine into a unique staging directory and installs apkPkg
// inside an unprivileged user/mount namespace so language synthesis works 100% rootless.
func synthesizeLanguageImage(baseRootfs, targetRootfs, apkPkg string) error {
	parentDir := filepath.Dir(targetRootfs)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return err
	}
	stagingRootfs, err := os.MkdirTemp(parentDir, "rootfs.tmp-*")
	if err != nil {
		return fmt.Errorf("failed to create synthesis staging dir: %w", err)
	}
	_ = os.Chmod(stagingRootfs, 0755)

	success := false
	defer func() {
		if !success {
			_ = removeAllSafe(stagingRootfs)
		}
	}()

	// 1. Copy base rootfs (fast file copy)
	copyCmd := exec.Command("cp", "-a", baseRootfs+"/.", stagingRootfs)
	if err := copyCmd.Run(); err != nil {
		return fmt.Errorf("failed to copy base rootfs: %w", err)
	}

	// 2. Inject host DNS configuration so apk can resolve package repositories
	resolvDst := filepath.Join(stagingRootfs, "etc", "resolv.conf")
	resolvSrc, err := os.ReadFile("/run/systemd/resolve/resolv.conf")
	if err != nil {
		resolvSrc, err = os.ReadFile("/etc/resolv.conf")
	}
	if err == nil {
		// Unlink first so we never write through a pre-existing symlink to the host.
		_ = os.Remove(resolvDst)
		_ = os.WriteFile(resolvDst, resolvSrc, 0644)
	}

	// 3. Run apk add inside our own rootless CLONE_NEWUSER | CLONE_NEWNS child (__synth)
	apkCmd := exec.Command("/proc/self/exe", "__synth", stagingRootfs, apkPkg)
	apkCmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWNS,
	}
	if os.Geteuid() != 0 {
		apkCmd.SysProcAttr.Cloneflags |= syscall.CLONE_NEWUSER
		apkCmd.SysProcAttr.UidMappings = []syscall.SysProcIDMap{
			{ContainerID: 0, HostID: os.Getuid(), Size: 1},
		}
		apkCmd.SysProcAttr.GidMappings = []syscall.SysProcIDMap{
			{ContainerID: 0, HostID: os.Getgid(), Size: 1},
		}
		apkCmd.SysProcAttr.GidMappingsEnableSetgroups = false
	}

	if out, err := apkCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("apk add %s failed: %v (%s)", apkPkg, err, string(out))
	}

	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" && os.Geteuid() == 0 {
		if u, err := user.Lookup(sudoUser); err == nil {
			uid, _ := strconv.Atoi(u.Uid)
			gid, _ := strconv.Atoi(u.Gid)
			_ = os.Lchown(parentDir, uid, gid)
			_ = filepath.WalkDir(stagingRootfs, func(p string, d fs.DirEntry, err error) error {
				if err == nil {
					_ = os.Lchown(p, uid, gid)
				}
				return nil
			})
		}
	}

	if err := swapDirectoryAtomic(stagingRootfs, targetRootfs); err != nil {
		return err
	}
	success = true
	return nil
}

// runSynthChild executes inside CLONE_NEWUSER | CLONE_NEWNS to chroot into stagingRootfs and run apk add.
func runSynthChild(targetRootfs, apkPkg string) int {
	_ = syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, "")
	if err := setupDev(targetRootfs); err != nil {
		fmt.Fprintf(os.Stderr, "synth setup /dev failed: %v\n", err)
		return 1
	}
	if err := syscall.Chroot(targetRootfs); err != nil {
		fmt.Fprintf(os.Stderr, "synth chroot failed: %v\n", err)
		return 1
	}
	if err := syscall.Chdir("/"); err != nil {
		fmt.Fprintf(os.Stderr, "synth chdir failed: %v\n", err)
		return 1
	}

	apkArgs := []string{"/sbin/apk", "add", "--no-cache", "--no-chown", apkPkg}
	if err := syscall.Exec("/sbin/apk", apkArgs, []string{"PATH=/bin:/sbin:/usr/bin:/usr/sbin"}); err != nil {
		fmt.Fprintf(os.Stderr, "synth exec apk failed: %v\n", err)
		return 1
	}
	return 0
}
