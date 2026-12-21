# Skills harvested from google/skills

Analysis of https://github.com/google/skills (Apache-2.0, commit
7a82f41, 243 SKILL.md files, mostly Google Cloud) and harvest for
Chase without cloud bloat. Only transferable patterns were adapted
into Chase format (Agent Skills compatible frontmatter plus ordinary
words trigger, Examples and Limits), each with Apache-2.0 attribution:
skill finder, official docs first, safe Google Cloud, identity and
least privilege, reliable architecture, data and analytics, service
deployment, land and satellite, and agents in Go. GKE, SecOps, Ads
and TPU skills were not harvested; they stay reachable through the
remote catalog on request. A selectable embedded index.json plus a
tested Go catalog package load only the chosen skill, and the local
core works with no cloud account at all.
