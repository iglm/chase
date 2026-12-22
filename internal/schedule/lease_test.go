package schedule

import (
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func leaseStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	return &Store{Path: filepath.Join(dir, "schedule.json"), LogPath: filepath.Join(dir, "schedule.log.jsonl"), Loc: time.UTC}
}

// Dos procesos (dos Store sobre el mismo archivo) reclaman a la
// vez: solo uno se lleva el job vencido, sin duplicado.
func TestClaimDueSinDuplicadoEntreProcesos(t *testing.T) {
	a := leaseStore(t)
	b := &Store{Path: a.Path, LogPath: a.LogPath, Loc: time.UTC}
	now := time.Now()
	job, err := a.Add("cada 1h", ActionStatus, "", now.Add(-2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	// Forzar vencido.
	if err := a.mutate(func(jobs []Job) ([]Job, error) {
		jobs[0].NextRun = now.Add(-time.Minute)
		return jobs, nil
	}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make([][]Job, 2)
	for i, s := range []*Store{a, b} {
		wg.Add(1)
		go func(i int, s *Store) {
			defer wg.Done()
			claimed, err := s.ClaimDue(now, time.Minute)
			if err != nil {
				t.Error(err)
			}
			results[i] = claimed
		}(i, s)
	}
	wg.Wait()
	total := len(results[0]) + len(results[1])
	if total != 1 {
		t.Fatalf("reclamados entre los dos = %d, esperado 1 (job %s)", total, job.ID)
	}
	// Lease vivo: nadie más reclama.
	again, err := b.ClaimDue(now, time.Minute)
	if err != nil || len(again) != 0 {
		t.Fatalf("segundo reclamo con lease vivo = %v, %v", again, err)
	}
	// Lease vencido (dueño murió): vuelve a ser reclamable.
	later, err := b.ClaimDue(now.Add(2*time.Minute), time.Minute)
	if err != nil || len(later) != 1 {
		t.Fatalf("reclamo tras vencer lease = %v, %v", later, err)
	}
	// El dueño viejo ya no puede marcar la corrida ni pisar al nuevo.
	owner := results[0]
	if len(owner) == 0 {
		owner = results[1]
	}
	applied, err := a.MarkRunClaimed(job.ID, owner[0].LeaseToken, now, "x", 0, 0, "viejo")
	if err != nil || applied {
		t.Fatalf("MarkRunClaimed del dueño vencido applied=%v err=%v", applied, err)
	}
	applied, err = b.MarkRunClaimed(job.ID, later[0].LeaseToken, now, "x", 0, 0, "nuevo")
	if err != nil || !applied {
		t.Fatalf("MarkRunClaimed del dueño actual applied=%v err=%v", applied, err)
	}
	// Tras marcar, el lease quedó limpio y NextRun avanzó.
	jobs, _ := a.List()
	if jobs[0].LeaseToken != "" || !jobs[0].NextRun.After(now) {
		t.Fatalf("job tras MarkRunClaimed = %+v", jobs[0])
	}
}

func TestRenewYReleaseLease(t *testing.T) {
	s := leaseStore(t)
	now := time.Now()
	if _, err := s.Add("cada 1h", ActionStatus, "", now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	_ = s.mutate(func(jobs []Job) ([]Job, error) { jobs[0].NextRun = now.Add(-time.Minute); return jobs, nil })
	claimed, err := s.ClaimDue(now, time.Minute)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("claim = %v %v", claimed, err)
	}
	ok, err := s.RenewLease(claimed[0].ID, "token-falso", now.Add(time.Hour))
	if err != nil || ok {
		t.Fatalf("renew con token falso ok=%v err=%v", ok, err)
	}
	ok, err = s.RenewLease(claimed[0].ID, claimed[0].LeaseToken, now.Add(time.Hour))
	if err != nil || !ok {
		t.Fatalf("renew ok=%v err=%v", ok, err)
	}
	if err := s.ReleaseLease(claimed[0].ID, claimed[0].LeaseToken); err != nil {
		t.Fatal(err)
	}
	again, err := s.ClaimDue(now, time.Minute)
	if err != nil || len(again) != 1 {
		t.Fatalf("claim tras release = %v %v", again, err)
	}
}
