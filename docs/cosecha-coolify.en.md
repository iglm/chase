# Coolify harvest: own-server deployment without a phone panel

Author: Lucas Mateo Tabares Franco · MIT License

[Español](cosecha-coolify.md) · [English](cosecha-coolify.en.md)

The Coolify star and fork are done at `iglm/coolify`. Porting the
full clone to Go was rejected for size, function, and philosophy:
Chase does not put a server panel inside the phone agent. The method
was harvested, in native Go (`internal/deploy`):

- One-command deployment on the owner's own server, with health
  proof and automatic rollback on failure: prior backup, install,
  restart, health test, confirm; if health fails, restore the
  previous version and prove health again.
- A small curated catalog of the services Lucas actually uses
  (chase-telegram, chase-scheduler, GemBridge, MiroFish, Duohai sync,
  and the test site). Each service declares its health proof and
  backup folders, or it does not enter. No promising hundreds of
  untested services.
- Automatic HTTPS with the owner's domain: the TLS front-door block
  is generated and the service stays on localhost; only the HTTPS
  door is public, never an unprotected panel.
- Secrets stored in a 0600 file without ever showing values: names
  can be listed, there is no way to display values.
- Scheduled backups with a restore test: per-file SHA-256 manifest
  and restoration verified against it. A backup never restored is a
  hope, not a backup.
- Clear phone alerts without spam: the same alert inside the quiet
  window is sent once, then counted silently.
- Deployment audit log in JSONL: time, service, result, rollback,
  steps, and duration.
- Preview before publishing: exact steps, health proof, rollback,
  and the HTTPS block, running nothing.

First measurable step, test site and never production first
(`internal/deploy/deploy_test.go`, green in CI): healthy test-site
deployment, then deliberately broken with health at 500; rollback
happened, post-rollback health proved good, exactly 1 alert arrived
and the repeat was muted; the audit recorded both deployments; the
backup restored and matched the manifest. Real HTTPS with a
certificate on the test domain waits until Lucas authorizes touching
test DNS and server; it is not promised as done without that test.
