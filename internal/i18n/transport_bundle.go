package i18n

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// TransportBundleEntry is one regular file in a deterministic transport ZIP.
// Transport bundles are never semantic authority or review evidence.
type TransportBundleEntry struct {
	Path string
	Data []byte
}

// TransportBundleFile is the shared, machine-readable file inventory shape.
type TransportBundleFile struct {
	BundlePath     string `json:"bundle_path"`
	RepositoryPath string `json:"repository_path,omitempty"`
	SHA256         string `json:"sha256"`
	Size           int64  `json:"size,omitempty"`
}

func NewTransportBundleFile(bundlePath, repositoryPath string, data []byte) TransportBundleFile {
	return TransportBundleFile{
		BundlePath: bundlePath, RepositoryPath: repositoryPath,
		SHA256: sum(data), Size: int64(len(data)),
	}
}

func validateTransportBundlePath(name string) error {
	if !utf8.ValidString(name) || strings.ContainsAny(name, "\x00\\") || !filepath.IsLocal(name) || path.Clean(name) != name || name == "." {
		return fmt.Errorf("unsafe bundle path %q", name)
	}
	return nil
}

// LocalTransportPath resolves both external and repository-relative
// transports. No existing parent can be an alias. The caller enforces the
// required leaf type or absence and uses the returned path for all I/O.
func LocalTransportPath(name string) (string, error) {
	if name == "" || !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
		return "", fmt.Errorf("invalid local transport path")
	}
	full, err := filepath.Abs(name)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(full)
	for p := dir; p != filepath.Dir(p); p = filepath.Dir(p) {
		info, err := os.Lstat(p)
		if err != nil && !os.IsNotExist(err) {
			return "", err
		}
		if err == nil && !info.IsDir() {
			return "", fmt.Errorf("unsafe transport parent: %s", p)
		}
	}
	return full, nil
}

// ReadLocalTransportFile is shared by stage inputs and the batch evidence
// readers. Reject nonregular leaves before opening (including dangling links).
func ReadLocalTransportFile(name string) ([]byte, error) {
	path, err := LocalTransportPath(name)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("expected a regular non-symlink file: %s", name)
	}
	return os.ReadFile(path)
}

// WriteDeterministicTransportBundle writes byte-stable, uncompressed ZIP
// bytes. manifest.json is always first; all other entries are path-sorted.
func WriteDeterministicTransportBundle(manifest []byte, entries []TransportBundleEntry) ([]byte, error) {
	return writeDeterministicTransportBundle(manifest, entries, zip.Store)
}

const deterministicTransportDeflateLevel = 5

// Compression is opt-in. Existing artifact families retain their Store bytes.
func writeDeterministicTransportBundle(manifest []byte, entries []TransportBundleEntry, method uint16) ([]byte, error) {
	if method != zip.Store && method != zip.Deflate {
		return nil, fmt.Errorf("unsupported transport compression method %d", method)
	}
	all := make([]TransportBundleEntry, 0, len(entries)+1)
	all = append(all, TransportBundleEntry{Path: "manifest.json", Data: manifest})
	all = append(all, entries...)
	seen := map[string]bool{}
	for _, entry := range all {
		if err := validateTransportBundlePath(entry.Path); err != nil {
			return nil, err
		}
		if seen[entry.Path] {
			return nil, fmt.Errorf("duplicate bundle path %q", entry.Path)
		}
		seen[entry.Path] = true
	}
	sort.Slice(all[1:], func(i, j int) bool { return all[i+1].Path < all[j+1].Path })

	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	if method == zip.Deflate {
		writer.RegisterCompressor(zip.Deflate, func(dst io.Writer) (io.WriteCloser, error) {
			return flate.NewWriter(dst, deterministicTransportDeflateLevel)
		})
	}
	for _, entry := range all {
		header := &zip.FileHeader{Name: entry.Path, Method: method}
		header.SetMode(0644)
		header.Modified = time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC)
		file, err := writer.CreateHeader(header)
		if err != nil {
			return nil, err
		}
		if _, err := file.Write(entry.Data); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// ReadTransportBundle rejects directories, symlinks, path traversal,
// duplicate/unexpected ZIP metadata, and oversized members before returning
// the exact regular-file map.
func ReadTransportBundle(data []byte, maxFiles int, maxTotalBytes int64) (map[string][]byte, error) {
	if maxTotalBytes < 0 {
		return nil, fmt.Errorf("invalid transport byte limit")
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open transport bundle: %w", err)
	}
	if len(reader.File) == 0 || len(reader.File) > maxFiles {
		return nil, fmt.Errorf("transport bundle file count %d is outside 1..%d", len(reader.File), maxFiles)
	}
	files := make(map[string][]byte, len(reader.File))
	var total int64
	for _, file := range reader.File {
		if err := validateTransportBundlePath(file.Name); err != nil {
			return nil, err
		}
		if file.FileInfo().IsDir() || !file.Mode().IsRegular() {
			return nil, fmt.Errorf("bundle entry %q is not a regular file", file.Name)
		}
		if file.Method != zip.Store && file.Method != zip.Deflate {
			return nil, fmt.Errorf("bundle entry %q uses unsupported compression method", file.Name)
		}
		if _, exists := files[file.Name]; exists {
			return nil, fmt.Errorf("duplicate bundle entry %q", file.Name)
		}
		if file.UncompressedSize64 > uint64(maxTotalBytes-total) {
			return nil, fmt.Errorf("transport bundle exceeds %d bytes", maxTotalBytes)
		}
		payload, err := readTransportBundleFile(file, maxTotalBytes-total)
		if err != nil {
			return nil, err
		}
		total += int64(len(payload))
		files[file.Name] = payload
	}
	if _, ok := files["manifest.json"]; !ok {
		return nil, fmt.Errorf("transport bundle is missing manifest.json")
	}
	return files, nil
}

// The limit applies to logical bytes, independently of compressed ZIP size.
// archive/zip verifies each member's actual size and CRC while reading to EOF.
func readTransportBundleFile(file *zip.File, remaining int64) ([]byte, error) {
	if remaining < 0 || file.UncompressedSize64 > uint64(remaining) {
		return nil, fmt.Errorf("transport member exceeds remaining byte limit")
	}
	stream, err := file.Open()
	if err != nil {
		return nil, err
	}
	payload, readErr := io.ReadAll(io.LimitReader(stream, remaining+1))
	closeErr := stream.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if int64(len(payload)) > remaining {
		return nil, fmt.Errorf("transport member exceeds remaining byte limit")
	}
	return payload, nil
}

func ValidateTransportBundleInventory(files map[string][]byte, inventory []TransportBundleFile, allowManifest bool) error {
	want := make(map[string]TransportBundleFile, len(inventory)+1)
	if allowManifest {
		want["manifest.json"] = TransportBundleFile{BundlePath: "manifest.json"}
	}
	for _, item := range inventory {
		if err := validateTransportBundlePath(item.BundlePath); err != nil {
			return err
		}
		if item.BundlePath == "manifest.json" || want[item.BundlePath].BundlePath != "" {
			return fmt.Errorf("duplicate inventory path %q", item.BundlePath)
		}
		if !validSHA256(item.SHA256) || item.Size < 0 {
			return fmt.Errorf("invalid inventory identity for %q", item.BundlePath)
		}
		want[item.BundlePath] = item
	}
	if len(files) != len(want) {
		return fmt.Errorf("bundle file set mismatch: got %d files, want %d", len(files), len(want))
	}
	for name, data := range files {
		item, ok := want[name]
		if !ok {
			return fmt.Errorf("unexpected bundle entry %q", name)
		}
		if name == "manifest.json" {
			continue
		}
		if int64(len(data)) != item.Size || sum(data) != item.SHA256 {
			return fmt.Errorf("bundle entry identity mismatch: %s", name)
		}
	}
	return nil
}
