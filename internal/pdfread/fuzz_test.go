package pdfread

import "testing"

func FuzzPDFRead(f *testing.F) {
	f.Add([]byte("%PDF-1.4\n1 0 obj<<>>endobj\n%%EOF"))
	f.Add([]byte("no es un pdf"))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 {
			return
		}
		_, _ = InspectBytes(data)
		_, _ = OpenBytes(data)
	})
}
