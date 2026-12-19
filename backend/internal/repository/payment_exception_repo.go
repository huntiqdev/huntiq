package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

const paymentVerificationCaseColumns = `c.id, c.order_id, c.user_id, COALESCE(u.name,''), c.provider_code,
	po.amount, po.currency, po.target_tier, c.submitted_reference, c.duplicate_of_case_id,
	c.status, c.investigation_notes, COALESCE(c.evidence_source,''), COALESCE(c.evidence_reference,''),
	c.verified_amount, COALESCE(c.verified_currency,''), COALESCE(c.provider_transaction_id,''),
	c.investigator_admin_id, c.reviewer_admin_id, c.decision_reason, c.correlation_id, c.created_at, c.updated_at`

type paymentVerificationCaseScanner interface {
	Scan(...any) error
}

func scanPaymentVerificationCase(row paymentVerificationCaseScanner) (*models.PaymentVerificationCase, error) {
	var item models.PaymentVerificationCase
	var targetTier, evidenceSource, evidenceReference, verifiedCurrency, providerTxID *string
	err := row.Scan(
		&item.ID, &item.OrderID, &item.UserID, &item.UserName, &item.Provider,
		&item.Amount, &item.Currency, &targetTier, &item.SubmittedReference, &item.DuplicateOfCaseID,
		&item.Status, &item.InvestigationNotes, &evidenceSource, &evidenceReference,
		&item.VerifiedAmount, &verifiedCurrency, &providerTxID,
		&item.InvestigatorAdminID, &item.ReviewerAdminID, &item.DecisionReason,
		&item.CorrelationID, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	item.TargetTier = targetTier
	if evidenceSource != nil {
		item.EvidenceSource = *evidenceSource
	}
	if evidenceReference != nil {
		item.EvidenceReference = *evidenceReference
	}
	if verifiedCurrency != nil {
		item.VerifiedCurrency = *verifiedCurrency
	}
	if providerTxID != nil {
		item.ProviderTransactionID = *providerTxID
	}
	return &item, nil
}

func paymentExceptionCorrelationID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "PAYEX-" + strings.ToUpper(hex.EncodeToString(bytes)), nil
}

func validateAuthoritativePaymentEvidence(source, evidenceReference string, verifiedAmount float64, verifiedCurrency, providerTransactionID string, expectedAmount float64, expectedCurrency string) error {
	source = strings.TrimSpace(source)
	evidenceReference = strings.TrimSpace(evidenceReference)
	verifiedCurrency = strings.ToUpper(strings.TrimSpace(verifiedCurrency))
	providerTransactionID = strings.TrimSpace(providerTransactionID)
	if (source != "provider_query" && source != "settlement_record") || evidenceReference == "" || providerTransactionID == "" {
		return errors.New("authoritative provider or settlement evidence is required")
	}
	if verifiedAmount <= 0 || expectedAmount <= 0 || math.IsNaN(verifiedAmount) || math.IsNaN(expectedAmount) || math.IsInf(verifiedAmount, 0) || math.IsInf(expectedAmount, 0) || math.Abs(math.Round(verifiedAmount*100)-math.Round(expectedAmount*100)) > 0 || !strings.EqualFold(verifiedCurrency, expectedCurrency) {
		return errors.New("authoritative evidence amount and currency must match the payment order exactly")
	}
	return nil
}

func (r *PaymentRepo) SubmitPaymentReference(ctx context.Context, userID int, orderID, reference, correlationID string) (*models.PaymentVerificationCase, error) {
	reference = strings.TrimSpace(reference)
	orderID = strings.TrimSpace(orderID)
	if userID <= 0 || orderID == "" || len(reference) == 0 || len(reference) > 128 || strings.ContainsAny(reference, "\r\n\x00") {
		return nil, errors.New("a valid payment order and 1 to 128 character reference are required")
	}
	if strings.TrimSpace(correlationID) == "" {
		return nil, errors.New("request correlation ID is required")
	}
	normalized := strings.ToLower(reference)
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var paymentOrderID, orderUserID int
	var upgradeTransactionID *int
	var provider, environment, orderType, status string
	var isDemo bool
	var targetTier, providerTxID *string
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, provider, environment, order_type, status, is_demo,
		       target_tier, provider_tx_id, upgrade_transaction_id
		FROM payment_orders WHERE order_id=$1 FOR UPDATE`, orderID).Scan(
		&paymentOrderID, &orderUserID, &provider, &environment, &orderType, &status, &isDemo,
		&targetTier, &providerTxID, &upgradeTransactionID,
	)
	if err != nil {
		return nil, err
	}
	if orderUserID != userID {
		return nil, errors.New("payment order not found")
	}
	if provider == "demo_mock" || environment != models.PaymentEnvProduction || isDemo {
		return nil, errors.New("manual verification references are only available for real production payment orders")
	}
	if orderType != models.OrderTypeTierUpgrade || targetTier == nil || upgradeTransactionID == nil {
		return nil, errors.New("manual reference review is not available for this payment type")
	}
	if status != models.PaymentStatusCreated && status != models.PaymentStatusPending && status != models.PaymentStatusProcessing {
		return nil, errors.New("payment order is not pending verification")
	}
	if providerTxID != nil && strings.TrimSpace(*providerTxID) != "" {
		return nil, errors.New("payment order already has a provider transaction reference")
	}
	if provider != "telebirr" && provider != "ethio_telecom" && provider != "cbe" {
		return nil, errors.New("selected payment provider does not support manual reference investigation")
	}

	var existingID int64
	var existingReference string
	err = tx.QueryRow(ctx, `SELECT id, submitted_reference FROM payment_verification_cases
		WHERE order_id=$1 AND status IN ('awaiting_investigation','evidence_recorded') ORDER BY id DESC LIMIT 1`, orderID).Scan(&existingID, &existingReference)
	if err == nil {
		if !strings.EqualFold(existingReference, reference) {
			return nil, errors.New("a different reference was already submitted for this payment order")
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, err
		}
		return r.GetPaymentVerificationCase(ctx, userID, orderID)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	var firstCaseID *int64
	var claimedOrderID string
	err = tx.QueryRow(ctx, `
		SELECT c.id, c.order_id FROM payment_manual_reference_claims claim
		JOIN payment_verification_cases c ON c.id=claim.first_case_id
		WHERE claim.provider_code=$1 AND claim.reference_normalized=$2`, strings.ToLower(provider), normalized).Scan(&firstCaseID, &claimedOrderID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if errors.Is(err, pgx.ErrNoRows) {
		firstCaseID = nil
	} else if claimedOrderID == orderID {
		firstCaseID = nil
	}

	caseID, err := paymentExceptionCorrelationID()
	if err != nil {
		return nil, fmt.Errorf("create payment exception correlation ID: %w", err)
	}
	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO payment_verification_cases
			(payment_order_id, order_id, user_id, provider_code, submitted_reference, reference_normalized,
			 duplicate_of_case_id, correlation_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id`, paymentOrderID, orderID, userID, provider, reference, normalized, firstCaseID, caseID).Scan(&id)
	if err != nil {
		return nil, err
	}
	if firstCaseID == nil {
		_, err = tx.Exec(ctx, `INSERT INTO payment_manual_reference_claims(provider_code, reference_normalized, first_case_id)
			VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, strings.ToLower(provider), normalized, id)
		if err != nil {
			return nil, err
		}
		var claimedCaseID int64
		if err := tx.QueryRow(ctx, `SELECT first_case_id, c.order_id FROM payment_manual_reference_claims claim
			JOIN payment_verification_cases c ON c.id=claim.first_case_id
			WHERE provider_code=$1 AND reference_normalized=$2`, strings.ToLower(provider), normalized).Scan(&claimedCaseID, &claimedOrderID); err != nil {
			return nil, err
		}
		if claimedCaseID != id && claimedOrderID != orderID {
			firstCaseID = &claimedCaseID
			if _, err := tx.Exec(ctx, `UPDATE payment_verification_cases SET duplicate_of_case_id=$1 WHERE id=$2`, claimedCaseID, id); err != nil {
				return nil, err
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE payment_orders SET user_submitted_reference=$1, updated_at=NOW() WHERE id=$2`, reference, paymentOrderID); err != nil {
		return nil, err
	}
	details, _ := json.Marshal(map[string]interface{}{"provider": provider, "duplicate_of_case_id": firstCaseID})
	if _, err := tx.Exec(ctx, `INSERT INTO payment_verification_events(case_id,event_type,actor_user_id,details,correlation_id)
		VALUES ($1,'reference_submitted',$2,$3,$4)`, id, userID, details, correlationID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetPaymentVerificationCase(ctx, userID, orderID)
}

func (r *PaymentRepo) GetPaymentVerificationCase(ctx context.Context, userID int, orderID string) (*models.PaymentVerificationCase, error) {
	row := r.db.QueryRow(ctx, `SELECT `+paymentVerificationCaseColumns+`
		FROM payment_verification_cases c JOIN payment_orders po ON po.id=c.payment_order_id
		JOIN users u ON u.id=c.user_id WHERE c.user_id=$1 AND c.order_id=$2 ORDER BY c.id DESC LIMIT 1`, userID, orderID)
	return scanPaymentVerificationCase(row)
}

func (r *PaymentRepo) ListPaymentVerificationCases(ctx context.Context, status string, limit int) ([]models.PaymentVerificationCase, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	if status != "" && status != "awaiting_investigation" && status != "evidence_recorded" && status != "verified" && status != "rejected" {
		return nil, errors.New("invalid payment verification case status")
	}
	rows, err := r.db.Query(ctx, `SELECT `+paymentVerificationCaseColumns+`
		FROM payment_verification_cases c JOIN payment_orders po ON po.id=c.payment_order_id
		JOIN users u ON u.id=c.user_id
		WHERE ($1='' OR c.status=$1) ORDER BY c.created_at DESC LIMIT $2`, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]models.PaymentVerificationCase, 0)
	for rows.Next() {
		item, scanErr := scanPaymentVerificationCase(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *PaymentRepo) RecordPaymentVerificationEvidence(
	ctx context.Context, caseID int64, adminID int, source, evidenceReference string,
	verifiedAmount float64, verifiedCurrency, providerTransactionID, notes, correlationID string,
) error {
	source = strings.TrimSpace(source)
	evidenceReference = strings.TrimSpace(evidenceReference)
	verifiedCurrency = strings.ToUpper(strings.TrimSpace(verifiedCurrency))
	providerTransactionID = strings.TrimSpace(providerTransactionID)
	notes = strings.TrimSpace(notes)
	if caseID <= 0 || adminID <= 0 || (source != "provider_query" && source != "settlement_record") ||
		evidenceReference == "" || len(evidenceReference) > 500 || verifiedAmount <= 0 || math.IsNaN(verifiedAmount) || math.IsInf(verifiedAmount, 0) ||
		verifiedCurrency == "" || len(verifiedCurrency) > 10 || providerTransactionID == "" || len(providerTransactionID) > 128 ||
		len(notes) < 5 || len(notes) > 2000 || strings.TrimSpace(correlationID) == "" {
		return errors.New("authoritative evidence source, reference, amount, currency, provider transaction ID, and investigation notes are required")
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var status string
	var investigatorID *int
	var userID int
	var orderID string
	if err := tx.QueryRow(ctx, `SELECT status, investigator_admin_id, user_id, order_id FROM payment_verification_cases WHERE id=$1 FOR UPDATE`, caseID).Scan(&status, &investigatorID, &userID, &orderID); err != nil {
		return err
	}
	if status != "awaiting_investigation" && status != "evidence_recorded" {
		return errors.New("payment verification case is no longer open for investigation")
	}
	if investigatorID != nil && *investigatorID != adminID {
		return errors.New("case investigation is assigned to another administrator")
	}
	if _, err := tx.Exec(ctx, `UPDATE payment_verification_cases SET status='evidence_recorded',
		investigation_notes=$1, evidence_source=$2, evidence_reference=$3, verified_amount=$4,
		verified_currency=$5, provider_transaction_id=$6, investigator_admin_id=$7, updated_at=NOW()
		WHERE id=$8`, notes, source, evidenceReference, verifiedAmount, verifiedCurrency, providerTransactionID, adminID, caseID); err != nil {
		return err
	}
	details, _ := json.Marshal(map[string]interface{}{
		"source": source, "evidence_reference": evidenceReference,
		"verified_amount": verifiedAmount, "verified_currency": verifiedCurrency,
		"provider_transaction_id": providerTransactionID, "notes": notes,
	})
	if _, err := tx.Exec(ctx, `INSERT INTO payment_verification_events(case_id,event_type,actor_admin_id,details,correlation_id)
		VALUES ($1,'evidence_recorded',$2,$3,$4)`, caseID, adminID, details, correlationID); err != nil {
		return err
	}
	if err := WriteAuditTx(ctx, tx, AuditEvent{
		Domain: "payment_exception", Action: "evidence_recorded", ActorUserID: &adminID,
		TargetUserID: &userID, EntityType: "payment_verification_case", EntityUID: orderID,
		Status: "evidence_recorded", Details: map[string]interface{}{
			"case_id": caseID, "source": source, "evidence_reference": evidenceReference,
			"verified_amount": verifiedAmount, "verified_currency": verifiedCurrency,
			"provider_transaction_id": providerTransactionID, "correlation_id": correlationID,
		},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PaymentRepo) DecidePaymentVerificationCase(ctx context.Context, caseID int64, adminID int, decision, reason, correlationID string) error {
	decision = strings.ToLower(strings.TrimSpace(decision))
	reason = strings.TrimSpace(reason)
	if caseID <= 0 || adminID <= 0 || (decision != "verify" && decision != "reject") || len(reason) < 5 || len(reason) > 2000 || strings.TrimSpace(correlationID) == "" {
		return errors.New("decision, a 5 to 2000 character reason, and correlation ID are required")
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var orderID, provider, source, evidenceReference, verifiedCurrency, providerTxID, status string
	var userID, orderDBID, durationDays int
	var investigatorID, upgradeTransactionID *int
	var verifiedAmount, expectedAmount float64
	var expectedCurrency, orderStatus, orderEnvironment, orderType string
	var isDemo bool
	var targetTier *string
	var duplicateOf *int64
	err = tx.QueryRow(ctx, `
		SELECT c.order_id, c.provider_code, c.status, COALESCE(c.evidence_source,''),
		       COALESCE(c.evidence_reference,''), COALESCE(c.verified_amount,0),
		       COALESCE(c.verified_currency,''), COALESCE(c.provider_transaction_id,''),
		       c.user_id, c.investigator_admin_id, c.duplicate_of_case_id,
		       po.id, po.amount, po.currency, po.status, po.environment, po.is_demo,
	       po.order_type, po.target_tier, po.upgrade_transaction_id, po.duration_days
		FROM payment_verification_cases c JOIN payment_orders po ON po.id=c.payment_order_id
		WHERE c.id=$1 FOR UPDATE OF c, po`, caseID).Scan(
		&orderID, &provider, &status, &source, &evidenceReference, &verifiedAmount,
		&verifiedCurrency, &providerTxID, &userID, &investigatorID, &duplicateOf,
		&orderDBID, &expectedAmount, &expectedCurrency, &orderStatus, &orderEnvironment, &isDemo,
		&orderType, &targetTier, &upgradeTransactionID, &durationDays,
	)
	if err != nil {
		return err
	}
	if decision == "reject" {
		if status != "awaiting_investigation" && status != "evidence_recorded" {
			return errors.New("payment verification case is no longer open")
		}
		if _, err := tx.Exec(ctx, `UPDATE payment_verification_cases SET status='rejected', reviewer_admin_id=$1, decision_reason=$2, updated_at=NOW() WHERE id=$3`, adminID, reason, caseID); err != nil {
			return err
		}
		return r.recordPaymentExceptionDecision(ctx, tx, caseID, userID, orderID, adminID, "rejected", reason, correlationID)
	}
	if status != "evidence_recorded" {
		return errors.New("case requires recorded authoritative evidence before verification")
	}
	if investigatorID != nil && *investigatorID == adminID {
		return errors.New("the investigator cannot independently verify their own case")
	}
	if duplicateOf != nil {
		return errors.New("duplicate user reference requires investigation and cannot be manually verified")
	}
	if err := validateAuthoritativePaymentEvidence(source, evidenceReference, verifiedAmount, verifiedCurrency, providerTxID, expectedAmount, expectedCurrency); err != nil {
		return err
	}
	if orderEnvironment != models.PaymentEnvProduction || isDemo || provider == "demo_mock" || orderType != models.OrderTypeTierUpgrade || targetTier == nil || upgradeTransactionID == nil {
		return errors.New("this case is outside the supported real membership payment verification flow")
	}
	if orderStatus != models.PaymentStatusCreated && orderStatus != models.PaymentStatusPending && orderStatus != models.PaymentStatusProcessing {
		return errors.New("payment order is no longer pending verification")
	}
	claim, err := tx.Exec(ctx, `INSERT INTO payment_provider_reference_claims(provider_code,provider_tx_id,order_id)
		VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, strings.ToLower(strings.TrimSpace(provider)), providerTxID, orderID)
	if err != nil {
		return err
	}
	if claim.RowsAffected() == 0 {
		var claimedOrderID string
		if err := tx.QueryRow(ctx, `SELECT order_id FROM payment_provider_reference_claims WHERE provider_code=$1 AND provider_tx_id=$2`, strings.ToLower(strings.TrimSpace(provider)), providerTxID).Scan(&claimedOrderID); err != nil {
			return err
		}
		if claimedOrderID != orderID {
			return errors.New("provider payment reference was already used")
		}
	}
	metadata, _ := json.Marshal(map[string]interface{}{
		"verification_source": "manual_settlement", "evidence_source": source,
		"evidence_reference": evidenceReference, "investigator_admin_id": investigatorID,
		"reviewer_admin_id": adminID, "verification_case_id": caseID,
	})
	orderUpdate, err := tx.Exec(ctx, `UPDATE payment_orders SET status='SUCCESSFUL', provider_tx_id=$1,
		settlement_reference=CASE WHEN $2='settlement_record' THEN $3 ELSE settlement_reference END,
		verification_source='manual_settlement', verification_metadata=$4, verified_at=NOW(), updated_at=NOW()
		WHERE id=$5 AND status IN ('CREATED','PENDING','PROCESSING')`, providerTxID, source, evidenceReference, metadata, orderDBID)
	if err != nil {
		return err
	}
	if orderUpdate.RowsAffected() != 1 {
		return errors.New("payment order is no longer pending verification")
	}
	transactionResult, err := tx.Exec(ctx, `UPDATE transactions SET status='successful', completed_at=NOW(), updated_at=NOW()
	WHERE id=$1 AND tx_scope='upgrade' AND payment_order_id=$2 AND status IN ('pending','awaiting_kyc','awaiting_payment','processing')`, *upgradeTransactionID, orderID)
	if err != nil {
		return err
	}
	if transactionResult.RowsAffected() != 1 {
		return errors.New("linked membership upgrade is not awaiting payment verification")
	}
	if err := activateTierEntitlementTx(ctx, tx, userID, "", *targetTier, durationDays, orderID, false); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE payment_verification_cases SET status='verified', reviewer_admin_id=$1, decision_reason=$2, updated_at=NOW() WHERE id=$3`, adminID, reason, caseID); err != nil {
		return err
	}
	return r.recordPaymentExceptionDecision(ctx, tx, caseID, userID, orderID, adminID, "verified", reason, correlationID)
}

func (r *PaymentRepo) recordPaymentExceptionDecision(ctx context.Context, tx pgx.Tx, caseID int64, userID int, orderID string, adminID int, decision, reason, correlationID string) error {
	details, _ := json.Marshal(map[string]interface{}{"case_id": caseID, "decision": decision, "reason": reason})
	eventType := decision
	if _, err := tx.Exec(ctx, `INSERT INTO payment_verification_events(case_id,event_type,actor_admin_id,details,correlation_id)
		VALUES ($1,$2,$3,$4,$5)`, caseID, eventType, adminID, details, correlationID); err != nil {
		return err
	}
	if err := WriteAuditTx(ctx, tx, AuditEvent{
		Domain: "payment_exception", Action: decision, ActorUserID: &adminID,
		TargetUserID: &userID, EntityType: "payment_verification_case", EntityUID: orderID,
		Status: decision, Details: map[string]interface{}{"case_id": caseID, "reason": reason, "correlation_id": correlationID},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PaymentRepo) GetPaymentVerificationCaseByID(ctx context.Context, caseID int64) (*models.PaymentVerificationCase, error) {
	row := r.db.QueryRow(ctx, `SELECT `+paymentVerificationCaseColumns+`
		FROM payment_verification_cases c JOIN payment_orders po ON po.id=c.payment_order_id
		JOIN users u ON u.id=c.user_id WHERE c.id=$1`, caseID)
	return scanPaymentVerificationCase(row)
}
