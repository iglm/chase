//go:build !linux && !darwin

package offlineprep

// DiskFreeBytes: en plataformas sin Statfs en la stdlib el
// espacio se declara sin verificar en el manifiesto.
func DiskFreeBytes(path string) (int64, bool) { return 0, false }
