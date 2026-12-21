package skills

// Plasmid restriction for transferred skills (bacterial design,
// M-258): a skill folder that arrives with a plasmid.json manifest
// is horizontal gene transfer, and the host cuts foreign DNA that
// is not properly marked. The manifest must declare name+version,
// the SHA-256 of the SKILL.md payload, and only capabilities on
// the host allowlist; anything else is rejected whole and declared
// in the load report, never silently loaded. Skills without a
// manifest are the owner's own local folders (legacy): they load
// as before and are counted as local, not as accepted plasmids.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	"github.com/iglm/chase/internal/microbe"
)

// HostCapabilities is what this host allows a transferred skill to
// ask for. Deliberately read/advise-shaped: a plasmid never gains
// shell, sending, paying or secret access by declaring it.
var HostCapabilities = map[string]bool{
	"read-files": true, "charts": true, "fieldwork": true,
	"notes": true, "documents": true, "web-read": true,
	"calculations": true, "memory-read": true,
}

// LoadReport declares what plasmid restriction did at load time,
// so «estado bacteriano» answers with real numbers.
type LoadReport struct {
	Local    int      // folders without manifest (owner's own)
	Accepted []string // plasmid names that passed restriction
	Rejected []string // "name: reason" cut by restriction
}

// LoadWithReport is Load plus the plasmid restriction report.
func LoadWithReport(cerebro string) ([]Skill, LoadReport) {
	var rep LoadReport
	entries, err := os.ReadDir(filepath.Join(cerebro, "skills"))
	if err != nil {
		return nil, rep
	}
	var out []Skill
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(cerebro, "skills", e.Name())
		path := filepath.Join(dir, "SKILL.md")
		b, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		manifestPath := filepath.Join(dir, "plasmid.json")
		mb, merr := os.ReadFile(manifestPath)
		if merr != nil {
			rep.Local++
			out = append(out, ParseIndex(string(b), e.Name(), path))
			continue
		}
		var p microbe.Plasmid
		if err := json.Unmarshal(mb, &p); err != nil {
			rep.Rejected = append(rep.Rejected, e.Name()+": manifiesto ilegible")
			continue
		}
		if err := microbe.AcceptPlasmid(p, b, HostCapabilities); err != nil {
			rep.Rejected = append(rep.Rejected, e.Name()+": "+err.Error())
			continue
		}
		rep.Accepted = append(rep.Accepted, p.Name+" "+p.Version)
		out = append(out, ParseIndex(string(b), e.Name(), path))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	sort.Strings(rep.Accepted)
	sort.Strings(rep.Rejected)
	return out, rep
}
