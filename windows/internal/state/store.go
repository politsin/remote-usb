package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"remote-usb-windows/internal/protocol"
)

type AttachmentState struct {
	Attach protocol.AttachTarget `json:"attach"`
	BusID  string                `json:"busid"`
	Lease  protocol.DeviceLease  `json:"lease"`
}

type Store struct {
	dir string
}

func New(dir string) *Store {
	return &Store{dir: dir}
}

func (s *Store) Save(busID string, state AttachmentState) error {
	body, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path(busID), body, 0o644)
}

func (s *Store) Load(busID string) (AttachmentState, error) {
	body, err := os.ReadFile(s.path(busID))
	if err != nil {
		return AttachmentState{}, err
	}
	var attachment AttachmentState
	if err := json.Unmarshal(body, &attachment); err != nil {
		return AttachmentState{}, err
	}
	return attachment, nil
}

func (s *Store) Delete(busID string) error {
	err := os.Remove(s.path(busID))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (s *Store) path(busID string) string {
	return filepath.Join(s.dir, busID+".json")
}

func (s *Store) ListBusIDs() ([]string, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}

	busIDs := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		busIDs = append(busIDs, strings.TrimSuffix(name, ".json"))
	}

	return busIDs, nil
}
