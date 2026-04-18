package protocol

type Device struct {
	BusID        string       `json:"busid"`
	DeviceID     string       `json:"device_id,omitempty"`
	VendorID     string       `json:"vendor_id,omitempty"`
	ProductID    string       `json:"product_id,omitempty"`
	Description  string       `json:"description"`
	Manufacturer string       `json:"manufacturer,omitempty"`
	ProductName  string       `json:"product_name,omitempty"`
	SerialNumber string       `json:"serial_number,omitempty"`
	Driver       string       `json:"driver,omitempty"`
	USBClass     string       `json:"usb_class,omitempty"`
	Shared       bool         `json:"shared"`
	Lease        *DeviceLease `json:"lease,omitempty"`
}

type ListDevicesResponse struct {
	Devices []Device   `json:"devices"`
	Server  ServerInfo `json:"server"`
}

type LeaseAcquireRequest struct {
	BusID          string `json:"busid"`
	ClientID       string `json:"client_id"`
	ClientName     string `json:"client_name,omitempty"`
	ClientPlatform string `json:"client_platform,omitempty"`
	TTLSeconds     int    `json:"ttl_seconds,omitempty"`
}

type LeaseReleaseRequest struct {
	BusID    string `json:"busid,omitempty"`
	ClientID string `json:"client_id,omitempty"`
	LeaseID  string `json:"lease_id,omitempty"`
}

type DeviceLease struct {
	BusID          string `json:"busid"`
	ClientID       string `json:"client_id"`
	ClientName     string `json:"client_name,omitempty"`
	ClientPlatform string `json:"client_platform,omitempty"`
	LeaseID        string `json:"lease_id"`
	ExpiresAt      string `json:"expires_at"`
}

type AttachTarget struct {
	BusID     string `json:"busid"`
	Host      string `json:"host"`
	Port      int    `json:"port"`
	Transport string `json:"transport"`
}

type LeaseAcquireResponse struct {
	Attach AttachTarget `json:"attach"`
	Device Device       `json:"device"`
	Lease  DeviceLease  `json:"lease"`
}

type LeaseReleaseResponse struct {
	BusID    string `json:"busid"`
	Released bool   `json:"released"`
}

type ServerInfo struct {
	LeaseTTLSeconds int      `json:"lease_ttl_seconds"`
	Supports        []string `json:"supports"`
	USBIPPort       int      `json:"usbip_port"`
}

type ServerStateResponse struct {
	Server   ServerInfo    `json:"server"`
	Sessions []DeviceLease `json:"sessions"`
}

type ClientHeartbeatRequest struct {
	AttachedBusIDs []string `json:"attached_busids"`
	ClientID       string   `json:"client_id"`
	ClientName     string   `json:"client_name,omitempty"`
	ClientPlatform string   `json:"client_platform,omitempty"`
	Hostname       string   `json:"hostname,omitempty"`
	LastError      string   `json:"last_error,omitempty"`
}

type ClientHeartbeatResponse struct {
	AssignedBusIDs []string `json:"assigned_busids"`
	Generation     int      `json:"generation"`
}
