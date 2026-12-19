# 0001 - Static hosting and deterministic Python scheduler

**Decision.** Station = repo + GitHub Actions + Pages. Scheduler in Python (PyYAML, jsonschema) because it runs
only in CI/maintainer machines, not on user devices. The client library stays C/C++.

**Consequences.** Schedules are committed files (auditable, archived by git history). Published weeks are
immutable; `override: true` events are the only sanctioned mutation. A looping fallback schedule covers pipeline
failure. Catalog changes alter `catalog_version` and so the seed, but only for weeks not yet published.
