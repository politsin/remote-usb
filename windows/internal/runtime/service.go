package runtime

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	"remote-usb-windows/internal/api"
	"remote-usb-windows/internal/config"
	"remote-usb-windows/internal/protocol"
	"remote-usb-windows/internal/state"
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
		if !stringsContains(err.Error(), "lease not found") {
			return err
		}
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

func (s *Service) Serve(ctx context.Context, busIDs []string) error {
	if len(busIDs) == 0 {
		return s.ServeAssigned(ctx)
	}

	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	return s.serveConfigured(ctx, cancel, busIDs)
}

func (s *Service) ServeAssigned(ctx context.Context) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	hostname, _ := os.Hostname()
	managed := map[string]context.CancelFunc{}
	var lastError string

	ticker := time.NewTicker(minDuration(s.config.RetryDelay, 10*time.Second))
	defer ticker.Stop()

	reconcile := func() error {
		attachedBusIDs, err := s.store.ListBusIDs()
		if err != nil {
			return err
		}

		response, err := s.api.Heartbeat(ctx, protocol.ClientHeartbeatRequest{
			AttachedBusIDs: attachedBusIDs,
			ClientID:       s.config.ClientID,
			ClientName:     s.config.ClientName,
			ClientPlatform: s.config.ClientPlatform,
			Hostname:       hostname,
			LastError:      lastError,
		})
		if err != nil {
			return err
		}

		desired := map[string]struct{}{}
		for _, busID := range response.AssignedBusIDs {
			desired[busID] = struct{}{}
			if _, ok := managed[busID]; ok {
				continue
			}
			childCtx, childCancel := context.WithCancel(ctx)
			managed[busID] = childCancel
			go func(busID string, inner context.Context) {
				if err := s.serveBusID(inner, busID); err != nil && !errors.Is(err, context.Canceled) {
					log.Printf("hold loop for %s failed: %v", busID, err)
				}
			}(busID, childCtx)
		}

		for busID, cancelBus := range managed {
			if _, ok := desired[busID]; ok {
				continue
			}
			cancelBus()
			s.releaseBusID(busID)
			delete(managed, busID)
		}

		for _, busID := range attachedBusIDs {
			if _, ok := desired[busID]; ok {
				continue
			}
			if _, ok := managed[busID]; ok {
				continue
			}
			s.releaseBusID(busID)
		}

		lastError = ""
		return nil
	}

	if err := reconcile(); err != nil {
		lastError = err.Error()
		log.Printf("heartbeat failed: %v", err)
	}

	for {
		select {
		case <-ctx.Done():
			for busID, cancelBus := range managed {
				cancelBus()
				s.releaseBusID(busID)
			}
			return nil
		case <-ticker.C:
			if err := reconcile(); err != nil {
				lastError = err.Error()
				log.Printf("heartbeat failed: %v", err)
			}
		}
	}
}

func (s *Service) serveConfigured(
	ctx context.Context,
	cancel context.CancelFunc,
	busIDs []string,
) error {
	errCh := make(chan error, len(busIDs))
	var wg sync.WaitGroup

	for _, busID := range busIDs {
		busID := busID
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.serveBusID(ctx, busID); err != nil && !errors.Is(err, context.Canceled) {
				errCh <- fmt.Errorf("%s: %w", busID, err)
				cancel()
			}
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case err := <-errCh:
		<-done
		return err
	}

	select {
	case err := <-errCh:
		return err
	default:
		return nil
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

func (s *Service) serveBusID(ctx context.Context, busID string) error {
	for {
		log.Printf("holding %s", busID)
		err := s.Hold(ctx, busID)
		if err == nil || errors.Is(err, context.Canceled) || ctx.Err() != nil {
			return nil
		}

		log.Printf("hold for %s failed: %v", busID, err)

		timer := time.NewTimer(s.config.RetryDelay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}

func minDuration(left, right time.Duration) time.Duration {
	if left < right {
		return left
	}
	return right
}

func stringsContains(value, needle string) bool {
	return strings.Index(value, needle) >= 0
}

func (s *Service) releaseBusID(busID string) {
	releaseCtx, releaseCancel := context.WithTimeout(context.Background(), 20*time.Second)
	err := s.Release(releaseCtx, busID)
	releaseCancel()
	if err != nil && !errors.Is(err, os.ErrNotExist) && !stringsContains(err.Error(), "state for "+busID+" not found") {
		log.Printf("release for %s failed: %v", busID, err)
	}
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
	if err := s.importer.Detach(ctx, attach); err != nil && !isMissingImportedPort(err) {
		log.Printf("best-effort detach for %s failed: %v", attach.BusID, err)
	}
}

func (s *Service) releaseLease(ctx context.Context, busID, leaseID string) {
	if _, err := s.api.ReleaseLease(ctx, protocol.LeaseReleaseRequest{
		BusID:    busID,
		ClientID: s.config.ClientID,
		LeaseID:  leaseID,
	}); err != nil && !stringsContains(strings.ToLower(err.Error()), "lease not found") {
		log.Printf("best-effort lease release for %s failed: %v", busID, err)
	}
}

func isMissingImportedPort(err error) bool {
	return err != nil && stringsContains(strings.ToLower(err.Error()), "no imported usbip port found")
}
