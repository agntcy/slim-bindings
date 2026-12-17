// Copyright AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

// slim-bindings-setup downloads and installs the SLIM bindings native library.
//
// Usage:
//
//	go install github.com/agntcy/slim-bindings-go/cmd/slim-bindings-setup@latest
//	slim-bindings-setup
package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"go/build"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
)

const (
	// GitHub release URL pattern - downloads from agntcy/slim-bindings releases
	releaseURLTemplate = "https://github.com/agntcy/slim-bindings/releases/download/slim-bindings-%s/slim-bindings-%s.zip"
	// Cache directory name
	cacheDirName = "slim-bindings"
)

// Version returns the module version from build info.
func Version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "(unknown)"
	}
	return info.Main.Version
}

// GetABI returns the ABI identifier for the current platform.
// On Linux, this detects whether the system uses musl or glibc (gnu).
func GetABI() string {
	if runtime.GOOS != "linux" {
		return ""
	}

	// Detect musl vs glibc
	if isMusl() {
		return "musl"
	}
	return "gnu"
}

// isMusl checks if the system is using musl libc instead of glibc.
// It looks for the musl dynamic linker in common locations.
func isMusl() bool {
	// Check for musl dynamic linker in /lib
	if entries, err := os.ReadDir("/lib"); err == nil {
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), "ld-musl-") {
				return true
			}
		}
	}

	// Check in /usr/lib for some distributions
	if entries, err := os.ReadDir("/usr/lib"); err == nil {
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), "ld-musl-") {
				return true
			}
		}
	}

	return false
}

// GetTarget returns the target triple for the given OS/arch/ABI.
// If goos, arch, or abi are empty, it uses the current runtime values.
func GetTarget(goos, arch, abi string) string {
	if goos == "" {
		goos = runtime.GOOS
	}
	if arch == "" {
		arch = runtime.GOARCH
	}
	if abi == "" {
		abi = GetABI()
	}

	switch goos {
	case "darwin":
		if arch == "arm64" {
			return "aarch64-apple-darwin"
		}
		return "x86_64-apple-darwin"
	case "linux":

		// Use provided ABI or default to gnu
		libc := "gnu"
		if abi != "" {
			// If a non-standard ABI is provided, use it
			libc = abi
		}

		if arch == "arm64" {
			return fmt.Sprintf("aarch64-unknown-linux-%s", libc)
		}
		return fmt.Sprintf("x86_64-unknown-linux-%s", libc)
	case "windows":
		// Go's cgo on Windows needs a GNU-style (MinGW / llvm-mingw) C toolchain.
		// amd64 uses the MinGW static library. There is no aarch64 MinGW library,
		// so arm64 links the MSVC-ABI static library through llvm-mingw's lld.
		if arch == "arm64" {
			return "aarch64-pc-windows-msvc"
		}
		return "x86_64-pc-windows-gnu"
	}

	return fmt.Sprintf("%s-unknown-%s", arch, goos)
}

// GetCacheDir returns the versioned cache directory for SLIM bindings libraries.
// Libraries are stored under $GOPATH/.cgo-cache/slim-bindings/<version> to support
// side-by-side installations and reliable cache invalidation when upgrading.
func GetCacheDir() (string, error) {
	gopath := build.Default.GOPATH
	if gopath == "" {
		return "", fmt.Errorf("failed to determine GOPATH")
	}

	version := Version()
	return filepath.Join(gopath, ".cgo-cache", cacheDirName, version), nil
}

// isMSVCTarget reports whether target is a Windows MSVC-ABI Rust target triple.
func isMSVCTarget(target string) bool {
	return strings.HasSuffix(target, "-windows-msvc")
}

// TargetToLibraryName converts a Rust target triple to the library name format.
// Example: "aarch64-unknown-linux-gnu" -> "libslim_bindings_aarch64_linux_gnu.a"
//
// Windows MSVC targets are the exception: rustc names their static library
// without the "lib" prefix and with a ".lib" extension, and the release archive
// keeps that name. Example: "aarch64-pc-windows-msvc" ->
// "slim_bindings_aarch64_windows_msvc.lib". The cgo directive links it with
// -lslim_bindings_aarch64_windows_msvc (lld resolves "<name>.lib").
func TargetToLibraryName(target string) string {
	if isMSVCTarget(target) {
		arch, _, _ := strings.Cut(target, "-")
		return fmt.Sprintf("slim_bindings_%s_windows_msvc.lib", arch)
	}

	// Replace hyphens with underscores and remove "unknown-" prefix
	name := strings.ReplaceAll(target, "-unknown-", "_")
	name = strings.ReplaceAll(name, "-", "_")
	return fmt.Sprintf("libslim_bindings_%s.a", name)
}

// LibraryPath returns the path to the native library for the specified target.
func LibraryPath(target string) (string, error) {
	cacheDir, err := GetCacheDir()
	if err != nil {
		return "", err
	}

	libName := TargetToLibraryName(target)
	libPath := filepath.Join(cacheDir, libName)

	if _, err := os.Stat(libPath); err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("library not found - run 'slim-bindings-setup' to download")
		}
		return "", err
	}

	return libPath, nil
}

// IsLibraryInstalled checks if the library is installed for the specified target.
func IsLibraryInstalled(target string) bool {
	_, err := LibraryPath(target)
	return err == nil
}

// emptyArchive is the smallest valid "ar" archive: just the global header.
const emptyArchive = "!<arch>\n"

// supportFiles returns the extra files, name -> content, that must sit next to
// the native library for cgo to link it.
//
// The MSVC static library carries "/DEFAULTLIB:oldnames.lib" directives. With an
// llvm-mingw toolchain lld turns them into "-loldnames" and fails if
// liboldnames.a cannot be found; llvm-mingw does not ship it (its C runtime
// already provides the POSIX-style names oldnames.lib exists for). cgo rejects
// "-Wl,/nodefaultlib:oldnames.lib", so provide an empty archive instead.
func supportFiles(target string) map[string]string {
	if isMSVCTarget(target) {
		return map[string]string{"liboldnames.a": emptyArchive}
	}
	return nil
}

// installSupportFiles writes the support files for target into dir, leaving
// existing files untouched.
func installSupportFiles(dir, target string) error {
	for name, content := range supportFiles(target) {
		path := filepath.Join(dir, name)
		// Rewrite a truncated file (e.g. an interrupted earlier run) too.
		if info, err := os.Stat(path); err == nil && info.Size() >= int64(len(content)) {
			continue
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return fmt.Errorf("failed to write %s: %w", path, err)
		}
	}
	return nil
}

// isLibraryFile reports whether a release archive entry is the static library
// to extract for target: the ".a" archive, or, for Windows MSVC targets, the
// ".lib" static library. Import libraries (".dll.a", ".dll.lib") never are.
func isLibraryFile(target, name string) bool {
	if strings.HasSuffix(name, ".a") {
		return !strings.HasSuffix(name, ".dll.a")
	}
	if isMSVCTarget(target) && strings.HasSuffix(name, ".lib") {
		return !strings.HasSuffix(name, ".dll.lib")
	}
	return false
}

// DownloadLibrary downloads the library for the specified platform.
func DownloadLibrary(target string) error {
	version := Version()

	cacheDir, err := GetCacheDir()
	if err != nil {
		return fmt.Errorf("failed to get cache directory: %w", err)
	}

	// Create cache directory
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", cacheDir, err)
	}

	url := fmt.Sprintf(releaseURLTemplate, version, target)
	fmt.Printf("📦 Downloading SLIM bindings library...\n")
	fmt.Printf("   Version:  %s\n", version)
	fmt.Printf("   Platform: %s\n", target)
	fmt.Printf("   URL:      %s\n", url)

	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("library not found for platform %s at version %s", target, version)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status: %s", resp.Status)
	}

	// Download to temp file first (zip requires random access)
	tmpFile, err := os.CreateTemp("", "slim-bindings-*.zip")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := io.Copy(tmpFile, resp.Body); err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}

	// Open zip file
	zipReader, err := zip.OpenReader(tmpFile.Name())
	if err != nil {
		return fmt.Errorf("failed to open zip file: %w", err)
	}
	defer zipReader.Close()

	extractedFiles := 0

	for _, file := range zipReader.File {
		// Only extract library files
		name := file.Name
		if !isLibraryFile(target, name) {
			continue
		}

		// Validate and sanitize the file name to prevent Zip Slip attacks
		// Use only the base name to prevent directory traversal
		baseName := filepath.Base(name)
		if baseName == "." || baseName == ".." || baseName == "" {
			continue // Skip invalid entries
		}

		outPath := filepath.Join(cacheDir, baseName)

		// Verify the resulting path is within the cache directory (defense in depth)
		if !strings.HasPrefix(filepath.Clean(outPath), filepath.Clean(cacheDir)) {
			return fmt.Errorf("invalid zip entry path (directory traversal attempt): %s", name)
		}

		// Extract file
		rc, err := file.Open()
		if err != nil {
			return fmt.Errorf("failed to open zip entry %s: %w", name, err)
		}

		outFile, err := os.Create(outPath)
		if err != nil {
			rc.Close()
			return fmt.Errorf("failed to create file %s: %w", outPath, err)
		}

		if _, err := io.Copy(outFile, rc); err != nil {
			outFile.Close()
			rc.Close()
			return fmt.Errorf("failed to extract file: %w", err)
		}

		outFile.Close()
		rc.Close()

		info, _ := os.Stat(outPath)
		sizeMB := float64(info.Size()) / 1024 / 1024
		fmt.Printf("   Extracted: %s (%.1f MB)\n", baseName, sizeMB)
		extractedFiles++
	}

	if extractedFiles == 0 {
		return fmt.Errorf("no library files found in archive")
	}

	if err := installSupportFiles(cacheDir, target); err != nil {
		return err
	}

	fmt.Printf("✅ Library installed to: %s\n", cacheDir)
	return nil
}

func main() {
	// Parse command-line flags
	targetFlag := flag.String("target", "", "Rust target triple (e.g., x86_64-unknown-linux-gnu). If not provided, uses current OS/arch.")
	archFlag := flag.String("arch", "", "Architecture (e.g., amd64, arm64). If not provided, uses current arch.")
	osFlag := flag.String("os", "", "Operating system (e.g., linux, windows, darwin). If not provided, uses current OS.")
	abiFlag := flag.String("abi", "", "ABI variant (e.g., gnu, musl for Linux). If not provided, auto-detects current ABI.")

	flag.Parse()

	// Determine the target
	var target string
	if *targetFlag != "" {
		target = *targetFlag
	} else {
		target = GetTarget(*osFlag, *archFlag, *abiFlag)
		if target == "" {
			fmt.Fprintf(os.Stderr, "❌ Invalid target: %s/%s\n", *osFlag, *archFlag)
			os.Exit(1)
		}
	}

	// Display detected ABI info if relevant
	detectedABI := GetABI()
	abiInfo := ""
	if detectedABI != "" {
		abiInfo = fmt.Sprintf(" (ABI: %s)", detectedABI)
	}

	fmt.Println("╔═══════════════════════════════════════════════════════════╗")
	fmt.Println("║              SLIM Bindings Setup                          ║")
	fmt.Println("╚═══════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Printf("Version:  %s\n", Version())
	fmt.Printf("Platform: %s/%s%s\n", runtime.GOOS, runtime.GOARCH, abiInfo)
	fmt.Printf("Target:   %s\n", target)
	fmt.Println()

	if IsLibraryInstalled(target) {
		libPath, _ := LibraryPath(target)
		if err := installSupportFiles(filepath.Dir(libPath), target); err != nil {
			fmt.Fprintf(os.Stderr, "\n❌ Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✅ Library already installed!")
		fmt.Printf("   Location: %s\n", libPath)
		return
	}

	if err := DownloadLibrary(target); err != nil {
		fmt.Fprintf(os.Stderr, "\n❌ Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("✅ Setup complete! You can now build Go projects using SLIM bindings.")
}
