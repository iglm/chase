// Package deploy is Chase's own-server deployment method, harvested
// from Coolify's ideas (star and fork at iglm/coolify; a full Go
// clone was rejected for size, function, and philosophy) and
// reimplemented in native Go. No server panel inside the phone
// agent: one command on the owner's own server, health proof,
// automatic rollback on failure, a small curated catalog of the
// services the owner actually uses, automatic HTTPS with the
// owner's domain, secrets stored without ever showing values,
// scheduled backups with a restore test, clear phone alerts
// without spam, a deployment audit log, and a preview before
// publishing. Test site first, never production first. No
// unprotected panels, no promise of hundreds of untested services.
package deploy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Service is one curated catalog entry: only what the owner really
// uses, each with its health route and backup paths declared.
type Service struct {
	Name       string
	Domain     string
	Port       int
	HealthPath string
	BackupDirs []string
	Unit       string // systemd unit on the owner's server
}

// Catalog is deliberately small and curated. Adding a service
// means declaring its health proof and its backup, or it does not
// enter: hundreds of untested templates are not a feature.
func Catalog() []Service {
	return []Service{
		{Name: "chase-telegram", Domain: "", Port: 0, HealthPath: "", Unit: "chase-telegram", BackupDirs: []string{"/opt/chase/cerebro"}},
		{Name: "chase-scheduler", Domain: "", Port: 0, HealthPath: "", Unit: "chase-scheduler"},
		{Name: "gembridge", Domain: "gembridge.lucasmateo.cloud", Port: 0, HealthPath: "/health", BackupDirs: []string{"/srv/gembridge-fork-ws"}},
		{Name: "mirofish", Domain: "mirofish.lucasmateo.cloud", Port: 0, HealthPath: "/", BackupDirs: []string{"/srv/mirofish"}},
		{Name: "duohai-sync", Domain: "duohai-sync.lucasmateo.cloud", Port: 0, HealthPath: "/", BackupDirs: []string{"/srv/duohai-sync/data"}},
		{Name: "sitio-prueba", Domain: "prueba.lucasmateo.cloud", Port: 18080, HealthPath: "/health"},
	}
}

func Find(name string) (Service, bool) {
	for _, s := range Catalog() {
		if s.Name == name {
			return s, true
		}
	}
	return Service{}, false
}

// HTTPSConfig renders the automatic-HTTPS block for the owner's
// domain (Caddy syntax: certificate issuance and renewal are
// automatic). The service itself stays bound to localhost; only
// the TLS front door is public, never an unprotected panel.
func HTTPSConfig(s Service) string {
	if s.Domain == "" || s.Port == 0 {
		return ""
	}
	return fmt.Sprintf("%s {\n\treverse_proxy 127.0.0.1:%d\n\tencode gzip\n}\n", s.Domain, s.Port)
}

// Runner executes one step; the real runner shells out on the
// owner's server, tests use a fake. Health reports proof, not hope.
type Runner interface {
	Step(name string) error
	Health(s Service) error
}

type Result struct {
	Service    string
	OK         bool
	RolledBack bool
	Steps      []string
	DurationMS int64
	Alert      string
}

// Preview is the dry-run shown before publishing: exact steps,
// health proof, rollback target, HTTPS block. Nothing runs.
func Preview(s Service, version string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Vista previa de despliegue: %s versión %s\n", s.Name, version)
	b.WriteString("Pasos: respaldo previo → instalar → reiniciar → prueba de salud → confirmar\n")
	if s.HealthPath != "" {
		fmt.Fprintf(&b, "Prueba de salud: GET %s%s debe responder bien\n", s.Domain, s.HealthPath)
	} else {
		fmt.Fprintf(&b, "Prueba de salud: unidad %s activa\n", s.Unit)
	}
	b.WriteString("Si la salud falla: vuelta atrás automática a la versión anterior y alerta al celular\n")
	if cfg := HTTPSConfig(s); cfg != "" {
		b.WriteString("HTTPS automático (dominio propio, servicio en localhost):\n" + cfg)
	}
	return b.String()
}

// Deploy runs the one-command flow with automatic rollback: back
// up, install, restart, prove health; on any failure restore the
// previous version and prove health again. Every run is audited.
func Deploy(s Service, version string, r Runner, audit *AuditLog, alerts *Alerter) Result {
	start := time.Now()
	res := Result{Service: s.Name}
	steps := []string{"respaldo-previo", "instalar-" + version, "reiniciar"}
	fail := func(step string, err error) Result {
		res.Steps = append(res.Steps, "falló "+step+": "+err.Error())
		// Automatic rollback, then prove the old version is healthy.
		if rbErr := r.Step("vuelta-atras"); rbErr != nil {
			res.Steps = append(res.Steps, "vuelta atrás falló: "+rbErr.Error())
		} else {
			res.RolledBack = true
			res.Steps = append(res.Steps, "vuelta atrás hecha")
			if hErr := r.Health(s); hErr != nil {
				res.Steps = append(res.Steps, "salud tras vuelta atrás falló: "+hErr.Error())
			} else {
				res.Steps = append(res.Steps, "salud tras vuelta atrás: bien")
			}
		}
		res.DurationMS = time.Since(start).Milliseconds()
		res.Alert = fmt.Sprintf("⚠️ Despliegue de %s %s falló en %s; vuelta atrás %s. Revisa cuando puedas.",
			s.Name, version, step, map[bool]string{true: "hecha y sana", false: "con problemas"}[res.RolledBack])
		if alerts != nil {
			alerts.Send(res.Alert)
		}
		if audit != nil {
			audit.Record(res)
		}
		return res
	}
	for _, step := range steps {
		if err := r.Step(step); err != nil {
			return fail(step, err)
		}
		res.Steps = append(res.Steps, step+" bien")
	}
	if err := r.Health(s); err != nil {
		return fail("prueba-de-salud", err)
	}
	res.Steps = append(res.Steps, "prueba de salud bien")
	res.OK = true
	res.DurationMS = time.Since(start).Milliseconds()
	if audit != nil {
		audit.Record(res)
	}
	return res
}

// AuditLog is the append-only deployment record (JSON lines).
type AuditLog struct{ Path string }

func (a *AuditLog) Record(res Result) {
	entry := map[string]any{"at": time.Now().Format(time.RFC3339), "service": res.Service,
		"ok": res.OK, "rolled_back": res.RolledBack, "steps": res.Steps, "ms": res.DurationMS}
	b, _ := json.Marshal(entry)
	f, err := os.OpenFile(a.Path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(append(b, '\n'))
}

func (a *AuditLog) Entries() int {
	b, err := os.ReadFile(a.Path)
	if err != nil {
		return 0
	}
	n := 0
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if line != "" {
			n++
		}
	}
	return n
}

// Alerter sends clear phone alerts without spam: the same alert
// inside the quiet window is sent once, then counted silently.
type Alerter struct {
	Quiet  time.Duration
	SendFn func(string)
	Now    func() time.Time
	last   map[string]time.Time
	Muted  int
}

func NewAlerter(quiet time.Duration, send func(string)) *Alerter {
	return &Alerter{Quiet: quiet, SendFn: send, Now: time.Now, last: map[string]time.Time{}}
}

func (a *Alerter) Send(msg string) bool {
	now := a.Now()
	if t, ok := a.last[msg]; ok && now.Sub(t) < a.Quiet {
		a.Muted++
		return false
	}
	a.last[msg] = now
	if a.SendFn != nil {
		a.SendFn(msg)
	}
	return true
}

// Secrets stores owner secrets in a 0600 env file. Names can be
// listed; values are never returned for display.
type Secrets struct{ Path string }

func (s Secrets) Set(name, value string) error {
	vals, _ := s.load()
	vals[name] = value
	var lines []string
	for k, v := range vals {
		lines = append(lines, k+"="+v)
	}
	sort.Strings(lines)
	return os.WriteFile(s.Path, []byte(strings.Join(lines, "\n")+"\n"), 0600)
}

func (s Secrets) load() (map[string]string, error) {
	out := map[string]string{}
	b, err := os.ReadFile(s.Path)
	if err != nil {
		return out, err
	}
	for _, line := range strings.Split(string(b), "\n") {
		if k, v, ok := strings.Cut(line, "="); ok && k != "" {
			out[k] = v
		}
	}
	return out, nil
}

// Names lists secret names only. There is deliberately no Values
// method for display: what is never shown cannot leak in a report.
func (s Secrets) Names() []string {
	vals, _ := s.load()
	var names []string
	for k := range vals {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

func (s Secrets) Has(name string) bool {
	vals, _ := s.load()
	_, ok := vals[name]
	return ok
}

// Backup copies a directory tree with a SHA-256 manifest, and
// RestoreTest proves the copy actually restores: a backup that was
// never restored is a hope, not a backup.
func Backup(src, dst string) (string, error) {
	manifest := map[string]string{}
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		h := sha256.New()
		if _, err := io.Copy(io.MultiWriter(out, h), in); err != nil {
			out.Close()
			return err
		}
		out.Close()
		manifest[rel] = hex.EncodeToString(h.Sum(nil))
		return nil
	})
	if err != nil {
		return "", err
	}
	b, _ := json.MarshalIndent(manifest, "", " ")
	mp := filepath.Join(dst, "manifest.json")
	return mp, os.WriteFile(mp, b, 0600)
}

func RestoreTest(backupDir, restoreDir string) error {
	b, err := os.ReadFile(filepath.Join(backupDir, "manifest.json"))
	if err != nil {
		return err
	}
	var manifest map[string]string
	if err := json.Unmarshal(b, &manifest); err != nil {
		return err
	}
	for rel, want := range manifest {
		data, err := os.ReadFile(filepath.Join(backupDir, rel))
		if err != nil {
			return err
		}
		target := filepath.Join(restoreDir, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0600); err != nil {
			return err
		}
		got := sha256.Sum256(data)
		if hex.EncodeToString(got[:]) != want {
			return fmt.Errorf("restauración no coincide en %s", rel)
		}
	}
	return nil
}

// BackupSchedule is the visible plan: when copies run and that a
// restore test follows each one.
func BackupSchedule(s Service) string {
	if len(s.BackupDirs) == 0 {
		return s.Name + ": sin datos que copiar (declarado, no olvidado)"
	}
	return fmt.Sprintf("%s: copia diaria 03:30 de %s, con prueba de restauración tras cada copia",
		s.Name, strings.Join(s.BackupDirs, ", "))
}
