// Package localtools holds deterministic, 0-token local tools
// (Fase A hardening + Fase B tools, Lucas 2026-12-15): everything
// here is Go standard library only, runs offline, and never sends
// data anywhere. This file: encrypted portable backup, encrypted
// secret vault (works the same on Windows, where chmod 0600 does
// not), EXIF/GPS photo metadata, web/IoT health watch and a
// doctor report. Synthetic examples only; no private data.
package localtools

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ---- encrypted envelope (backup + vault share it) ----

// Envelope format: magic "CHASEENC1" | salt(16) | nonce(12) |
// AES-256-GCM ciphertext. Key = PBKDF2-HMAC-SHA256(passphrase,
// salt, 210000 iterations, 32 bytes), implemented here because
// x/crypto is outside the standard library.
var envelopeMagic = []byte("CHASEENC1")

const (
	pbkdf2Iterations = 210000
	maxBackupBytes   = 256 << 20 // declared cap; GCM seals in memory
)

func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	var dk []byte
	for block := 1; len(dk) < keyLen; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], uint32(block))
		mac.Write(b[:])
		u := mac.Sum(nil)
		t := append([]byte(nil), u...)
		for i := 1; i < iter; i++ {
			mac = hmac.New(sha256.New, password)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

func sealEnvelope(plain []byte, passphrase string) ([]byte, error) {
	if len(passphrase) < 8 {
		return nil, errors.New("localtools: passphrase too short (minimum 8 characters)")
	}
	salt := make([]byte, 16)
	nonce := make([]byte, 12)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	key := pbkdf2SHA256([]byte(passphrase), salt, pbkdf2Iterations, 32)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	out := append([]byte(nil), envelopeMagic...)
	out = append(out, salt...)
	out = append(out, nonce...)
	out = gcm.Seal(out, nonce, plain, envelopeMagic)
	return out, nil
}

func openEnvelope(data []byte, passphrase string) ([]byte, error) {
	head := len(envelopeMagic) + 16 + 12
	if len(data) <= head || !bytes.Equal(data[:len(envelopeMagic)], envelopeMagic) {
		return nil, errors.New("localtools: not a Chase encrypted envelope")
	}
	salt := data[len(envelopeMagic) : len(envelopeMagic)+16]
	nonce := data[len(envelopeMagic)+16 : head]
	key := pbkdf2SHA256([]byte(passphrase), salt, pbkdf2Iterations, 32)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, nonce, data[head:], envelopeMagic)
	if err != nil {
		return nil, errors.New("localtools: wrong passphrase or corrupted envelope")
	}
	return plain, nil
}

// SealSecrets encrypts a secret map (API keys etc.) for storage on
// any OS, Windows included. The passphrase never touches disk.
func SealSecrets(secrets map[string]string, passphrase string) ([]byte, error) {
	raw, err := json.Marshal(secrets)
	if err != nil {
		return nil, err
	}
	return sealEnvelope(raw, passphrase)
}

// OpenSecrets reverses SealSecrets.
func OpenSecrets(data []byte, passphrase string) (map[string]string, error) {
	raw, err := openEnvelope(data, passphrase)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// EncryptedBackup packs srcDir into dstFile as tar.gz inside the
// encrypted envelope (.tar.gz.enc). Symlinks escaping srcDir are
// skipped, never followed. dstFile is written 0600 atomically.
func EncryptedBackup(srcDir, dstFile, passphrase string) (files int, err error) {
	root, err := filepath.EvalSymlinks(srcDir)
	if err != nil {
		return 0, err
	}
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 {
			target, terr := filepath.EvalSymlinks(path)
			if terr != nil || (target != root && !strings.HasPrefix(target, root+string(os.PathSeparator))) {
				return nil // escaping symlink: skip, never follow
			}
			return nil // internal symlinks are not packed as files
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if buf.Len()+int(info.Size()) > maxBackupBytes {
			return fmt.Errorf("localtools: backup exceeds declared cap of %d bytes", maxBackupBytes)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		hdr := &tar.Header{Name: filepath.ToSlash(rel), Mode: 0o600, Size: info.Size(), ModTime: info.ModTime()}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(tw, f)
		closeErr := f.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		files++
		return nil
	})
	if err != nil {
		return files, err
	}
	if err := tw.Close(); err != nil {
		return files, err
	}
	if err := gz.Close(); err != nil {
		return files, err
	}
	sealed, err := sealEnvelope(buf.Bytes(), passphrase)
	if err != nil {
		return files, err
	}
	tmp := dstFile + ".tmp"
	if err := os.WriteFile(tmp, sealed, 0o600); err != nil {
		return files, err
	}
	if err := os.Rename(tmp, dstFile); err != nil {
		return files, err
	}
	return files, nil
}

// RestoreEncryptedBackup decrypts srcFile into dstDir. Entries
// escaping dstDir (../, absolute paths, links) are rejected.
func RestoreEncryptedBackup(srcFile, dstDir, passphrase string) (files int, err error) {
	data, err := os.ReadFile(srcFile)
	if err != nil {
		return 0, err
	}
	plain, err := openEnvelope(data, passphrase)
	if err != nil {
		return 0, err
	}
	gz, err := gzip.NewReader(bytes.NewReader(plain))
	if err != nil {
		return 0, err
	}
	tr := tar.NewReader(gz)
	if err := os.MkdirAll(dstDir, 0o700); err != nil {
		return 0, err
	}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return files, err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue // links and devices never restore
		}
		clean := filepath.Clean(filepath.FromSlash(hdr.Name))
		if clean == "." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) || filepath.IsAbs(clean) {
			return files, fmt.Errorf("localtools: unsafe path in backup: %q", hdr.Name)
		}
		target := filepath.Join(dstDir, clean)
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return files, err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
		if err != nil {
			return files, err
		}
		_, copyErr := io.Copy(out, io.LimitReader(tr, maxBackupBytes))
		closeErr := out.Close()
		if copyErr != nil {
			return files, copyErr
		}
		if closeErr != nil {
			return files, closeErr
		}
		files++
	}
	return files, nil
}

// ---- photo_geo: EXIF date + GPS from JPEG headers ----

// PhotoMeta is what a field photo header declares about itself.
type PhotoMeta struct {
	DateTimeOriginal string  // "2006:01:02 15:04:05" as stored, "" if absent
	Latitude         float64 // decimal degrees, NaN if absent
	Longitude        float64
	HasGPS           bool
}

// PhotoGeoJPEG reads EXIF directly from JPEG APP1/TIFF headers:
// no external library, 0 tokens. Missing EXIF is not an error.
func PhotoGeoJPEG(path string) (PhotoMeta, error) {
	meta := PhotoMeta{Latitude: math.NaN(), Longitude: math.NaN()}
	data, err := os.ReadFile(path)
	if err != nil {
		return meta, err
	}
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return meta, errors.New("localtools: not a JPEG file")
	}
	for i := 2; i+4 <= len(data); {
		if data[i] != 0xFF {
			break
		}
		marker := data[i+1]
		if marker == 0xDA || marker == 0xD9 { // scan data / end
			break
		}
		size := int(binary.BigEndian.Uint16(data[i+2:]))
		if size < 2 || i+2+size > len(data) {
			break
		}
		segment := data[i+4 : i+2+size]
		if marker == 0xE1 && bytes.HasPrefix(segment, []byte("Exif\x00\x00")) {
			parseTIFF(segment[6:], &meta)
			return meta, nil
		}
		i += 2 + size
	}
	return meta, nil
}

func parseTIFF(t []byte, meta *PhotoMeta) {
	if len(t) < 8 {
		return
	}
	var bo binary.ByteOrder = binary.BigEndian
	if string(t[:2]) == "II" {
		bo = binary.LittleEndian
	} else if string(t[:2]) != "MM" {
		return
	}
	ifd0 := int(bo.Uint32(t[4:]))
	exifIFD, gpsIFD := 0, 0
	walkIFD(t, bo, ifd0, func(tag uint16, typ uint16, count uint32, valOff int) {
		switch tag {
		case 0x8769:
			exifIFD = int(bo.Uint32(t[valOff:]))
		case 0x8825:
			gpsIFD = int(bo.Uint32(t[valOff:]))
		case 0x0132:
			if meta.DateTimeOriginal == "" {
				meta.DateTimeOriginal = tiffString(t, bo, typ, count, valOff)
			}
		}
	})
	if exifIFD > 0 {
		walkIFD(t, bo, exifIFD, func(tag uint16, typ uint16, count uint32, valOff int) {
			if tag == 0x9003 {
				meta.DateTimeOriginal = tiffString(t, bo, typ, count, valOff)
			}
		})
	}
	if gpsIFD > 0 {
		var latRef, lonRef string
		var lat, lon []float64
		walkIFD(t, bo, gpsIFD, func(tag uint16, typ uint16, count uint32, valOff int) {
			switch tag {
			case 1:
				latRef = tiffString(t, bo, typ, count, valOff)
			case 2:
				lat = tiffRationals(t, bo, count, valOff)
			case 3:
				lonRef = tiffString(t, bo, typ, count, valOff)
			case 4:
				lon = tiffRationals(t, bo, count, valOff)
			}
		})
		if len(lat) == 3 && len(lon) == 3 {
			meta.Latitude = lat[0] + lat[1]/60 + lat[2]/3600
			if latRef == "S" {
				meta.Latitude = -meta.Latitude
			}
			meta.Longitude = lon[0] + lon[1]/60 + lon[2]/3600
			if lonRef == "W" {
				meta.Longitude = -meta.Longitude
			}
			meta.HasGPS = true
		}
	}
}

func walkIFD(t []byte, bo binary.ByteOrder, off int, fn func(tag, typ uint16, count uint32, valOff int)) {
	if off < 0 || off+2 > len(t) {
		return
	}
	n := int(bo.Uint16(t[off:]))
	for i := 0; i < n; i++ {
		e := off + 2 + i*12
		if e+12 > len(t) {
			return
		}
		fn(bo.Uint16(t[e:]), bo.Uint16(t[e+2:]), bo.Uint32(t[e+4:]), e+8)
	}
}

func tiffValueBytes(t []byte, bo binary.ByteOrder, typ uint16, count uint32, valOff int) []byte {
	sizes := map[uint16]int{1: 1, 2: 1, 3: 2, 4: 4, 5: 8, 7: 1, 9: 4, 10: 8}
	size, ok := sizes[typ]
	if !ok {
		return nil
	}
	total := size * int(count)
	if total <= 4 {
		if valOff+total > len(t) {
			return nil
		}
		return t[valOff : valOff+total]
	}
	off := int(bo.Uint32(t[valOff:]))
	if off < 0 || off+total > len(t) {
		return nil
	}
	return t[off : off+total]
}

func tiffString(t []byte, bo binary.ByteOrder, typ uint16, count uint32, valOff int) string {
	b := tiffValueBytes(t, bo, typ, count, valOff)
	return strings.TrimRight(string(b), "\x00 ")
}

func tiffRationals(t []byte, bo binary.ByteOrder, count uint32, valOff int) []float64 {
	b := tiffValueBytes(t, bo, 5, count, valOff)
	if b == nil {
		return nil
	}
	out := make([]float64, 0, count)
	for i := 0; i+8 <= len(b); i += 8 {
		num := bo.Uint32(b[i:])
		den := bo.Uint32(b[i+4:])
		if den == 0 {
			out = append(out, 0)
			continue
		}
		out = append(out, float64(num)/float64(den))
	}
	return out
}

// ---- net_watch: own URLs / IoT endpoints + TLS expiry ----

// NetCheck is one health probe result.
type NetCheck struct {
	URL          string
	StatusCode   int
	LatencyMS    int64
	TLSExpiresIn int // days; -1 when no TLS or unknown
	Err          string
}

// NetWatchCheck probes one URL with a hard timeout. It only
// reports; alerting policy belongs to the caller/scheduler.
func NetWatchCheck(url string, timeout time.Duration) NetCheck {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	client := &http.Client{Timeout: timeout}
	start := time.Now()
	resp, err := client.Get(url)
	check := NetCheck{URL: url, TLSExpiresIn: -1, LatencyMS: time.Since(start).Milliseconds()}
	if err != nil {
		check.Err = err.Error()
		return check
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	check.StatusCode = resp.StatusCode
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		check.TLSExpiresIn = int(time.Until(resp.TLS.PeerCertificates[0].NotAfter).Hours() / 24)
	}
	return check
}

// ---- doctor: one deterministic health report ----

// DoctorCheck is one line of the doctor report.
type DoctorCheck struct {
	Name   string
	OK     bool
	Detail string
}

// DoctorReport checks, at 0 tokens: home dir presence/permissions,
// strategies/*.json validity, an optional field-config JSON
// (e.g. viaticos.json) validity, process RAM and clock. It never
// writes anything.
func DoctorReport(homeDir, strategiesDir, fieldConfigPath string) []DoctorCheck {
	var checks []DoctorCheck
	if info, err := os.Stat(homeDir); err != nil || !info.IsDir() {
		checks = append(checks, DoctorCheck{"home", false, "directorio no existe: " + homeDir})
	} else {
		checks = append(checks, DoctorCheck{"home", true, fmt.Sprintf("%s permisos %o", homeDir, info.Mode().Perm())})
	}
	if strategiesDir != "" {
		entries, err := os.ReadDir(strategiesDir)
		if err != nil {
			checks = append(checks, DoctorCheck{"strategies", false, err.Error()})
		} else {
			bad, total := 0, 0
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
					continue
				}
				total++
				raw, rerr := os.ReadFile(filepath.Join(strategiesDir, e.Name()))
				if rerr != nil || !json.Valid(raw) {
					bad++
				}
			}
			checks = append(checks, DoctorCheck{"strategies", bad == 0,
				fmt.Sprintf("%d archivos JSON, %d inválidos", total, bad)})
		}
	}
	if fieldConfigPath != "" {
		raw, err := os.ReadFile(fieldConfigPath)
		switch {
		case err != nil:
			checks = append(checks, DoctorCheck{"field-config", false, "no legible: " + filepath.Base(fieldConfigPath)})
		case !json.Valid(raw):
			checks = append(checks, DoctorCheck{"field-config", false, "JSON inválido: " + filepath.Base(fieldConfigPath)})
		default:
			checks = append(checks, DoctorCheck{"field-config", true, filepath.Base(fieldConfigPath) + " válido"})
		}
	}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	checks = append(checks, DoctorCheck{"ram-proceso", true,
		fmt.Sprintf("heap en uso %.1f MB, goroutines %d", float64(ms.HeapInuse)/(1<<20), runtime.NumGoroutine())})
	checks = append(checks, DoctorCheck{"reloj", true, time.Now().Format(time.RFC3339)})
	return checks
}
