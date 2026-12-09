package repository

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AuditableRepo defines the domain-independent contract for writing immutable audit events (DIP/ISP).
type AuditableRepo interface {
	WriteAudit(ctx context.Context, ev AuditEvent) error
}

// AuditEvent is the canonical polymorphic audit record mapped to `audit_logs`.
type AuditEvent struct {
	Domain       string
	Action       string
	ActorUserID  *int
	TargetUserID *int
	EntityType   string
	EntityID     *int64
	EntityUID    string
	Status       string
	IPAddress    string
	UserAgent    string
	Details      any
}

// BaseRepo provides reusable inheritance (via struct embedding) for PostgreSQL repositories:
// centralized pagination normalization, JSONB coercion, and polymorphic audit persistence.
type BaseRepo struct {
	db *pgxpool.Pool
}

// NewBaseRepo constructs a BaseRepo backed by the given pgxpool.
func NewBaseRepo(db *pgxpool.Pool) BaseRepo {
	return BaseRepo{db: db}
}

// DB exposes the underlying pool to inheriting repositories.
func (b BaseRepo) DB() *pgxpool.Pool {
	return b.db
}

// NormalizeLimitPage clamps page and limit safely and returns (limit, page, offset).
func NormalizeLimitPage(limit, page, defLimit, maxLimit int) (int, int, int) {
	if defLimit <= 0 {
		defLimit = 50
	}
	if maxLimit <= 0 {
		maxLimit = 100
	}
	if limit <= 0 || limit > maxLimit {
		limit = defLimit
	}
	if page < 1 {
		page = 1
	}
	return limit, page, (page - 1) * limit
}

// NormalizeLimitOffset clamps limit and offset safely.
func NormalizeLimitOffset(limit, offset, defLimit, maxLimit int) (int, int) {
	if defLimit <= 0 {
		defLimit = 50
	}
	if maxLimit <= 0 {
		maxLimit = 100
	}
	if limit <= 0 || limit > maxLimit {
		limit = defLimit
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// MarshalJSONB coerces arbitrary metadata to valid JSON object bytes.
func MarshalJSONB(v any) []byte {
	if v == nil {
		return []byte("{}")
	}
	switch t := v.(type) {
	case json.RawMessage:
		if len(t) == 0 {
			return []byte("{}")
		}
		return t
	case []byte:
		if len(t) == 0 {
			return []byte("{}")
		}
		return t
	default:
		raw, err := json.Marshal(v)
		if err != nil || len(raw) == 0 {
			return []byte("{}")
		}
		return raw
	}
}

// WriteAudit inserts a single polymorphic event into `audit_logs`.
func (b BaseRepo) WriteAudit(ctx context.Context, ev AuditEvent) error {
	if b.db == nil {
		return nil
	}
	status := strings.TrimSpace(ev.Status)
	if status == "" {
		status = "recorded"
	}
	_, err := b.db.Exec(ctx, `
		INSERT INTO audit_logs (
			domain, action, actor_user_id, target_user_id,
			entity_type, entity_id, entity_uid, status,
			ip_address, user_agent, details, created_at
		) VALUES (
			$1, $2, $3, $4,
			NULLIF($5,''), $6, NULLIF($7,''), $8,
			NULLIF($9,''), NULLIF($10,''), $11, NOW()
		)`,
		ev.Domain, ev.Action, ev.ActorUserID, ev.TargetUserID,
		ev.EntityType, ev.EntityID, ev.EntityUID, status,
		ev.IPAddress, ev.UserAgent, MarshalJSONB(ev.Details),
	)
	return err
}

// WriteAuditTx inserts a polymorphic audit event inside an active DB transaction.
func WriteAuditTx(ctx context.Context, tx pgx.Tx, ev AuditEvent) error {
	status := strings.TrimSpace(ev.Status)
	if status == "" {
		status = "recorded"
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (
			domain, action, actor_user_id, target_user_id,
			entity_type, entity_id, entity_uid, status,
			ip_address, user_agent, details, created_at
		) VALUES (
			$1, $2, $3, $4,
			NULLIF($5,''), $6, NULLIF($7,''), $8,
			NULLIF($9,''), NULLIF($10,''), $11, NOW()
		)`,
		ev.Domain, ev.Action, ev.ActorUserID, ev.TargetUserID,
		ev.EntityType, ev.EntityID, ev.EntityUID, status,
		ev.IPAddress, ev.UserAgent, MarshalJSONB(ev.Details),
	)
	return err
}
