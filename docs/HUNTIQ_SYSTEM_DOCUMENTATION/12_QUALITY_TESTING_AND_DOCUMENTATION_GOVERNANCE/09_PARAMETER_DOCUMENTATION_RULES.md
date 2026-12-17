# Parameter Documentation Rules

**Source:** configuration register sources (`backend/internal/config/config.go`, `backend/ai/policy.json`, `backend/cmd/api/routes.go`, migrations, frontend build scripts)

## What Counts as a Parameter

| Parameter Class | Examples | Register Owner |
|-----------------|----------|----------------|
| Environment variables | `JWT_SECRET`, `DB_MAX_CONNS`, `GEMINI_MODEL`, `TELEBIRR_*`, `NIDP_*` | `10_MASTER_REGISTERS/CONFIGURATION_REGISTER.md` |
| Platform settings (DB) | maintenance flag, payment operating mode, public settings | Configuration register (DB-keyed section) |
| AI policy values | allowed domains/intents, language list, `max_history_turns`, model name | Policy section of the configuration register + master parameter register |
| Rate limits and windows | per-family limiter values incl. dev-mode relaxations | Master parameter register (rate-limit section) |
| Schema-level value domains | ENUM values, constraint bounds | `DATABASE_OBJECT_REGISTER.md` |
| Resource budgets | pool sizes, timeouts, upload caps, AI context caps | Master parameter register |
| Frontend build/CLI parameters | npm scripts, dev/prod host binding | Master parameter register (frontend section) |

## Documentation Rules

1. **Name exactly as code names it.** Parameter keys must match the identifier in source (env var spelling, policy JSON key, limiter field), never a paraphrase.
2. **Record the default and the source file.** Every parameter entry carries its default value and the file/line origin that defines it.
3. **State the consumer and effect.** Each entry names what reads the parameter and what behavior changes with it.
4. **Flag fail-secure semantics.** Parameters whose absence disables a subsystem (Telebirr credentials, `REDIS_ADDR`, `GEMINI_API_KEY`) are marked fail-closed.
5. **Separate validated vs. optional.** Required-at-startup parameters are listed separately from optional ones with defaults.
6. **Record drift explicitly.** Where two sources disagree (e.g., Gemini model default in `config.go` vs. `policy.json`), both values are recorded with the drift note rather than silently choosing one.
7. **Version the changes.** Any parameter addition/removal/default change appends an entry to `14_PARAMETER_CHANGE_HISTORY.md` referencing the introducing commit.
8. **No hidden knobs.** If a value alters runtime behavior and lives outside code constants, it must appear in a register; code-constant behavior limits (e.g., limiter ceilings) are documented as code-defined parameters with their file origin.

## Prohibited Practices

- Documenting a parameter without a source citation.
- Marking a parameter "configurable" when it is only a code constant (and vice versa).
- Omitting development-mode variants (dev limiter relaxation, dev endpoints) from limit documentation.
