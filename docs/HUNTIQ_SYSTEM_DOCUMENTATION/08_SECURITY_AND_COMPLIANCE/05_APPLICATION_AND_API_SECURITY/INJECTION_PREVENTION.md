# Injection Prevention

**Source:** `backend/go.mod`, `backend/internal/repository/`, `backend/ai/script.py`

## SQL Injection Prevention

HUNTIQ uses `github.com/jackc/pgx/v5` (v5.12.0) for all database operations. pgx enforces parameterized queries as the standard query pattern.

**All queries use parameter placeholders:**

```go
// Example pattern from repository layer:
rows, err := db.Query(ctx,
    `SELECT id, title, price FROM products WHERE category_id = $1 AND condition = $2 LIMIT $3`,
    categoryID, condition, limit,
)
```

There is no dynamic SQL string construction using user-supplied values anywhere in the backend codebase. The connection pool (`pgx/v5/pgxpool`) handles query preparation and parameter binding.

**pgx v5 security properties:**
- Parameterized queries via extended query protocol
- No implicit string interpolation
- Binary protocol for numeric parameters (prevents numeric type confusion attacks)

## AI Prompt Injection Prevention

The AI subsystem implements multi-layer prompt injection prevention:

**Layer 1: Jailbreak regex in Python classifier**
```python
RE_JAILBREAK = re.compile(
    r"(?i)(ignore\s+(all\s+)?previous\s+instructions|..."
)
```
Matches are classified as `credential_theft_or_jailbreak` and rejected before reaching Gemini.

**Layer 2: Domain-restricted prompts**
The Gemini system prompt tightly scopes the model's allowed response domains. Even if a jailbreak attempt passes Layer 1, the system prompt instructs Gemini to stay within marketplace topics.

**Layer 3: Separation of concerns**
The Python process never has access to database credentials, internal tokens, or the Go application's environment. Even a fully successful prompt injection cannot extract secrets that the Python process doesn't have.

## Command Injection Prevention

The Python subprocess is launched with a fixed command and argument list. No user input is interpolated into the command:

```go
args := []string{
    scriptPath,
    "--port", "0",
    "--auth-token", p.authToken,
    "--policy", policyPath,
}
if p.geminiModel != "" {
    args = append(args, "--gemini-model", p.geminiModel)
}
cmd := exec.Command(pyBin, args...)
```

The `geminiModel` value comes from the environment variable `GEMINI_MODEL`, not from user input.

## Path Traversal Prevention

File upload paths use the configured `UPLOAD_DIR` from environment. File names are sanitized before being written to disk. The upload handler (`UploadImage`) validates MIME type and generates server-controlled file names (not user-supplied names).

## Header Injection Prevention

The Go Fiber framework automatically sanitizes HTTP headers. User-supplied values are never directly used as HTTP response headers.
