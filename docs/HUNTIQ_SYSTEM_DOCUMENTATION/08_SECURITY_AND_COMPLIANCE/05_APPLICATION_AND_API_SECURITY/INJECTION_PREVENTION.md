# Injection Prevention

**Pillar:** 08 — Security and Compliance  
**Status:** PARTIALLY_IMPLEMENTED — parameterized database calls and narrow input checks exist; blanket prevention claims are unsupported.  
**Sources:** `backend/internal/repository/`, `backend/internal/ai/python_process.go`, `backend/internal/ai/service.go`, `backend/ai/script.py`

## SQL construction

Repositories use pgx query APIs and parameter placeholders for values. Some queries are assembled from code-controlled fragments and bound parameters. The source has not been audited to prove that every query is parameterized or that no unsafe dynamic SQL exists. Review each query construction path before making an application-wide security claim.

## AI prompt and process boundary

The Python AI code has a finite jailbreak phrase matcher and system-prompt guidance. It is not a general prompt-injection defense; see Pillar 07. Python's request handler returns generated text without a comprehensive output validator.

The supervisor launches Python with an argument list, so user text is not interpolated into a shell command. However, the child process inherits the Go process environment via `os.Environ()` and receives the internal token and, when configured, Gemini key. The Python AI code does not query PostgreSQL directly, but process isolation must not be described as absence of inherited environment secrets.

## Upload and response handling

The image upload handler uses server-generated filenames and local path containment checks. External image import applies destination IP checks and redirect validation. These safeguards are specific to those paths; they do not prove all inputs or outbound requests are protected.

No blanket claim about header injection or every route's input validation is made here. Consult the handler and repository for the endpoint under review.
