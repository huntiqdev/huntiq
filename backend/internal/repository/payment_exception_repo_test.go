package repository

import "testing"

func TestValidateAuthoritativePaymentEvidence(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		evidenceRef string
		amount      float64
		currency    string
		providerTx  string
		wantErr     bool
	}{
		{name: "settlement matches", source: "settlement_record", evidenceRef: "SETTLE-2026-001", amount: 1250, currency: "ETB", providerTx: "TX-001"},
		{name: "provider query matches", source: "provider_query", evidenceRef: "QUERY-77", amount: 1250.00, currency: "etb", providerTx: "TX-002"},
		{name: "user claim is not evidence", source: "user_statement", evidenceRef: "SMS-IMAGE", amount: 1250, currency: "ETB", providerTx: "TX-003", wantErr: true},
		{name: "amount mismatch", source: "provider_query", evidenceRef: "QUERY-77", amount: 1249.99, currency: "ETB", providerTx: "TX-004", wantErr: true},
		{name: "currency mismatch", source: "settlement_record", evidenceRef: "SETTLE-2026-001", amount: 1250, currency: "USD", providerTx: "TX-005", wantErr: true},
		{name: "missing provider reference", source: "provider_query", evidenceRef: "QUERY-77", amount: 1250, currency: "ETB", wantErr: true},
		{name: "missing evidence reference", source: "settlement_record", amount: 1250, currency: "ETB", providerTx: "TX-006", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateAuthoritativePaymentEvidence(test.source, test.evidenceRef, test.amount, test.currency, test.providerTx, 1250, "ETB")
			if (err != nil) != test.wantErr {
				t.Fatalf("validateAuthoritativePaymentEvidence() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
