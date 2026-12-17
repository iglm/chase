//go:build !linux && !windows && !darwin

package localmodel

// detectRAMGB has no stdlib route on this OS yet; RAM stays unknown
// (CHASE_RAM_GB override still works) instead of guessing.
func detectRAMGB() float64 { return 0 }
