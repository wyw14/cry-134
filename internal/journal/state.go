package journal

import (
	"encoding/json"
	"time"

	"drydock/internal/model"
)

type LeaseSnapshot struct {
	ID          string    `json:"id"`
	OperationID string    `json:"operation_id"`
	Generation  int64     `json:"generation"`
	Direction   string    `json:"direction"`
	Fence       int64     `json:"fence"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type PermitSnapshot struct {
	ID          string    `json:"id"`
	OperationID string    `json:"operation_id"`
	Generation  int64     `json:"generation"`
	Kind        string    `json:"kind"`
	Revision    string    `json:"revision"`
	Granted     bool      `json:"granted"`
	Reason      string    `json:"reason"`
	GrantedAt   time.Time `json:"granted_at"`
}

type RuntimeSnapshot struct {
	Operations   map[string]model.Operation `json:"operations"`
	Culvert      LeaseSnapshot              `json:"culvert"`
	Permits      []PermitSnapshot           `json:"permits"`
	SupportHolds map[string]string          `json:"support_holds"`
	CapturedAt   time.Time                  `json:"captured_at"`
}

func EncodeSnapshot(snapshot RuntimeSnapshot) (json.RawMessage, error) {
	b, err := json.Marshal(snapshot)
	return json.RawMessage(b), err
}

func DecodeSnapshot(payload json.RawMessage) (RuntimeSnapshot, error) {
	var snapshot RuntimeSnapshot
	err := json.Unmarshal(payload, &snapshot)
	return snapshot, err
}

func LatestSnapshot(records []Record) (RuntimeSnapshot, bool, error) {
	for index := len(records) - 1; index >= 0; index-- {
		if records[index].Type != "runtime-snapshot" {
			continue
		}
		snapshot, err := DecodeSnapshot(records[index].Payload)
		if err != nil {
			return RuntimeSnapshot{}, false, err
		}
		return snapshot, true, nil
	}
	return RuntimeSnapshot{}, false, nil
}
