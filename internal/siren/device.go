package siren

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"minesentry/internal/store"
)

// Sentinel errors raised by the device registry.
var (
	ErrDeviceNotFound = errors.New("siren: device not found")
	ErrDuplicateCode  = errors.New("siren: duplicate device code")
)

const deviceFile = "devices.json"

// Device is one installed siren unit.
type Device struct {
	ID        string    `json:"id"`
	MineID    string    `json:"mine_id"`
	Code      string    `json:"code"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
}

// DeviceRegistry keeps siren devices durable per mining area.
type DeviceRegistry struct {
	store   *store.FileStore
	devices []Device
}

// NewDeviceRegistry loads or creates the device registry.
func NewDeviceRegistry(root string) (*DeviceRegistry, error) {
	fs := store.New(root)
	if err := fs.EnsureDir("."); err != nil {
		return nil, err
	}
	r := &DeviceRegistry{store: fs}
	if err := r.load(); err != nil {
		return nil, err
	}
	return r, nil
}

// Create registers a siren device.
func (r *DeviceRegistry) Create(mineID, code string) (Device, error) {
	if _, ok := r.ByCode(code); ok {
		return Device{}, ErrDuplicateCode
	}
	device := Device{
		ID:        uuid.NewString(),
		MineID:    mineID,
		Code:      code,
		Enabled:   true,
		CreatedAt: time.Now().UTC(),
	}
	r.devices = append(r.devices, device)
	if err := r.save(); err != nil {
		return Device{}, err
	}
	return device, nil
}

// ByCode returns a device by code.
func (r *DeviceRegistry) ByCode(code string) (Device, bool) {
	for _, device := range r.devices {
		if device.Code == code {
			return device, true
		}
	}
	return Device{}, false
}

// Pick returns the first enabled device of a mining area.
func (r *DeviceRegistry) Pick(mineID string) (Device, bool) {
	for _, device := range r.devices {
		if device.MineID == mineID && device.Enabled {
			return device, true
		}
	}
	return Device{}, false
}

// List returns every device of a mining area.
func (r *DeviceRegistry) List(mineID string) []Device {
	var out []Device
	for _, device := range r.devices {
		if device.MineID == mineID {
			out = append(out, device)
		}
	}
	return out
}

// All returns every siren device in registration order.
func (r *DeviceRegistry) All() []Device {
	out := make([]Device, len(r.devices))
	copy(out, r.devices)
	return out
}

// SetEnabled toggles a device between enabled and disabled.
func (r *DeviceRegistry) SetEnabled(id string, enabled bool) error {
	index := -1
	for i, device := range r.devices {
		if device.ID == id {
			index = i
			break
		}
	}
	if index < 0 {
		return ErrDeviceNotFound
	}
	r.devices[index].Enabled = enabled
	return r.save()
}

// Count reports how many devices exist.
func (r *DeviceRegistry) Count() int {
	return len(r.devices)
}

func (r *DeviceRegistry) load() error {
	var rows []Device
	err := r.store.ReadJSON(deviceFile, &rows)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	r.devices = rows
	return nil
}

func (r *DeviceRegistry) save() error {
	return r.store.WriteJSON(deviceFile, r.devices)
}
