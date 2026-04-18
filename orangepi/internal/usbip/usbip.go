package usbip

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"remote-usb/internal/protocol"
)

var headerPattern = regexp.MustCompile(`^\-\s+busid\s+([^\s]+)\s+\(([0-9a-fA-F]{4}):([0-9a-fA-F]{4})\)`)

type Runner struct {
	Binary string
}

func NewRunner() *Runner {
	return &Runner{Binary: "usbip"}
}

func (r *Runner) ListLocal(ctx context.Context) ([]protocol.Device, error) {
	cmd := exec.CommandContext(ctx, r.Binary, "list", "-l")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("usbip list -l: %w", err)
	}

	return parseListLocal(out), nil
}

func (r *Runner) Bind(ctx context.Context, busID string) error {
	cmd := exec.CommandContext(ctx, r.Binary, "bind", "--busid", busID)
	out, err := cmd.CombinedOutput()
	if err != nil {
		trimmed := strings.TrimSpace(string(out))
		if strings.Contains(trimmed, "already exported") || strings.Contains(trimmed, "already bound") {
			return nil
		}
		return fmt.Errorf("usbip bind %s failed: %w: %s", busID, err, trimmed)
	}

	return nil
}

func (r *Runner) Unbind(ctx context.Context, busID string) error {
	cmd := exec.CommandContext(ctx, r.Binary, "unbind", "--busid", busID)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("usbip unbind %s failed: %w: %s", busID, err, strings.TrimSpace(string(out)))
	}

	return nil
}

func (r *Runner) Attach(ctx context.Context, host, busID string) error {
	cmd := exec.CommandContext(ctx, r.Binary, "attach", "--remote", host, "--busid", busID)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("usbip attach %s/%s failed: %w: %s", host, busID, err, strings.TrimSpace(string(out)))
	}

	return nil
}

func parseListLocal(out []byte) []protocol.Device {
	scanner := bufio.NewScanner(bytes.NewReader(out))
	var devices []protocol.Device
	var current *protocol.Device

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if matches := headerPattern.FindStringSubmatch(line); len(matches) == 4 {
			device := protocol.Device{
				BusID:       matches[1],
				VendorID:    strings.ToLower(matches[2]),
				ProductID:   strings.ToLower(matches[3]),
				Description: "unknown",
				Shared:      isShared(matches[1]),
			}
			applySysfsMetadata(&device)
			devices = append(devices, device)
			current = &devices[len(devices)-1]
			continue
		}

		if current != nil && strings.HasPrefix(line, "-") {
			current.Description = strings.TrimSpace(strings.TrimPrefix(line, "-"))
		}
	}

	return devices
}

func isShared(busID string) bool {
	driverName, err := driverName(busID)
	if err != nil {
		return false
	}

	return driverName == "usbip-host"
}

func applySysfsMetadata(device *protocol.Device) {
	device.Manufacturer = readSysfsText(device.BusID, "manufacturer")
	device.ProductName = readSysfsText(device.BusID, "product")
	device.SerialNumber = readSysfsText(device.BusID, "serial")
	device.USBClass = readSysfsText(device.BusID, "bDeviceClass")
	device.DeviceID = readSysfsText(device.BusID, "devpath")

	if driver, err := driverName(device.BusID); err == nil {
		device.Driver = driver
	}

	if device.Description == "unknown" {
		switch {
		case device.Manufacturer != "" && device.ProductName != "":
			device.Description = fmt.Sprintf("%s %s", device.Manufacturer, device.ProductName)
		case device.ProductName != "":
			device.Description = device.ProductName
		case device.Manufacturer != "":
			device.Description = device.Manufacturer
		}
	}
}

func driverName(busID string) (string, error) {
	resolvedPath, err := filepath.EvalSymlinks(filepath.Join("/sys/bus/usb/devices", busID, "driver"))
	if err != nil {
		return "", err
	}

	info, err := os.Stat(resolvedPath)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("driver path not found for %s", busID)
	}

	return filepath.Base(resolvedPath), nil
}

func readSysfsText(busID, name string) string {
	raw, err := os.ReadFile(filepath.Join("/sys/bus/usb/devices", busID, name))
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(raw))
}
