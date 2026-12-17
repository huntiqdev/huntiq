# Database Access Security

**Source:** `backend/internal/config/config.go`, `backend/internal/database/db.go`, `backend/go.mod`

## Connection Security

**Driver:** `github.com/jackc/pgx/v5` v5.12.0 with `pgxpool` connection pooling.

**SSL Mode:** Configured via `DB_SSLMODE` environment variable, defaulting to `disable`. For production, this should be set to `require` or `verify-full` with a CA certificate.

```go
DBSSLMode: getEnv("DB_SSLMODE", "disable"),
```

**Connection String Construction:**
```go
func (c *Config) DSN() string {
    if url := os.Getenv("DATABASE_URL"); url != "" {
        return url  // Platform-provided connection string (Render, Nhost, etc.)
    }
    return fmt.Sprintf(
        "host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
        c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
    )
}
```

## Connection Pool Configuration

| Parameter | Config Var | Default |
|-----------|-----------|---------|
| Max connections | `DB_MAX_CONNS` | 25 |
| Min connections | `DB_MIN_CONNS` | 5 |

The pool maintains between 5 and 25 connections. This prevents connection exhaustion on high load while keeping minimum connections ready.

## Application-Level Access Control

The application uses a single PostgreSQL user (`DB_USER`) for all operations. There is no row-level security (RLS) or separate DB roles per application user. Access control is enforced entirely at the Go application layer.

**Implication:** If the Go application is compromised, the attacker has the same database access level as the application user. This is a known architectural tradeoff.

## Parameterized Queries

All database operations use pgx's parameterized query API:
```go
rows, err := pool.Query(ctx, "SELECT ... WHERE id = $1", userID)
```

This prevents SQL injection at the driver level by using the PostgreSQL extended query protocol, which separates query text from parameter values.

## Redis Access Security

Redis is optional (empty `REDIS_ADDR` disables it). When configured:

```go
RedisAddr:     getEnv("REDIS_ADDR", ""),
RedisPassword: getEnv("REDIS_PASSWORD", ""),
RedisDB:       getEnvInt("REDIS_DB", 0),
```

Redis is used for session caching and rate limiting state. The password is optional (empty = no auth) but should be set in production.

## AI Engine Database Isolation

The Python AI subprocess has **no direct database access**. It communicates exclusively with the Go service layer via loopback HTTP. The Go service layer performs all database queries on behalf of the AI and returns only the minimal data needed (up to 6 `ListingCard` objects):

```json
"security_policy": {
    "never_connect_direct_to_sql": true
}
```
