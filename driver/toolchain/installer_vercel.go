//go:build vercel

package toolchain

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Vercel's Go preset bundles only the server binary into the function, so the toolchain prepared by script/build-vercel.sh travels inside it
//
//go:embed toolchain.tar.gz
var toolchainTarGz []byte

// Install ignores the configured go command and returns the one extracted from the embedded toolchain
func (i *Installer) Install() (string, error) {
	dir := filepath.Join(os.TempDir(), "toolchain")
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}
	if err := extractTarGz(toolchainTarGz, dir); err != nil {
		return "", fmt.Errorf("extract toolchain: %w", err)
	}
	// The tarball carries a standard library cache prebuilt by script/build-vercel.sh; go can't derive a cache from HOME in the function environment anyway
	if err := os.Setenv("GOCACHE", filepath.Join(dir, "gocache")); err != nil {
		return "", err
	}
	return filepath.Join(dir, "go", "bin", "go"), nil
}

func extractTarGz(data []byte, dst string) error {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if !filepath.IsLocal(hdr.Name) {
			return fmt.Errorf("unexpected path %q", hdr.Name)
		}
		path := filepath.Join(dst, hdr.Name)
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := writeFile(path, tr, hdr.FileInfo().Mode().Perm()); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unexpected entry type %q for %q", hdr.Typeflag, hdr.Name)
		}
	}
}

func writeFile(path string, r io.Reader, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
