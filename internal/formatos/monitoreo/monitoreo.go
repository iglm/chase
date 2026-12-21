// Package monitoreo lee el estado del sistema desde /proc (capacidad 120,
// subconjunto psutil para Linux/Termux): memoria, CPU, carga, uptime,
// procesos, red y disco. La raíz es configurable para pruebas con fixtures.
package monitoreo

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Memory es /proc/meminfo en bytes.
type Memory struct {
	Total, Available, Free, Buffers, Cached, SwapTotal, SwapFree uint64
}

// UsedPercent es el porcentaje usado (total-disponible)/total.
func (m Memory) UsedPercent() float64 {
	if m.Total == 0 {
		return 0
	}
	return float64(m.Total-m.Available) / float64(m.Total) * 100
}

// CPUTime son los contadores de /proc/stat (jiffies).
type CPUTime struct {
	User, Nice, System, Idle, IOWait, IRQ, SoftIRQ, Steal uint64
}

func (c CPUTime) total() uint64 {
	return c.User + c.Nice + c.System + c.Idle + c.IOWait + c.IRQ + c.SoftIRQ + c.Steal
}
func (c CPUTime) busy() uint64 { return c.total() - c.Idle - c.IOWait }

// PercentBetween calcula % de CPU ocupada entre dos lecturas (psutil cpu_percent).
func PercentBetween(before, after CPUTime) float64 {
	dt := after.total() - before.total()
	if dt == 0 {
		return 0
	}
	return float64(after.busy()-before.busy()) / float64(dt) * 100
}

// Load es la carga media 1/5/15.
type Load struct{ One, Five, Fifteen float64 }

// Process es un proceso de /proc/<pid>/stat+status.
type Process struct {
	PID       int
	Name      string
	State     byte
	PPID      int
	UTime     uint64 // jiffies
	STime     uint64
	RSSBytes  uint64
	Threads   int
	StartTime uint64
}

// NetIO son contadores por interfaz de /proc/net/dev.
type NetIO struct {
	Name                     string
	BytesRecv, BytesSent     uint64
	PacketsRecv, PacketsSent uint64
}

// Snapshot agrupa una lectura completa.
type Snapshot struct {
	Memory    Memory
	CPU       CPUTime
	CPUs      []CPUTime
	Load      Load
	Uptime    time.Duration
	BootTime  time.Time
	Processes []Process
	Net       []NetIO
}

// Reader lee desde una raíz /proc ("/proc" en producción).
type Reader struct{ Root string }

// New crea un lector sobre /proc real.
func New() *Reader { return &Reader{Root: "/proc"} }

func (r *Reader) read(name string) (string, error) {
	b, err := os.ReadFile(filepath.Join(r.Root, name))
	return string(b), err
}

// Memory parsea meminfo.
func (r *Reader) Memory() (Memory, error) {
	text, err := r.read("meminfo")
	if err != nil {
		return Memory{}, err
	}
	return ParseMeminfo(text)
}

// ParseMeminfo parsea el contenido de /proc/meminfo.
func ParseMeminfo(text string) (Memory, error) {
	var m Memory
	fields := map[string]*uint64{
		"MemTotal": &m.Total, "MemAvailable": &m.Available, "MemFree": &m.Free,
		"Buffers": &m.Buffers, "Cached": &m.Cached,
		"SwapTotal": &m.SwapTotal, "SwapFree": &m.SwapFree,
	}
	for _, line := range strings.Split(text, "\n") {
		name, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		ptr, wanted := fields[strings.TrimSpace(name)]
		if !wanted {
			continue
		}
		parts := strings.Fields(rest)
		if len(parts) == 0 {
			continue
		}
		n, err := strconv.ParseUint(parts[0], 10, 64)
		if err != nil {
			return m, fmt.Errorf("meminfo %s: %w", name, err)
		}
		if len(parts) > 1 && parts[1] == "kB" {
			n *= 1024
		}
		*ptr = n
	}
	if m.Available == 0 {
		m.Available = m.Free + m.Buffers + m.Cached
	}
	return m, nil
}

// CPU parsea /proc/stat: total, por núcleo y hora de arranque.
func (r *Reader) CPU() (CPUTime, []CPUTime, time.Time, error) {
	text, err := r.read("stat")
	if err != nil {
		return CPUTime{}, nil, time.Time{}, err
	}
	return ParseStat(text)
}

// ParseStat parsea el contenido de /proc/stat.
func ParseStat(text string) (CPUTime, []CPUTime, time.Time, error) {
	var total CPUTime
	var cpus []CPUTime
	var boot time.Time
	parseCPU := func(parts []string) (CPUTime, error) {
		var c CPUTime
		dst := []*uint64{&c.User, &c.Nice, &c.System, &c.Idle, &c.IOWait, &c.IRQ, &c.SoftIRQ, &c.Steal}
		for i, ptr := range dst {
			if i+1 < len(parts) {
				n, err := strconv.ParseUint(parts[i+1], 10, 64)
				if err != nil {
					return c, err
				}
				*ptr = n
			}
		}
		return c, nil
	}
	for _, line := range strings.Split(text, "\n") {
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		switch {
		case parts[0] == "cpu":
			c, err := parseCPU(parts)
			if err != nil {
				return total, nil, boot, err
			}
			total = c
		case strings.HasPrefix(parts[0], "cpu"):
			c, err := parseCPU(parts)
			if err != nil {
				return total, nil, boot, err
			}
			cpus = append(cpus, c)
		case parts[0] == "btime" && len(parts) > 1:
			sec, err := strconv.ParseInt(parts[1], 10, 64)
			if err == nil {
				boot = time.Unix(sec, 0)
			}
		}
	}
	return total, cpus, boot, nil
}

// LoadAvg parsea /proc/loadavg.
func (r *Reader) LoadAvg() (Load, error) {
	text, err := r.read("loadavg")
	if err != nil {
		return Load{}, err
	}
	parts := strings.Fields(text)
	if len(parts) < 3 {
		return Load{}, fmt.Errorf("loadavg incompleto")
	}
	var l Load
	dst := []*float64{&l.One, &l.Five, &l.Fifteen}
	for i, ptr := range dst {
		f, err := strconv.ParseFloat(parts[i], 64)
		if err != nil {
			return l, err
		}
		*ptr = f
	}
	return l, nil
}

// Uptime parsea /proc/uptime.
func (r *Reader) Uptime() (time.Duration, error) {
	text, err := r.read("uptime")
	if err != nil {
		return 0, err
	}
	parts := strings.Fields(text)
	if len(parts) == 0 {
		return 0, fmt.Errorf("uptime vacío")
	}
	sec, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return 0, err
	}
	return time.Duration(sec * float64(time.Second)), nil
}

// Processes lista los procesos numéricos de la raíz.
func (r *Reader) Processes() ([]Process, error) {
	entries, err := os.ReadDir(r.Root)
	if err != nil {
		return nil, err
	}
	var out []Process
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		p, err := r.Process(pid)
		if err != nil {
			continue // proceso que murió entre el listado y la lectura
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PID < out[j].PID })
	return out, nil
}

// Process lee /proc/<pid>/stat (y VmRSS de status si existe).
func (r *Reader) Process(pid int) (Process, error) {
	text, err := r.read(filepath.Join(strconv.Itoa(pid), "stat"))
	if err != nil {
		return Process{}, err
	}
	p, err := ParseProcessStat(text)
	if err != nil {
		return p, err
	}
	if status, err := r.read(filepath.Join(strconv.Itoa(pid), "status")); err == nil {
		for _, line := range strings.Split(status, "\n") {
			if strings.HasPrefix(line, "VmRSS:") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					if n, err := strconv.ParseUint(parts[1], 10, 64); err == nil {
						p.RSSBytes = n * 1024
					}
				}
			}
		}
	}
	return p, nil
}

// ParseProcessStat parsea una línea de /proc/<pid>/stat. El nombre entre
// paréntesis puede contener espacios y paréntesis.
func ParseProcessStat(text string) (Process, error) {
	var p Process
	open := strings.Index(text, "(")
	closeIdx := strings.LastIndex(text, ")")
	if open < 0 || closeIdx < open {
		return p, fmt.Errorf("stat de proceso mal formado")
	}
	pid, err := strconv.Atoi(strings.TrimSpace(text[:open]))
	if err != nil {
		return p, err
	}
	p.PID = pid
	p.Name = text[open+1 : closeIdx]
	rest := strings.Fields(text[closeIdx+1:])
	// rest[0]=state(3) rest[1]=ppid(4) ... rest[11]=utime(14) rest[12]=stime(15)
	// rest[17]=num_threads(20) rest[19]=starttime(22) rest[21]=rss páginas(24)
	if len(rest) < 22 {
		return p, fmt.Errorf("stat de proceso incompleto")
	}
	p.State = rest[0][0]
	p.PPID, _ = strconv.Atoi(rest[1])
	p.UTime, _ = strconv.ParseUint(rest[11], 10, 64)
	p.STime, _ = strconv.ParseUint(rest[12], 10, 64)
	p.Threads, _ = strconv.Atoi(rest[17])
	p.StartTime, _ = strconv.ParseUint(rest[19], 10, 64)
	if rssPages, err := strconv.ParseInt(rest[21], 10, 64); err == nil && rssPages > 0 {
		p.RSSBytes = uint64(rssPages) * uint64(os.Getpagesize())
	}
	return p, nil
}

// NetDev parsea /proc/net/dev.
func (r *Reader) NetDev() ([]NetIO, error) {
	text, err := r.read(filepath.Join("net", "dev"))
	if err != nil {
		return nil, err
	}
	return ParseNetDev(text)
}

// ParseNetDev parsea el contenido de /proc/net/dev.
func ParseNetDev(text string) ([]NetIO, error) {
	var out []NetIO
	for _, line := range strings.Split(text, "\n") {
		name, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		parts := strings.Fields(rest)
		if len(parts) < 16 {
			continue
		}
		num := func(i int) uint64 {
			n, _ := strconv.ParseUint(parts[i], 10, 64)
			return n
		}
		out = append(out, NetIO{
			Name:      strings.TrimSpace(name),
			BytesRecv: num(0), PacketsRecv: num(1),
			BytesSent: num(8), PacketsSent: num(9),
		})
	}
	return out, nil
}

// Snapshot toma la lectura completa; los fallos parciales se toleran
// salvo memoria/CPU.
func (r *Reader) Snapshot() (Snapshot, error) {
	var s Snapshot
	var err error
	if s.Memory, err = r.Memory(); err != nil {
		return s, err
	}
	if s.CPU, s.CPUs, s.BootTime, err = r.CPU(); err != nil {
		return s, err
	}
	s.Load, _ = r.LoadAvg()
	s.Uptime, _ = r.Uptime()
	s.Processes, _ = r.Processes()
	s.Net, _ = r.NetDev()
	return s, nil
}

// CPUPercent mide el uso durante el intervalo indicado (bloqueante).
func (r *Reader) CPUPercent(interval time.Duration) (float64, error) {
	before, _, _, err := r.CPU()
	if err != nil {
		return 0, err
	}
	time.Sleep(interval)
	after, _, _, err := r.CPU()
	if err != nil {
		return 0, err
	}
	return PercentBetween(before, after), nil
}
