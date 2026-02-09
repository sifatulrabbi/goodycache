package goodycache

import (
	"testing"
	"time"
)

func TestNewTrx_InitializesFields(t *testing.T) {
	before := time.Now()
	trx := NewTrx(OperationSet, "user:1")
	after := time.Now()

	if trx.ID == "" {
		t.Fatal("expected non-empty transaction ID")
	}
	if trx.Operation != OperationSet {
		t.Fatalf("expected operation %q, got %q", OperationSet, trx.Operation)
	}
	if trx.Key != "user:1" {
		t.Fatalf("expected key %q, got %q", "user:1", trx.Key)
	}
	if !trx.Success {
		t.Fatal("expected success to be true by default")
	}
	if trx.HadOld {
		t.Fatal("expected hadOld to be false by default")
	}
	if trx.Old != nil {
		t.Fatalf("expected old to be nil by default, got %#v", trx.Old)
	}
	if trx.New != nil {
		t.Fatalf("expected new to be nil by default, got %#v", trx.New)
	}
	if trx.Timestamp.Before(before) || trx.Timestamp.After(after) {
		t.Fatalf("timestamp out of expected range: %v", trx.Timestamp)
	}
}

func TestNewStore_InitializesDefaults(t *testing.T) {
	before := time.Now()
	store := NewStore(64 * Mb)
	after := time.Now()

	if store == nil {
		t.Fatal("expected store to be initialized")
	}
	if store.ID == "" {
		t.Fatal("expected non-empty store ID")
	}
	if store.MaxDataSize != 64*Mb {
		t.Fatalf("expected max size %d, got %d", 64*Mb, store.MaxDataSize)
	}
	if store.CurrDataSize != 0 {
		t.Fatalf("expected curr size 0, got %d", store.CurrDataSize)
	}
	if store.data == nil {
		t.Fatal("expected data map to be initialized")
	}
	if len(store.data) != 0 {
		t.Fatalf("expected empty data map, got %d entries", len(store.data))
	}
	if store.StartedAt.Before(before) || store.StartedAt.After(after) {
		t.Fatalf("startedAt out of expected range: %v", store.StartedAt)
	}
	if store.UpdatedAt.Before(before) || store.UpdatedAt.After(after) {
		t.Fatalf("updatedAt out of expected range: %v", store.UpdatedAt)
	}
}

func TestGet_ReturnsValue_WhenKeyExists(t *testing.T) {
	store := NewStore(Mb)
	store.data["name"] = "goody"

	got, err := store.Get("name")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got != "goody" {
		t.Fatalf("expected %q, got %#v", "goody", got)
	}
}

func TestGet_ReturnsError_WhenMissingOrNil(t *testing.T) {
	store := NewStore(Mb)

	if _, err := store.Get("missing"); err == nil {
		t.Fatal("expected error for missing key")
	}

	store.data["nil-value"] = nil
	if _, err := store.Get("nil-value"); err == nil {
		t.Fatal("expected error for nil value")
	}
}

func TestSet_CreatesNewEntryTransaction(t *testing.T) {
	store := NewStore(Mb)

	trx, err := store.Set("k1", "v1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if trx == nil {
		t.Fatal("expected transaction to be returned")
	}
	if trx.ID == "" {
		t.Fatal("expected transaction ID")
	}
	if trx.Operation != OperationSet {
		t.Fatalf("expected operation %q, got %q", OperationSet, trx.Operation)
	}
	if trx.Key != "k1" {
		t.Fatalf("expected key %q, got %q", "k1", trx.Key)
	}
	if !trx.Success {
		t.Fatal("expected success=true")
	}
	if trx.HadOld {
		t.Fatal("expected hadOld=false for new key")
	}
	if trx.Old != nil {
		t.Fatalf("expected old=nil for new key, got %#v", trx.Old)
	}
	if trx.New != "v1" {
		t.Fatalf("expected new value %#v, got %#v", "v1", trx.New)
	}
	if store.data["k1"] != "v1" {
		t.Fatalf("expected store value %#v, got %#v", "v1", store.data["k1"])
	}
}

func TestSet_UpdatesExistingEntryTransaction(t *testing.T) {
	store := NewStore(Mb)
	store.data["k1"] = "old"

	trx, err := store.Set("k1", "new")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if trx == nil {
		t.Fatal("expected transaction to be returned")
	}
	if !trx.HadOld {
		t.Fatal("expected hadOld=true for existing key")
	}
	if trx.Old != "old" {
		t.Fatalf("expected old value %#v, got %#v", "old", trx.Old)
	}
	if trx.New != "new" {
		t.Fatalf("expected new value %#v, got %#v", "new", trx.New)
	}
	if store.data["k1"] != "new" {
		t.Fatalf("expected store value %#v, got %#v", "new", store.data["k1"])
	}
}

func TestDel_RemovesExistingEntryAndReturnsTrx(t *testing.T) {
	store := NewStore(Mb)
	store.data["k1"] = 123

	trx, err := store.Del("k1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if trx == nil {
		t.Fatal("expected transaction to be returned")
	}
	if trx.Operation != OperationDel {
		t.Fatalf("expected operation %q, got %q", OperationDel, trx.Operation)
	}
	if trx.Key != "k1" {
		t.Fatalf("expected key %q, got %q", "k1", trx.Key)
	}
	if !trx.Success {
		t.Fatal("expected success=true")
	}
	if !trx.HadOld {
		t.Fatal("expected hadOld=true when deleting existing key")
	}
	if trx.Old != 123 {
		t.Fatalf("expected old value %#v, got %#v", 123, trx.Old)
	}
	if _, ok := store.data["k1"]; ok {
		t.Fatal("expected key to be removed from store")
	}
}

func TestDel_ReturnsErrorAndFailedTrxForMissingKey(t *testing.T) {
	store := NewStore(Mb)

	trx, err := store.Del("missing")
	if err == nil {
		t.Fatal("expected error for missing key")
	}
	if trx == nil {
		t.Fatal("expected failed transaction to be returned")
	}
	if trx.Operation != OperationDel {
		t.Fatalf("expected operation %q, got %q", OperationDel, trx.Operation)
	}
	if trx.Key != "missing" {
		t.Fatalf("expected key %q, got %q", "missing", trx.Key)
	}
	if trx.Success {
		t.Fatal("expected success=false for missing key deletion")
	}
	if trx.HadOld {
		t.Fatal("expected hadOld=false for missing key deletion")
	}
}

func TestCopy_ReturnsDistinctMapWithSameEntries(t *testing.T) {
	original := NewStore(2 * Mb)
	original.data["a"] = 1
	original.data["b"] = "two"

	copied := original.Copy()

	if copied.ID != original.ID {
		t.Fatalf("expected same ID, got %q vs %q", copied.ID, original.ID)
	}
	if copied.MaxDataSize != original.MaxDataSize {
		t.Fatalf("expected same max size, got %d vs %d", copied.MaxDataSize, original.MaxDataSize)
	}
	if len(copied.data) != len(original.data) {
		t.Fatalf("expected %d entries, got %d", len(original.data), len(copied.data))
	}
	if copied.data["a"] != 1 || copied.data["b"] != "two" {
		t.Fatalf("unexpected copied map content: %#v", copied.data)
	}

	copied.data["a"] = 99
	if original.data["a"] != 1 {
		t.Fatalf("expected original map to remain unchanged, got %#v", original.data["a"])
	}
}

func TestSizeLimit_SettingDataMustAddToTotalSize(t *testing.T) {
	t.Error("Needs to be implemented")
}

func TestSizeLimit_SettingDataMustNotExceedMaxSize(t *testing.T) {
	t.Error("Needs to be implemented")
}
