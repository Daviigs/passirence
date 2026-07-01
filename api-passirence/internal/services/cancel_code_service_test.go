package services

import (
	"api-passirence/internal/cancelcode"
	"testing"
)

func TestRandomNumericCode(t *testing.T) {
	code, err := randomNumericCode(4)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 4 {
		t.Fatalf("code length = %d", len(code))
	}
	for _, ch := range code {
		if ch < '0' || ch > '9' {
			t.Fatalf("non-digit in code: %q", code)
		}
	}
}

func TestCancelCodeService_GenerateAndValidate(t *testing.T) {
	svc := NewCancelCodeService()
	code, err := svc.Generate(42)
	if err != nil {
		t.Fatal(err)
	}

	if svc.Validate(42, code) != cancelcode.Valid {
		t.Fatal("expected valid code")
	}
	if svc.Validate(42, "0000") != cancelcode.Mismatch {
		t.Fatal("expected mismatch")
	}
}
