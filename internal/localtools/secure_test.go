package localtools

import (
	"bytes"
	"encoding/binary"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestVaultRoundTripAndWrongPassphrase(t *testing.T) {
	sealed, err := SealSecrets(map[string]string{"demo_key": "valor-demo"}, "frase-larga-demo")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, []byte("valor-demo")) {
		t.Fatal("secret visible in sealed vault")
	}
	open, err := OpenSecrets(sealed, "frase-larga-demo")
	if err != nil || open["demo_key"] != "valor-demo" {
		t.Fatalf("open = %v, %v", open, err)
	}
	if _, err := OpenSecrets(sealed, "frase-equivocada"); err == nil {
		t.Fatal("wrong passphrase accepted")
	}
	if _, err := SealSecrets(map[string]string{}, "corta"); err == nil {
		t.Fatal("short passphrase accepted")
	}
}

func TestEncryptedBackupRoundTrip(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "notas"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "notas", "demo.md"), []byte("Proyecto Demo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "respaldo.tar.gz.enc")
	files, err := EncryptedBackup(src, dst, "frase-larga-demo")
	if err != nil || files != 1 {
		t.Fatalf("backup files=%d err=%v", files, err)
	}
	raw, _ := os.ReadFile(dst)
	if bytes.Contains(raw, []byte("Proyecto Demo")) {
		t.Fatal("plaintext visible in encrypted backup")
	}
	out := filepath.Join(t.TempDir(), "restaurado")
	files, err = RestoreEncryptedBackup(dst, out, "frase-larga-demo")
	if err != nil || files != 1 {
		t.Fatalf("restore files=%d err=%v", files, err)
	}
	got, err := os.ReadFile(filepath.Join(out, "notas", "demo.md"))
	if err != nil || string(got) != "Proyecto Demo\n" {
		t.Fatalf("restored = %q, %v", got, err)
	}
	if _, err := RestoreEncryptedBackup(dst, out, "frase-equivocada"); err == nil {
		t.Fatal("restore with wrong passphrase accepted")
	}
}

// syntheticJPEGWithGPS builds a minimal JPEG whose EXIF declares
// 2026:01:02 03:04:05 at 4.5, -75.5 (fictional coordinates).
func syntheticJPEGWithGPS() []byte {
	bo := binary.LittleEndian
	tiff := &bytes.Buffer{}
	tiff.WriteString("II")
	_ = binary.Write(tiff, bo, uint16(42))
	_ = binary.Write(tiff, bo, uint32(8)) // IFD0 at 8
	// Layout: IFD0(8..38) exifIFD(38..56) gpsIFD(56..110)
	// datetime string at 110 (20 bytes), lat rationals 130, lon 154.
	entry := func(tag, typ uint16, count, value uint32) {
		_ = binary.Write(tiff, bo, tag)
		_ = binary.Write(tiff, bo, typ)
		_ = binary.Write(tiff, bo, count)
		_ = binary.Write(tiff, bo, value)
	}
	_ = binary.Write(tiff, bo, uint16(2)) // IFD0 entries
	entry(0x8769, 4, 1, 38)               // ExifIFD pointer
	entry(0x8825, 4, 1, 56)               // GPSIFD pointer
	_ = binary.Write(tiff, bo, uint32(0)) // next IFD
	_ = binary.Write(tiff, bo, uint16(1)) // ExifIFD entries
	entry(0x9003, 2, 20, 110)             // DateTimeOriginal
	_ = binary.Write(tiff, bo, uint32(0))
	_ = binary.Write(tiff, bo, uint16(4)) // GPSIFD entries
	entry(1, 2, 2, uint32('N'))           // lat ref inline
	entry(2, 5, 3, 130)                   // lat rationals
	entry(3, 2, 2, uint32('W'))           // lon ref inline
	entry(4, 5, 3, 154)                   // lon rationals
	_ = binary.Write(tiff, bo, uint32(0))
	tiff.WriteString("2026:01:02 03:04:05\x00") // 20 bytes -> ends 130
	rational := func(num, den uint32) {
		_ = binary.Write(tiff, bo, num)
		_ = binary.Write(tiff, bo, den)
	}
	rational(4, 1)
	rational(30, 1)
	rational(0, 1) // 4 + 30/60 = 4.5 -> ends 154
	rational(75, 1)
	rational(30, 1)
	rational(0, 1) // 75.5 W

	app1 := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	jpeg := &bytes.Buffer{}
	jpeg.Write([]byte{0xFF, 0xD8, 0xFF, 0xE1})
	_ = binary.Write(jpeg, binary.BigEndian, uint16(len(app1)+2))
	jpeg.Write(app1)
	jpeg.Write([]byte{0xFF, 0xD9})
	return jpeg.Bytes()
}

func TestPhotoGeoJPEG(t *testing.T) {
	path := filepath.Join(t.TempDir(), "foto-demo.jpg")
	if err := os.WriteFile(path, syntheticJPEGWithGPS(), 0o600); err != nil {
		t.Fatal(err)
	}
	meta, err := PhotoGeoJPEG(path)
	if err != nil {
		t.Fatal(err)
	}
	if !meta.HasGPS || math.Abs(meta.Latitude-4.5) > 1e-9 || math.Abs(meta.Longitude+75.5) > 1e-9 {
		t.Fatalf("meta = %+v", meta)
	}
	if meta.DateTimeOriginal != "2026:01:02 03:04:05" {
		t.Fatalf("datetime = %q", meta.DateTimeOriginal)
	}
	if _, err := PhotoGeoJPEG(filepath.Join(t.TempDir(), "no.jpg")); err == nil {
		t.Fatal("missing file accepted")
	}
}

func TestNetWatchAndDoctor(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	check := NetWatchCheck(srv.URL, 2*time.Second)
	if check.StatusCode != 200 || check.Err != "" {
		t.Fatalf("check = %+v", check)
	}
	home := t.TempDir()
	strategies := filepath.Join(home, "strategies")
	if err := os.MkdirAll(strategies, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(strategies, "demo.json"), []byte(`{"nombre":"Demo"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(strategies, "rota.json"), []byte(`{`), 0o600); err != nil {
		t.Fatal(err)
	}
	checks := DoctorReport(home, strategies, "")
	found := false
	for _, c := range checks {
		if c.Name == "strategies" {
			found = true
			if c.OK {
				t.Fatalf("doctor missed invalid strategy JSON: %+v", c)
			}
		}
	}
	if !found {
		t.Fatal("doctor report has no strategies check")
	}
}
