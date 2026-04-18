package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"remote-usb/internal/protocol"
	"remote-usb/internal/usbip"
)

type Options struct {
	AdvertiseHost string
	LeaseTTL      time.Duration
	USBIPPort     int
}

type Server struct {
	advertiseHost string
	leases        *leaseManager
	leaseTTL      time.Duration
	usb           *usbip.Runner
	usbipPort     int
}

func New(options Options) *Server {
	leaseTTL := options.LeaseTTL
	if leaseTTL <= 0 {
		leaseTTL = defaultLeaseTTL
	}
	usbipPort := options.USBIPPort
	if usbipPort <= 0 {
		usbipPort = 3240
	}

	return &Server{
		advertiseHost: options.AdvertiseHost,
		leases:        newLeaseManager(leaseTTL),
		leaseTTL:      leaseTTL,
		usb:           usbip.NewRunner(),
		usbipPort:     usbipPort,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/api/v1/devices", s.handleDevices)
	mux.HandleFunc("/api/v1/export", s.handleExport)
	mux.HandleFunc("/api/v1/unexport", s.handleUnexport)
	mux.HandleFunc("/api/v1/leases", s.handleLeases)
	mux.HandleFunc("/api/v1/server", s.handleServerState)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleDevices(w http.ResponseWriter, r *http.Request) {
	devices, err := s.listDevices(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, protocol.ListDevicesResponse{
		Devices: devices,
		Server:  s.serverInfo(),
	})
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req protocol.ExportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.BusID == "" {
		writeError(w, http.StatusBadRequest, errors.New("busid is required"))
		return
	}

	if err := s.bindDevice(r.Context(), req.BusID); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, protocol.ExportResponse{
		BusID:    req.BusID,
		Exported: true,
	})
}

func (s *Server) handleUnexport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req protocol.ExportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.BusID == "" {
		writeError(w, http.StatusBadRequest, errors.New("busid is required"))
		return
	}

	if err := s.unbindDevice(r.Context(), req.BusID); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, protocol.UnexportResponse{
		BusID:    req.BusID,
		Exported: false,
	})
}

func (s *Server) handleLeases(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, protocol.ServerStateResponse{
			Server:   s.serverInfo(),
			Sessions: s.leases.snapshot(time.Now()),
		})
	case http.MethodPost:
		s.handleAcquireLease(w, r)
	case http.MethodDelete:
		s.handleReleaseLease(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleServerState(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, protocol.ServerStateResponse{
		Server:   s.serverInfo(),
		Sessions: s.leases.snapshot(time.Now()),
	})
}

func (s *Server) handleAcquireLease(w http.ResponseWriter, r *http.Request) {
	var req protocol.LeaseAcquireRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.BusID == "" || req.ClientID == "" {
		writeError(w, http.StatusBadRequest, errors.New("busid and client_id are required"))
		return
	}

	device, err := s.findDevice(r.Context(), req.BusID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if !device.Shared {
		if err := s.bindDevice(r.Context(), req.BusID); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
	}

	lease, err := s.leases.acquire(time.Now(), req)
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}

	device, err = s.findDevice(r.Context(), req.BusID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	device.Lease = &lease

	writeJSON(w, http.StatusOK, protocol.LeaseAcquireResponse{
		Attach: protocol.AttachTarget{
			BusID:     req.BusID,
			Host:      s.resolveAttachHost(r),
			Port:      s.usbipPort,
			Transport: "usbip",
		},
		Device: device,
		Lease:  lease,
	})
}

func (s *Server) handleReleaseLease(w http.ResponseWriter, r *http.Request) {
	var req protocol.LeaseReleaseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.BusID == "" && req.LeaseID == "" {
		writeError(w, http.StatusBadRequest, errors.New("busid or lease_id is required"))
		return
	}

	lease, ok := s.leases.release(time.Now(), req)
	if !ok {
		writeError(w, http.StatusNotFound, errors.New("lease not found"))
		return
	}
	if err := s.unbindDevice(r.Context(), lease.BusID); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, protocol.LeaseReleaseResponse{
		BusID:    lease.BusID,
		Released: true,
	})
}

func (s *Server) listDevices(ctx context.Context) ([]protocol.Device, error) {
	s.cleanupExpiredLeases(ctx)

	devices, err := s.withTimeoutDevices(ctx, 10*time.Second, s.usb.ListLocal)
	if err != nil {
		return nil, err
	}

	leases := s.leases.byBusID(time.Now())
	for index := range devices {
		if lease, ok := leases[devices[index].BusID]; ok {
			devices[index].Lease = &lease
		}
	}

	slices.SortFunc(devices, func(left, right protocol.Device) int {
		return compareStrings(left.BusID, right.BusID)
	})

	return devices, nil
}

func (s *Server) findDevice(ctx context.Context, busID string) (protocol.Device, error) {
	devices, err := s.listDevices(ctx)
	if err != nil {
		return protocol.Device{}, err
	}
	for _, device := range devices {
		if device.BusID == busID {
			return device, nil
		}
	}
	return protocol.Device{}, fmt.Errorf("device %s not found", busID)
}

func (s *Server) bindDevice(ctx context.Context, busID string) error {
	s.cleanupExpiredLeases(ctx)
	return s.withTimeoutErr(ctx, 15*time.Second, func(inner context.Context) error {
		return s.usb.Bind(inner, busID)
	})
}

func (s *Server) unbindDevice(ctx context.Context, busID string) error {
	return s.withTimeoutErr(ctx, 15*time.Second, func(inner context.Context) error {
		return s.usb.Unbind(inner, busID)
	})
}

func (s *Server) cleanupExpiredLeases(ctx context.Context) {
	for _, lease := range s.leases.cleanupExpired(time.Now()) {
		_ = s.unbindDevice(ctx, lease.BusID)
	}
}

func (s *Server) resolveAttachHost(r *http.Request) string {
	if s.advertiseHost != "" {
		return s.advertiseHost
	}
	host := r.Host
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		host = parsedHost
	}
	if host == "" {
		return "127.0.0.1"
	}
	return strings.Trim(host, "[]")
}

func (s *Server) serverInfo() protocol.ServerInfo {
	return protocol.ServerInfo{
		LeaseTTLSeconds: int(s.leaseTTL / time.Second),
		Supports: []string{
			"usbip-export",
			"device-leases",
			"windows-client-prepare",
		},
		USBIPPort: s.usbipPort,
	}
}

func (s *Server) withTimeoutDevices(ctx context.Context, timeout time.Duration, fn func(context.Context) ([]protocol.Device, error)) ([]protocol.Device, error) {
	inner, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return fn(inner)
}

func (s *Server) withTimeoutErr(ctx context.Context, timeout time.Duration, fn func(context.Context) error) error {
	inner, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return fn(inner)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
