package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: archive <dist-dir>")
		os.Exit(2)
	}
	if err := archiveDir(os.Args[1]); err != nil {
		fmt.Fprintf(os.Stderr, "archive: %v\n", err)
		os.Exit(1)
	}
}

func archiveDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(strings.ToLower(entry.Name()), ".zip") {
			continue
		}
		name := entry.Name()
		base := name
		mode := os.FileMode(0755)
		if strings.HasSuffix(strings.ToLower(name), ".exe") {
			base = strings.TrimSuffix(name, ".exe")
			mode = 0644
		}
		src := filepath.Join(dir, name)
		dst := filepath.Join(dir, base+".zip")
		if err := writeZip(src, dst, name, mode); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func writeZip(srcPath, zipPath, entryName string, mode os.FileMode) (err error) {
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	info, err := src.Stat()
	if err != nil {
		return err
	}
	dst, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	zw := zip.NewWriter(dst)
	defer func() {
		cerr := zw.Close()
		if err == nil {
			err = cerr
		}
	}()

	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = entryName
	header.Method = zip.Deflate
	// Store a Unix mode so unzip on macOS and Linux keeps the executable bit.
	header.SetMode(mode)

	writer, err := zw.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = io.Copy(writer, src)
	return err
}
