package cancelcode

import (
	"testing"
	"time"
)

func TestStore_SetAndValidate(t *testing.T) {
	store := NewStore()
	store.Set(1, "1234")

	if got := store.Validate(1, "1234"); got != Valid {
		t.Fatalf("Validate = %v, want Valid", got)
	}
}

func TestStore_MismatchDoesNotRemove(t *testing.T) {
	store := NewStore()
	store.Set(1, "1234")

	if got := store.Validate(1, "9999"); got != Mismatch {
		t.Fatalf("Validate = %v, want Mismatch", got)
	}
	if got := store.Validate(1, "1234"); got != Valid {
		t.Fatal("code should remain after mismatch")
	}
}

func TestStore_ReplaceCode(t *testing.T) {
	store := NewStore()
	store.Set(1, "1111")
	store.Set(1, "2222")

	if got := store.Validate(1, "1111"); got != Mismatch {
		t.Fatal("old code should not match after replace")
	}
	if got := store.Validate(1, "2222"); got != Valid {
		t.Fatal("new code should match")
	}
}

func TestStore_Expired(t *testing.T) {
	store := NewStore()
	store.mu.Lock()
	store.entries[1] = entry{code: "1234", expiresAt: time.Now().Add(-time.Minute)}
	store.mu.Unlock()

	if got := store.Validate(1, "1234"); got != Expired {
		t.Fatalf("Validate = %v, want Expired", got)
	}
	if got := store.Validate(1, "1234"); got != NotFound {
		t.Fatal("expired code should be removed")
	}
}

func TestStore_Remove(t *testing.T) {
	store := NewStore()
	store.Set(1, "1234")
	store.Remove(1)

	if got := store.Validate(1, "1234"); got != NotFound {
		t.Fatalf("Validate = %v, want NotFound after Remove", got)
	}
}
