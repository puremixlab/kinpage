package remoteworkspace

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const pairingLifetime = 5 * time.Minute
const maxDevices = 64

type Device struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Relay    string    `json:"relay"`
	PairedAt time.Time `json:"pairedAt"`
}

type Pairing struct {
	Link      string
	ExpiresAt time.Time
}

type pairingOffer struct {
	digest  string
	expires time.Time
}

func (h *Host) NewPairing() (Pairing, error) {
	code, err := newKey()
	if err != nil {
		return Pairing{}, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.connected {
		return Pairing{}, errors.New("relay is offline")
	}
	expires := time.Now().Add(pairingLifetime)
	h.offer = pairingOffer{digest: keyID(code), expires: expires}
	q := url.Values{"v": {"1"}, "relay": {h.config.Server}, "host": {keyID(relayKey(h.config.Token, h.config.Server))}, "code": {code}}
	return Pairing{Link: "kinpage://pair?" + q.Encode(), ExpiresAt: expires}, nil
}

func deviceID(origin, credential string) string { return keyID(origin + "\x00" + credential) }

func (h *Host) authorized(origin, credential string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.config.Server == origin && h.hasDeviceLocked(deviceID(origin, credential))
}

func (h *Host) hasDeviceLocked(id string) bool {
	return slices.ContainsFunc(h.devices, func(device Device) bool { return device.ID == id })
}

func (h *Host) pair(origin, hostID string, req request) response {
	var input struct {
		Name string `json:"name"`
		Code string `json:"code"`
	}
	if len(req.Body) > maxPairBody || json.Unmarshal(req.Body, &input) != nil {
		return frameError(req.ID, http.StatusBadRequest, "invalid_pairing_code")
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || len(input.Name) > 160 || !utf8.ValidString(input.Name) || strings.IndexFunc(input.Name, unicode.IsControl) >= 0 {
		return frameError(req.ID, http.StatusBadRequest, "invalid_device_name")
	}
	device := Device{ID: deviceID(origin, req.Credential), Name: input.Name, Relay: origin, PairedAt: time.Now().UTC()}
	h.mu.Lock()
	status, code, created := h.acceptDeviceLocked(input.Code, device)
	h.mu.Unlock()
	if code != "" {
		return frameError(req.ID, status, code)
	}
	if created {
		h.notify()
	}
	id, err := h.workspaceID()
	if err != nil {
		return frameError(req.ID, http.StatusInternalServerError, "library_unavailable")
	}
	body, _ := json.Marshal(map[string]string{"hostId": hostID, "desktopId": id, "name": h.name})
	return response{ID: req.ID, Status: status, Body: body}
}

func (h *Host) acceptDeviceLocked(code string, device Device) (int, string, bool) {
	if h.config.Server != device.Relay {
		return http.StatusServiceUnavailable, "desktop_offline", false
	}
	if h.hasDeviceLocked(device.ID) {
		return http.StatusOK, "", false
	}
	if !keyPattern.MatchString(code) || !time.Now().Before(h.offer.expires) ||
		subtle.ConstantTimeCompare([]byte(h.offer.digest), []byte(keyID(code))) != 1 {
		return http.StatusForbidden, "invalid_pairing_code", false
	}
	if len(h.devices) >= maxDevices {
		return http.StatusConflict, "too_many_devices", false
	}
	next := append(slices.Clone(h.devices), device)
	if err := writeDevices(h.root, next); err != nil {
		return http.StatusInternalServerError, "library_unavailable", false
	}
	h.devices, h.offer = next, pairingOffer{}
	return http.StatusCreated, "", true
}

func (h *Host) Revoke(id string) error {
	h.mu.Lock()
	index := slices.IndexFunc(h.devices, func(device Device) bool { return device.ID == id })
	if index < 0 {
		h.mu.Unlock()
		return nil
	}
	next := slices.Delete(slices.Clone(h.devices), index, index+1)
	err := writeDevices(h.root, next)
	if err == nil {
		h.devices = next
	}
	h.mu.Unlock()
	if err == nil {
		h.notify()
	}
	return err
}

func devicesPath(root string) string {
	return filepath.Join(root, "integrations", "remote", "devices.json")
}

func readDevices(root string) ([]Device, error) {
	path := devicesPath(root)
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > 128<<10 {
		return nil, errors.New("invalid remote device store")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	actual, err := file.Stat()
	if err != nil || !os.SameFile(info, actual) {
		return nil, errors.New("remote device store changed")
	}
	data, err := io.ReadAll(io.LimitReader(file, 128<<10))
	if err != nil {
		return nil, err
	}
	var devices []Device
	if err := json.Unmarshal(data, &devices); err != nil {
		return nil, err
	}
	return devices, nil
}

func writeDevices(root string, devices []Device) error {
	path := devicesPath(root)
	file, err := os.CreateTemp(filepath.Dir(path), ".devices-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(devices)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	return os.Rename(file.Name(), path)
}
