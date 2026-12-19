//go:build !linux && !android && !windows && !darwin

package localmodel

// platformRAMGB is unknown on this platform; CHASE_RAM_GB can say.
func platformRAMGB() float64 { return 0 }
