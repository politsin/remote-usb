package server

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"slices"
	"sync"
	"time"

	"remote-usb/internal/protocol"
)

const defaultLeaseTTL = 5 * time.Minute

type leaseManager struct {
	mu     sync.Mutex
	leases map[string]protocol.DeviceLease
	ttl    time.Duration
}

func newLeaseManager(ttl time.Duration) *leaseManager {
	if ttl <= 0 {
		ttl = defaultLeaseTTL
	}

	return &leaseManager{
		leases: make(map[string]protocol.DeviceLease),
		ttl:    ttl,
	}
}

func (m *leaseManager) acquire(now time.Time, req protocol.LeaseAcquireRequest) (protocol.DeviceLease, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.cleanupLocked(now)

	if existing, ok := m.leases[req.BusID]; ok && existing.ClientID != req.ClientID {
		return protocol.DeviceLease{}, errors.New("device is already reserved by another client")
	}

	leaseID, err := randomHex(16)
	if err != nil {
		return protocol.DeviceLease{}, err
	}

	ttl := m.ttl
	if req.TTLSeconds > 0 && req.TTLSeconds < int(ttl/time.Second) {
		ttl = time.Duration(req.TTLSeconds) * time.Second
	}

	lease := protocol.DeviceLease{
		BusID:          req.BusID,
		ClientID:       req.ClientID,
		ClientName:     req.ClientName,
		ClientPlatform: req.ClientPlatform,
		LeaseID:        leaseID,
		ExpiresAt:      now.Add(ttl).UTC().Format(time.RFC3339),
	}
	m.leases[req.BusID] = lease

	return lease, nil
}

func (m *leaseManager) release(now time.Time, req protocol.LeaseReleaseRequest) (protocol.DeviceLease, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.cleanupLocked(now)

	if req.BusID != "" {
		lease, ok := m.leases[req.BusID]
		if !ok {
			return protocol.DeviceLease{}, false
		}
		if req.ClientID != "" && lease.ClientID != req.ClientID {
			return protocol.DeviceLease{}, false
		}
		if req.LeaseID != "" && lease.LeaseID != req.LeaseID {
			return protocol.DeviceLease{}, false
		}
		delete(m.leases, req.BusID)
		return lease, true
	}

	for busID, lease := range m.leases {
		if lease.LeaseID == req.LeaseID {
			delete(m.leases, busID)
			return lease, true
		}
	}

	return protocol.DeviceLease{}, false
}

func (m *leaseManager) snapshot(now time.Time) []protocol.DeviceLease {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.cleanupLocked(now)

	leases := make([]protocol.DeviceLease, 0, len(m.leases))
	for _, lease := range m.leases {
		leases = append(leases, lease)
	}

	slices.SortFunc(leases, func(left, right protocol.DeviceLease) int {
		return compareStrings(left.BusID, right.BusID)
	})

	return leases
}

func (m *leaseManager) byBusID(now time.Time) map[string]protocol.DeviceLease {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.cleanupLocked(now)

	leases := make(map[string]protocol.DeviceLease, len(m.leases))
	for busID, lease := range m.leases {
		leases[busID] = lease
	}

	return leases
}

func (m *leaseManager) cleanupExpired(now time.Time) []protocol.DeviceLease {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.cleanupLocked(now)
}

func (m *leaseManager) cleanupLocked(now time.Time) []protocol.DeviceLease {
	expired := make([]protocol.DeviceLease, 0)

	for busID, lease := range m.leases {
		expiresAt, err := time.Parse(time.RFC3339, lease.ExpiresAt)
		if err != nil || !expiresAt.After(now) {
			expired = append(expired, lease)
			delete(m.leases, busID)
		}
	}

	return expired
}

func randomHex(bytesCount int) (string, error) {
	buf := make([]byte, bytesCount)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func compareStrings(left, right string) int {
	switch {
	case left < right:
		return -1
	case left > right:
		return 1
	default:
		return 0
	}
}
