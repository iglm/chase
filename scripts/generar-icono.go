//go:build ignore

// Genera los iconos de Chase desde la foto oficial real de
// Chase (el Shih Tzu de Lucas Mateo Tabares Franco,
// docs/assets/chase-oficial.jpg, foto de 2025-06-15), sin
// huellita dibujada ni imagen generada:
//
//	assets/icon/chase.ico   (Windows, multi-tamaño PNG)
//	assets/icon/chase.png   (512x512 circular)
//	cmd/chase/resource_windows_amd64.syso (recurso .rsrc que el
//	  enlazador de Go incrusta solo en chase.exe)
//	android/app/src/main/res/drawable-nodpi/ic_launcher_foreground.png
//	  (icono adaptativo Android, foto en la zona segura)
//
// Solo biblioteca estándar de Go, sin dependencias ni red:
//
//	go run scripts/generar-icono.go
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// resize box-averages src into size x size (src is square).
func resize(src image.Image, size int) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		y0 := b.Min.Y + y*b.Dy()/size
		y1 := b.Min.Y + (y+1)*b.Dy()/size
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < size; x++ {
			x0 := b.Min.X + x*b.Dx()/size
			x1 := b.Min.X + (x+1)*b.Dx()/size
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var r, g, bl, n int
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					cr, cg, cb, _ := src.At(sx, sy).RGBA()
					r += int(cr >> 8)
					g += int(cg >> 8)
					bl += int(cb >> 8)
					n++
				}
			}
			out.SetRGBA(x, y, color.RGBA{uint8(r / n), uint8(g / n), uint8(bl / n), 0xFF})
		}
	}
	return out
}

// mask applies an alpha shape with 4x4 supersampling:
// "circle" or "rounded" (rounded square, radius 22%).
func mask(img *image.RGBA, shape string) *image.RGBA {
	size := img.Bounds().Dx()
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	const ss = 4
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var inside int
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					fx := (float64(x) + (float64(sx)+0.5)/ss) / float64(size)
					fy := (float64(y) + (float64(sy)+0.5)/ss) / float64(size)
					ok := false
					if shape == "circle" {
						dx, dy := fx-0.5, fy-0.5
						ok = dx*dx+dy*dy <= 0.25
					} else {
						const m, r = 0.01, 0.22
						cx := math.Abs(fx-0.5) - (0.5 - m - r)
						cy := math.Abs(fy-0.5) - (0.5 - m - r)
						d := math.Hypot(math.Max(cx, 0), math.Max(cy, 0)) +
							math.Min(math.Max(cx, cy), 0) - r
						ok = d <= 0
					}
					if ok {
						inside++
					}
				}
			}
			if inside == 0 {
				continue
			}
			c := img.RGBAAt(x, y)
			c.A = uint8(inside * 255 / (ss * ss))
			out.SetRGBA(x, y, c)
		}
	}
	return out
}

func pngBytes(img image.Image) []byte {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// ico arma un .ico multi-tamaño con entradas PNG (Windows Vista+).
func ico(src image.Image, sizes []int) ([]byte, [][]byte) {
	imgs := make([][]byte, len(sizes))
	for i, s := range sizes {
		imgs[i] = pngBytes(mask(resize(src, s), "rounded"))
	}
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, []uint16{0, 1, uint16(len(sizes))})
	offset := 6 + 16*len(sizes)
	for i, s := range sizes {
		dim := byte(s)
		if s >= 256 {
			dim = 0
		}
		buf.Write([]byte{dim, dim, 0, 0})
		binary.Write(&buf, binary.LittleEndian, []uint16{1, 32})
		binary.Write(&buf, binary.LittleEndian, uint32(len(imgs[i])))
		binary.Write(&buf, binary.LittleEndian, uint32(offset))
		offset += len(imgs[i])
	}
	for _, im := range imgs {
		buf.Write(im)
	}
	return buf.Bytes(), imgs
}

// syso builds the amd64 COFF object with a .rsrc section holding
// the RT_ICON images and the RT_GROUP_ICON directory, the same
// layout the Go linker expects from resource_windows_amd64.syso.
// Pure stdlib: no external rsrc tool needed.
func syso(sizes []int, imgs [][]byte) []byte {
	// Group icon data: ICONDIR + 14-byte entries with icon ids.
	var group bytes.Buffer
	binary.Write(&group, binary.LittleEndian, []uint16{0, 1, uint16(len(sizes))})
	for i, s := range sizes {
		dim := byte(s)
		if s >= 256 {
			dim = 0
		}
		group.Write([]byte{dim, dim, 0, 0})
		binary.Write(&group, binary.LittleEndian, []uint16{1, 32})
		binary.Write(&group, binary.LittleEndian, uint32(len(imgs[i])))
		binary.Write(&group, binary.LittleEndian, uint16(i+2)) // icon id
	}
	blobs := append(append([][]byte{}, imgs...), group.Bytes())
	n := len(blobs)

	// .rsrc layout: root dir (2 entries: RT_ICON=3, RT_GROUP=14),
	// icon dir (n-1 entries), group dir (1), language dirs,
	// data entries, then blobs aligned to 8 bytes.
	const dirSize = 16
	rootOff := 0
	iconDirOff := rootOff + dirSize + 2*8
	groupDirOff := iconDirOff + dirSize + (n-1)*8
	langOff := groupDirOff + dirSize + 8
	dataEntryOff := langOff + n*(dirSize+8)
	blobOff := dataEntryOff + n*16
	offsets := make([]int, n)
	cur := blobOff
	for i, blob := range blobs {
		if cur%8 != 0 {
			cur += 8 - cur%8
		}
		offsets[i] = cur
		cur += len(blob)
	}
	section := make([]byte, cur)
	put16 := func(off int, v uint16) { binary.LittleEndian.PutUint16(section[off:], v) }
	put32 := func(off int, v uint32) { binary.LittleEndian.PutUint32(section[off:], v) }
	dir := func(off, entries int) { put16(off+14, uint16(entries)) }
	entry := func(off int, name, target uint32) {
		put32(off, name)
		put32(off+4, target)
	}
	dir(rootOff, 2)
	entry(rootOff+16, 3, 0x80000000|uint32(iconDirOff))
	entry(rootOff+24, 14, 0x80000000|uint32(groupDirOff))
	dir(iconDirOff, n-1)
	for i := 0; i < n-1; i++ {
		entry(iconDirOff+16+i*8, uint32(i+2), 0x80000000|uint32(langOff+i*(dirSize+8)))
	}
	dir(groupDirOff, 1)
	entry(groupDirOff+16, 1, 0x80000000|uint32(langOff+(n-1)*(dirSize+8)))
	for i := 0; i < n; i++ {
		lo := langOff + i*(dirSize+8)
		dir(lo, 1)
		entry(lo+16, 1033, uint32(dataEntryOff+i*16))
		de := dataEntryOff + i*16
		put32(de, uint32(offsets[i])) // RVA, relocated by linker
		put32(de+4, uint32(len(blobs[i])))
		copy(section[offsets[i]:], blobs[i])
	}

	// COFF header + one section + relocations + symbol table.
	var out bytes.Buffer
	binary.Write(&out, binary.LittleEndian, uint16(0x8664)) // amd64
	binary.Write(&out, binary.LittleEndian, uint16(1))      // sections
	binary.Write(&out, binary.LittleEndian, uint32(0))      // timestamp
	symOff := 20 + 40 + len(section) + n*10
	binary.Write(&out, binary.LittleEndian, uint32(symOff))
	binary.Write(&out, binary.LittleEndian, uint32(1)) // symbols
	binary.Write(&out, binary.LittleEndian, uint16(0)) // optional header
	binary.Write(&out, binary.LittleEndian, uint16(0x0104))
	name := [8]byte{'.', 'r', 's', 'r', 'c'}
	out.Write(name[:])
	binary.Write(&out, binary.LittleEndian, uint32(0)) // virtual size
	binary.Write(&out, binary.LittleEndian, uint32(0)) // virtual addr
	binary.Write(&out, binary.LittleEndian, uint32(len(section)))
	binary.Write(&out, binary.LittleEndian, uint32(20+40)) // raw ptr
	binary.Write(&out, binary.LittleEndian, uint32(20+40+len(section)))
	binary.Write(&out, binary.LittleEndian, uint32(0)) // line ptr
	binary.Write(&out, binary.LittleEndian, uint16(n)) // relocations
	binary.Write(&out, binary.LittleEndian, uint16(0))
	binary.Write(&out, binary.LittleEndian, uint32(0x40000040))
	out.Write(section)
	for i := 0; i < n; i++ {
		binary.Write(&out, binary.LittleEndian, uint32(dataEntryOff+i*16))
		binary.Write(&out, binary.LittleEndian, uint32(0)) // symbol 0
		binary.Write(&out, binary.LittleEndian, uint16(3)) // ADDR32NB
	}
	out.Write(name[:])
	binary.Write(&out, binary.LittleEndian, uint32(0))
	binary.Write(&out, binary.LittleEndian, int16(1)) // section 1
	binary.Write(&out, binary.LittleEndian, uint16(0))
	out.WriteByte(3)                                   // storage class static
	out.WriteByte(0)                                   // aux symbols
	binary.Write(&out, binary.LittleEndian, uint32(4)) // string table size
	return out.Bytes()
}

func write(path string, data []byte) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		panic(err)
	}
	fmt.Printf("%s %d bytes\n", path, len(data))
}

func main() {
	f, err := os.Open(filepath.Join("docs", "assets", "chase-oficial.jpg"))
	if err != nil {
		panic(err)
	}
	src, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		panic(err)
	}
	sizes := []int{16, 20, 24, 32, 40, 48, 64, 128, 256}
	icoData, imgs := ico(src, sizes)
	write(filepath.Join("assets", "icon", "chase.ico"), icoData)
	write(filepath.Join("assets", "icon", "chase.png"),
		pngBytes(mask(resize(src, 512), "circle")))
	write(filepath.Join("cmd", "chase", "resource_windows_amd64.syso"),
		syso(sizes, imgs))
	// Android adaptive foreground: 432 canvas, photo circle in
	// the safe zone so launcher masks never crop Chase's face.
	fg := image.NewRGBA(image.Rect(0, 0, 432, 432))
	circle := mask(resize(src, 300), "circle")
	for y := 0; y < 300; y++ {
		for x := 0; x < 300; x++ {
			fg.SetRGBA(66+x, 66+y, circle.RGBAAt(x, y))
		}
	}
	write(filepath.Join("android", "app", "src", "main", "res",
		"drawable-nodpi", "ic_launcher_foreground.png"), pngBytes(fg))
}
