package runtime

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"remote-usb-macos/internal/api"
	"remote-usb-macos/internal/config"
	"remote-usb-macos/internal/protocol"
	"remote-usb-macos/internal/state"
)

type Service struct {
	api      *api.Client
	config   config.Config
	importer *Importer
	store    *state.Store
}

func NewService(cfg config.Config) *Service {
	return &Service{
		api:      api.New(cfg.ServerURL),
		config:   cfg,
		importer: NewImporter(cfg.AttachCommand, cfg.DetachCommand),
		store:    state.New(cfg.StateDir),
	}
}

func (s *Service) List(ctx context.Context) (protocol.ListDevicesResponse, error) {
	return s.api.ListDevices(ctx)
}

func (s *Service) Attach(ctx context.Context, busID string) (protocol.LeaseAcquireResponse, error) {
	response, err := s.acquire(ctx, busID)
	if err != nil {
		return protocol.LeaseAcquireResponse{}, err
	}

	if err := s.resetLocalAttachment(ctx, busID); err != nil {
		s.releaseLease(ctx, busID, response.Lease.LeaseID)
		return protocol.LeaseAcquireResponse{}, err
	}

	if err := s.importer.Attach(ctx, response.Attach); err != nil {
		s.releaseLease(ctx, busID, response.Lease.LeaseID)
		return protocol.LeaseAcquireResponse{}, err
	}

	if err := s.store.Save(busID, state.AttachmentState{
		Attach: response.Attach,
		BusID:  busID,
		Lease:  response.Lease,
	}); err != nil {
		s.detachBestEffort(ctx, response.Attach)
		s.releaseLease(ctx, busID, response.Lease.LeaseID)
		return protocol.LeaseAcquireResponse{}, err
	}

	return response, nil
}

func (s *Service) Release(ctx context.Context, busID string) error {
	attachment, err := s.store.Load(busID)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("state for %s not found", busID)
		}
		return err
	}

	if err := s.importer.Detach(ctx, attachment.Attach); err != nil {
		if !isMissingImportedPort(err) {
			return err
		}
	}

	if _, err := s.api.ReleaseLease(ctx, protocol.LeaseReleaseRequest{
		BusID:    attachment.BusID,
		ClientID: s.config.ClientID,
		LeaseID:  attachment.Lease.LeaseID,
	}); err != nil {
		return err
	}

	return s.store.Delete(busID)
}

func (s *Service) Hold(ctx context.Context, busID string) error {
	response, err := s.Attach(ctx, busID)
	if err != nil {
		return err
	}

	renewEvery := s.config.LeaseTTL / 2
	if renewEvery < 30*time.Second {
		renewEvery = 30 * time.Second
	}

	ticker := time.NewTicker(renewEvery)
	defer ticker.Stop()

	signalContext, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()

	for {
		select {
		case <-signalContext.Done():
			return s.Release(context.Background(), busID)
		case <-ticker.C:
			nextResponse, err := s.acquire(context.Background(), busID)
			if err != nil {
				return err
			}
			response = nextResponse
			if err := s.store.Save(busID, state.AttachmentState{
				Attach: response.Attach,
				BusID:  busID,
				Lease:  response.Lease,
			}); err != nil {
				return err
			}
		}
	}
}

func (s *Service) acquire(ctx context.Context, busID string) (protocol.LeaseAcquireResponse, error) {
	return s.api.AcquireLease(ctx, protocol.LeaseAcquireRequest{
		BusID:          busID,
		ClientID:       s.config.ClientID,
		ClientName:     s.config.ClientName,
		ClientPlatform: s.config.ClientPlatform,
		TTLSeconds:     int(s.config.LeaseTTL / time.Second),
	})
}

func (s *Service) resetLocalAttachment(ctx context.Context, busID string) error {
	attachment, err := s.store.Load(busID)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	if err := s.importer.Detach(ctx, attachment.Attach); err != nil && !isMissingImportedPort(err) {
		return err
	}

	return s.store.Delete(busID)
}

func (s *Service) detachBestEffort(ctx context.Context, attach protocol.AttachTarget) {
	_ = ctx
	if err := s.importer.Detach(context.Background(), attach); err != nil && !isMissingImportedPort(err) {
		return
	}
}

func (s *Service) releaseLease(ctx context.Context, busID, leaseID string) {
	_, _ = s.api.ReleaseLease(ctx, protocol.LeaseReleaseRequest{
		BusID:    busID,
		ClientID: s.config.ClientID,
		LeaseID:  leaseID,
	})
}

func isMissingImportedPort(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "no imported usbip port found")
}
