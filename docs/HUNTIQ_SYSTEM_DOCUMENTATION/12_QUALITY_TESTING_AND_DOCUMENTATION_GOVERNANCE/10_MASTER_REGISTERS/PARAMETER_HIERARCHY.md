# Parameter Hierarchy

**Source:** precedence model documented in `11_INFRASTRUCTURE_AND_OPERATIONS/04_DEPLOYMENT_ARCHITECTURE/ENVIRONMENT_CONFIGURATION.md`

## Hierarchy (Highest Authority First)

```
1. Process environment / .env            (validated fatally at startup)
2. platform_settings rows               (admin-managed runtime state)
3. AI policy file (policy.json)         (loaded by engine at subprocess boot)
4. Seed/master data files               (loccatdata taxonomy + locations)
5. Code constants                       (limiters, timeouts, context caps)
6. Database schema value domains         (ENUM/CHECK constraints as final gate)
```

## Resolution Semantics

| Level | Change Requires | Effective |
|-------|-----------------|-----------|
| Env vars | Process restart | Immediately at next boot |
| platform_settings | No restart | Immediate for readers of the setting (maintenance, payment mode, public settings) |
| policy.json | Go/engine restart | Next engine boot |
| Seed files | Re-run `cmd/seed` | On re-seed |
| Code constants | Rebuild + redeploy | With the new binary |
| Schema constraints | Migration + deploy | With the new schema |

## Boundary Rules

- A value that alters security posture (secrets, origins, SSL mode, geo-block) lives at level 1 by design; it must never be lowered into platform settings.
- Business-tunable runtime switches (maintenance, payment operating mode) live at level 2 so operations can act without redeploy; every change is captured by `settings_change_log`.
- AI governance values live at level 3 so model/policy adjustments ship as a versioned artifact with the code that interprets them.
- Rate limits and timeouts are code constants (level 5) by current design; promoting any of them to configuration is a deliberate change requiring register/history updates, not an incidental edit.
- Level 6 is not a configuration surface: it is the final validation backstop that rejects values invalid at every higher level.
