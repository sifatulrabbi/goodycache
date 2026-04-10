package goodycache

import (
	"fmt"
	"maps"
	"time"

	"github.com/oklog/ulid/v2"
)

const (
	Mb           int64 = 1024 * 1024 * 1024
	OperationSet       = "SET"
	OperationGet       = "GET"
	OperationDel       = "DEL"
)

type Trx struct {
	ID        string
	Timestamp time.Time
	Success   bool
	Operation string
	Key       string

	HadOld bool
	Old    any // optional, only for undo/audit
	New    any // optional, only for set
}

func NewTrx(op, k string) Trx {
	return Trx{
		Operation: op,
		Key:       k,
		ID:        ulid.Make().String(),
		Timestamp: time.Now(),
		Success:   true,
		HadOld:    false,
		Old:       nil,
		New:       nil,
	}
}

type MemStore struct {
	ID        string // The unique ID of this memory cache node. This would remain unique across the entire network
	StartedAt time.Time
	UpdatedAt time.Time

	MaxDataSize  int64
	CurrDataSize int64

	data map[string]any // All the data in this store, kv pairs

	Codec Codec
}

// NewStore creates creates MemStore and returns a pointer
// TODO: Allow passing a config with different options than passing function args
func NewStore(maxSize int64) *MemStore {
	return &MemStore{
		ID:           ulid.Make().String(),
		StartedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		MaxDataSize:  maxSize,
		CurrDataSize: 0,
		data:         map[string]any{},
		Codec:        NewDefaultCodec(EncryptionBase64),
	}
}

// Get will return the entry at "k" else return error if not available.
// The key "k" is case sensitive.
func (store MemStore) Get(k string) (any, error) {
	v, ok := store.data[k]
	if ok && v != nil {
		return v, nil
	}
	return nil, fmt.Errorf("no entry found for the key")
}

// Set would either update the existing entry or create a new one.
// The key "k" is case sensitive.
func (store *MemStore) Set(k string, v any) (*Trx, error) {
	trx := NewTrx(OperationSet, k)
	if oldValue, exist := store.data[k]; exist {
		trx.HadOld = true
		trx.Old = oldValue
	}
	store.data[k] = v
	trx.New = v
	return &trx, nil
}

// Del will remove the entry if available else return an error.
// The key "k" is case sensitive.
func (store *MemStore) Del(k string) (*Trx, error) {
	trx := NewTrx(OperationDel, k)
	if oldValue, ok := store.data[k]; !ok {
		trx.Success = false
		return &trx, fmt.Errorf("no entry found for the key")
	} else {
		delete(store.data, k)
		trx.HadOld = true
		trx.Old = oldValue
		return &trx, nil
	}
}

// Copy returns a copy of the current MemStore with all the data copied over.
// This operation will consume memory since it's a full copy of the current
// caches.
func (store MemStore) Copy() *MemStore {
	dataCopy := make(map[string]any, len(store.data))
	maps.Copy(dataCopy, store.data)

	return &MemStore{
		ID:           store.ID,
		StartedAt:    store.StartedAt,
		UpdatedAt:    store.UpdatedAt,
		MaxDataSize:  store.MaxDataSize,
		CurrDataSize: store.CurrDataSize,
		data:         dataCopy,
	}
}
