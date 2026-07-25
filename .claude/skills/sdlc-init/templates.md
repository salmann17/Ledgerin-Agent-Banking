# Template File

## docs/sdlc.config.yml
```yaml
mode: manual            # manual = user trigger tiap fase; auto = rantai jalan sendiri
stack:
  backend: auto         # auto | laravel | node | fastapi | go | ...
  frontend: auto        # auto | react | vue | blade | ...
  database: postgresql  # postgresql | mysql
fe_language: id          # bahasa teks UI ke end-user: id | en
report_language: id      # bahasa laporan revisi & memory: id | en
docs_path: docs/
```

## memory/state_v1.md
```markdown
# SDLC State (v1)

current_phase: pm
mode: manual

| fase | status  | catatan |
|------|---------|---------|
| pm   | pending | |
| db   | pending | |
| be   | pending | |
| fe   | pending | |
| qa   | pending | |

## Revisi terbuka
(none)
```

## memory/conventions_v1.md
Salin apa adanya dari `_shared/conventions.md`.
