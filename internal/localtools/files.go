package localtools

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

// ---------------------------------------------------------------------
// FileDedup
// ---------------------------------------------------------------------

// DupGroup is a set of files with identical content.
type DupGroup struct {
	Hash  string   // hex SHA-256 of the shared content
	Size  int64    // size of each file in bytes
	Paths []string // sorted, relative to the scanned root
}

// FileDedup walks root and groups non-empty regular files by
// SHA-256 content hash, returning only groups with two or more
// files, sorted by first path. Symlinks are never followed: a
// symlinked file or directory is skipped entirely, so nothing
// outside root is ever read through a link.
func FileDedup(root string) ([]DupGroup, error) {
	byHash := map[string]*DupGroup{}
	err := walkRegularFiles(root, func(rel, full string, info fs.FileInfo) error {
		if info.Size() == 0 {
			return nil
		}
		hash, err := hashFile(full)
		if err != nil {
			return err
		}
		group, ok := byHash[hash]
		if !ok {
			group = &DupGroup{Hash: hash, Size: info.Size()}
			byHash[hash] = group
		}
		group.Paths = append(group.Paths, rel)
		return nil
	})
	if err != nil {
		return nil, err
	}
	var groups []DupGroup
	for _, group := range byHash {
		if len(group.Paths) > 1 {
			sort.Strings(group.Paths)
			groups = append(groups, *group)
		}
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].Paths[0] < groups[j].Paths[0] })
	return groups, nil
}

// walkRegularFiles visits regular files under root without following
// any symlink. Paths passed to fn are slash-separated and relative
// to root; full is the filesystem path to open.
func walkRegularFiles(root string, fn func(rel, full string, info fs.FileInfo) error) error {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	info, err := os.Lstat(rootAbs)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("localtools: %s is not a directory", root)
	}
	return filepath.WalkDir(rootAbs, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil // never follow a symlinked file
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(rootAbs, path)
		if err != nil {
			return err
		}
		if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil // defensive: outside root
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		return fn(filepath.ToSlash(rel), path, fi)
	})
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// ---------------------------------------------------------------------
// DocAudit
// ---------------------------------------------------------------------

// DocIssue is one documentation problem. File is relative to the
// audited root, Line is 1-based.
type DocIssue struct {
	File   string
	Line   int
	Kind   string // "broken_link" or "malformed_doi"
	Target string
}

var (
	mdLinkRe = regexp.MustCompile(`\[[^\]]*\]\(\s*(<[^>]+>|[^\s)]+)(?:\s+"[^"]*")?\s*\)`)
	doiRe    = regexp.MustCompile(`(?i)(?:doi\s*:\s*|https?://(?:dx\.)?doi\.org/)(\S+)`)
	doiValid = regexp.MustCompile(`^10\.\d{4,9}/[^\s"'<>]+$`)
)

// DocAudit scans every .md file under root (symlinks not followed)
// and reports:
//
//   - broken_link: a relative Markdown link whose target file does
//     not exist. Absolute URLs, mailto: and pure #anchors are not
//     checked; a #fragment on a file link is stripped first.
//   - malformed_doi: a "doi:" or doi.org reference whose identifier
//     does not match 10.<4-9 digits>/<suffix>.
//
// Issues are sorted by file, then line.
func DocAudit(root string) ([]DocIssue, error) {
	var issues []DocIssue
	err := walkRegularFiles(root, func(rel, full string, info fs.FileInfo) error {
		if !strings.HasSuffix(strings.ToLower(rel), ".md") {
			return nil
		}
		data, err := os.ReadFile(full)
		if err != nil {
			return err
		}
		dir := filepath.Dir(full)
		for i, line := range strings.Split(string(data), "\n") {
			lineNo := i + 1
			for _, m := range mdLinkRe.FindAllStringSubmatch(line, -1) {
				target := strings.Trim(m[1], "<>")
				if isExternalOrAnchor(target) {
					continue
				}
				pathPart := target
				if j := strings.Index(pathPart, "#"); j >= 0 {
					pathPart = pathPart[:j]
				}
				if pathPart == "" {
					continue
				}
				if unescaped, err := url.PathUnescape(pathPart); err == nil {
					pathPart = unescaped
				}
				if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(pathPart))); err != nil {
					issues = append(issues, DocIssue{
						File: rel, Line: lineNo, Kind: "broken_link", Target: target,
					})
				}
			}
			for _, m := range doiRe.FindAllStringSubmatch(line, -1) {
				doi := strings.TrimRight(m[1], ".,;:)]}\"'")
				if !doiValid.MatchString(doi) {
					issues = append(issues, DocIssue{
						File: rel, Line: lineNo, Kind: "malformed_doi", Target: doi,
					})
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].File != issues[j].File {
			return issues[i].File < issues[j].File
		}
		return issues[i].Line < issues[j].Line
	})
	return issues, nil
}

func isExternalOrAnchor(target string) bool {
	lower := strings.ToLower(target)
	return strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "mailto:") ||
		strings.HasPrefix(lower, "tel:") ||
		strings.HasPrefix(target, "#") ||
		strings.HasPrefix(target, "//")
}

// ---------------------------------------------------------------------
// QuickCapture
// ---------------------------------------------------------------------

// MaxCaptureBytes caps a single quick capture so the inbox cannot
// grow unboundedly from one paste.
const MaxCaptureBytes = 100 * 1024

// QuickCapture writes one offline inbox note into dir (created with
// 0700 if needed) and returns the file path. The file name is
// "<yyyymmdd>-<hhmmss>-<tag>.md" with the tag sanitised to
// [a-z0-9-]; an empty or fully-invalid tag becomes "nota". Control
// characters other than newline and tab are stripped from text.
// The note file is written 0600 and never overwrites an existing
// capture: a numeric suffix is added on collision.
func QuickCapture(dir, tag, text string, now time.Time) (string, error) {
	if len(text) > MaxCaptureBytes {
		return "", fmt.Errorf("localtools: capture is %d bytes, limit is %d", len(text), MaxCaptureBytes)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	cleanTag := sanitizeTag(tag)
	cleanText := sanitizeCaptureText(text)
	base := fmt.Sprintf("%s-%s", now.Format("20060102-150405"), cleanTag)
	path := filepath.Join(dir, base+".md")
	for n := 2; ; n++ {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			if os.IsExist(err) {
				path = filepath.Join(dir, fmt.Sprintf("%s-%d.md", base, n))
				continue
			}
			return "", err
		}
		body := fmt.Sprintf("# %s\n\n- captured: %s\n\n%s\n",
			cleanTag, now.Format(time.RFC3339), strings.TrimRight(cleanText, "\n"))
		if _, err := f.WriteString(body); err != nil {
			f.Close()
			return "", err
		}
		if err := f.Close(); err != nil {
			return "", err
		}
		return path, nil
	}
}

func sanitizeTag(tag string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(tag)) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case r == '-' || r == '_' || unicode.IsSpace(r):
			if b.Len() > 0 && !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "nota"
	}
	if len(out) > 48 {
		out = strings.Trim(out[:48], "-")
	}
	return out
}

func sanitizeCaptureText(text string) string {
	var b strings.Builder
	for _, r := range text {
		if r == '\n' || r == '\t' || !unicode.IsControl(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ---------------------------------------------------------------------
// Snapshot / ChangedSince (polling file watch)
// ---------------------------------------------------------------------

// FileState is the observed state of one file in a Snapshot.
type FileState struct {
	Path    string // slash-separated, relative to Snapshot.Root
	Size    int64
	ModTime time.Time
	Hash    string // hex SHA-256
}

// Snapshot is a point-in-time view of a directory tree, for
// polling-based file watching without OS notification APIs.
type Snapshot struct {
	Root  string
	Files map[string]FileState
}

// TakeSnapshot hashes every regular file under root (symlinks are
// skipped, never followed).
func TakeSnapshot(root string) (Snapshot, error) {
	snap := Snapshot{Root: root, Files: map[string]FileState{}}
	err := walkRegularFiles(root, func(rel, full string, info fs.FileInfo) error {
		hash, err := hashFile(full)
		if err != nil {
			return err
		}
		snap.Files[rel] = FileState{
			Path: rel, Size: info.Size(), ModTime: info.ModTime(), Hash: hash,
		}
		return nil
	})
	if err != nil {
		return Snapshot{}, err
	}
	return snap, nil
}

// FileChange is one difference between two snapshots.
type FileChange struct {
	Path string
	Kind string // "added", "removed" or "modified"
}

// ChangedSince lists what changed between before and after: files
// added, removed, or modified (content hash differs; an mtime-only
// touch with identical content is not a change). Sorted by path.
func ChangedSince(before, after Snapshot) []FileChange {
	var changes []FileChange
	for path, now := range after.Files {
		old, ok := before.Files[path]
		switch {
		case !ok:
			changes = append(changes, FileChange{Path: path, Kind: "added"})
		case old.Hash != now.Hash || old.Size != now.Size:
			changes = append(changes, FileChange{Path: path, Kind: "modified"})
		}
	}
	for path := range before.Files {
		if _, ok := after.Files[path]; !ok {
			changes = append(changes, FileChange{Path: path, Kind: "removed"})
		}
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	return changes
}

// ---------------------------------------------------------------------
// AuditLog (append-only JSONL) and DryRunPlan
// ---------------------------------------------------------------------

// AuditEntry is one audit-log line.
type AuditEntry struct {
	Time   time.Time `json:"time"`
	Action string    `json:"action"`
	Detail string    `json:"detail,omitempty"`
}

// AppendAuditLog appends one JSON line to the audit log at path,
// creating it 0600 if needed. A zero Time is filled with the
// current time. The log is append-only: existing lines are never
// rewritten.
func AppendAuditLog(path string, entry AuditEntry) error {
	if strings.TrimSpace(entry.Action) == "" {
		return fmt.Errorf("localtools: audit entry needs an action")
	}
	if entry.Time.IsZero() {
		entry.Time = time.Now().UTC()
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		return err
	}
	return f.Sync()
}

// ReadAuditLog reads back every entry of an audit log written by
// AppendAuditLog. A missing file returns an empty slice, not an
// error, so first-run code stays simple.
func ReadAuditLog(path string) ([]AuditEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []AuditEntry{}, nil
		}
		return nil, err
	}
	defer f.Close()
	var entries []AuditEntry
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var entry AuditEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			return nil, fmt.Errorf("localtools: corrupt audit log line: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if entries == nil {
		entries = []AuditEntry{}
	}
	return entries, nil
}

// DryRunPlan turns a list of intended actions into a numbered,
// human-readable plan. It executes nothing: it only describes what
// would happen, so a caller can show the plan and ask before doing
// anything. Blank actions are dropped.
func DryRunPlan(actions []string) []string {
	var plan []string
	for _, action := range actions {
		action = strings.TrimSpace(action)
		if action == "" {
			continue
		}
		plan = append(plan, fmt.Sprintf("%d. [dry-run] would: %s", len(plan)+1, action))
	}
	return plan
}
