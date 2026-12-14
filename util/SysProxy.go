package util

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	internetSettingsKey = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`
	proxyRecoveryKey    = `Software\ElmoTracker\Capture`
	proxyRecoveryValue  = "ProxyRecoveryV1"
)

var (
	ErrProxyInUse       = errors.New("CAPTURE_PROXY_IN_USE")
	ErrProxyRecovery    = errors.New("CAPTURE_PROXY_RECOVERY_FAILED")
	internetSetOption   = windows.NewLazySystemDLL("wininet.dll").NewProc("InternetSetOptionW")
)

type proxySettings struct {
	Server       string
	ServerExists bool
	Enabled      uint32
	EnableExists bool
}

type proxyRecovery struct {
	Port         int
	Original     proxySettings
	Transition   bool
}

func (r proxyRecovery) installed() proxySettings {
	return proxySettings{Server: fmt.Sprintf("127.0.0.1:%d", r.Port), ServerExists: true, Enabled: 1, EnableExists: true}
}

func (r proxyRecovery) intermediate() proxySettings {
	settings := r.Original
	settings.Server = r.installed().Server
	settings.ServerExists = true
	return settings
}

func (r proxyRecovery) owns(current proxySettings) bool {
	return current == r.installed() || (r.Transition && current == r.intermediate())
}

// ProxyLease serializes capture and recovery across app copies for this user.
// Windows releases the exclusive file handle if the process exits abruptly.
type ProxyLease struct {
	lock windows.Handle
}

func AcquireProxyLease() (*ProxyLease, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, ErrProxyRecovery
	}
	dir := filepath.Join(cache, "ElmoTracker")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, ErrProxyRecovery
	}
	path, err := windows.UTF16PtrFromString(filepath.Join(dir, "capture-proxy.lock"))
	if err != nil {
		return nil, ErrProxyRecovery
	}
	lock, err := windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		return nil, ErrProxyInUse
	}
	if err != nil {
		return nil, ErrProxyRecovery
	}
	return &ProxyLease{lock: lock}, nil
}

func (p *ProxyLease) Close() {
	_ = windows.CloseHandle(p.lock)
}

func readProxySettings(key registry.Key) (proxySettings, error) {
	var settings proxySettings
	server, kind, err := key.GetStringValue("ProxyServer")
	if err == nil && kind == registry.SZ {
		settings.Server, settings.ServerExists = server, true
	} else if !errors.Is(err, registry.ErrNotExist) {
		return settings, ErrProxyRecovery
	}
	enabled, kind, err := key.GetIntegerValue("ProxyEnable")
	if err == nil && kind == registry.DWORD {
		settings.Enabled, settings.EnableExists = uint32(enabled), true
	} else if !errors.Is(err, registry.ErrNotExist) {
		return settings, ErrProxyRecovery
	}
	return settings, nil
}

func deleteProxyValue(key registry.Key, name string) error {
	if err := key.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return ErrProxyRecovery
	}
	return nil
}

func writeProxyRecovery(key registry.Key, record proxyRecovery) error {
	data, err := json.Marshal(record)
	if err != nil || key.SetBinaryValue(proxyRecoveryValue, data) != nil {
		return ErrProxyRecovery
	}
	return nil
}

func withProxyKeys(action func(settings, recovery registry.Key) error) error {
	const access = registry.QUERY_VALUE | registry.SET_VALUE
	settings, err := registry.OpenKey(registry.CURRENT_USER, internetSettingsKey, access)
	if err != nil {
		return ErrProxyRecovery
	}
	defer settings.Close()
	recovery, _, err := registry.CreateKey(registry.CURRENT_USER, proxyRecoveryKey, access)
	if err != nil {
		return ErrProxyRecovery
	}
	defer recovery.Close()
	return action(settings, recovery)
}

func notifyProxyChanged() {
	const settingsChanged = 39
	const refresh = 37
	if internetSetOption.Find() == nil {
		internetSetOption.Call(0, settingsChanged, 0, 0)
		internetSetOption.Call(0, refresh, 0, 0)
	}
}

// Recover only restores the exact proxy pair recorded during this capture. An
// unrecognized pair belongs to Windows or another tool and is left alone.
func (p *ProxyLease) Recover() error {
	return withProxyKeys(func(key, journal registry.Key) error {
		data, _, err := journal.GetBinaryValue(proxyRecoveryValue)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		var record proxyRecovery
		if err != nil || json.Unmarshal(data, &record) != nil || record.Port < 1024 || record.Port > 65535 {
			return ErrProxyRecovery
		}
		current, err := readProxySettings(key)
		if err != nil {
			return err
		}
		if current == record.Original || !record.owns(current) {
			return deleteProxyValue(journal, proxyRecoveryValue)
		}
		record.Transition = true
		if err := writeProxyRecovery(journal, record); err != nil {
			return err
		}
		if current == record.installed() && current != record.intermediate() {
			if record.Original.EnableExists {
				if err := key.SetDWordValue("ProxyEnable", record.Original.Enabled); err != nil {
					return ErrProxyRecovery
				}
			} else if err := deleteProxyValue(key, "ProxyEnable"); err != nil {
				return err
			}
		}
		current, err = readProxySettings(key)
		if err != nil {
			return err
		}
		if current == record.intermediate() {
			if record.Original.ServerExists {
				if err := key.SetStringValue("ProxyServer", record.Original.Server); err != nil {
					return ErrProxyRecovery
				}
			} else if err := deleteProxyValue(key, "ProxyServer"); err != nil {
				return err
			}
		}
		notifyProxyChanged()
		return deleteProxyValue(journal, proxyRecoveryValue)
	})
}

func (p *ProxyLease) Enable(listener net.Listener) error {
	_, portText, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		return ErrProxyRecovery
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1024 || port > 65535 {
		return ErrProxyRecovery
	}
	return withProxyKeys(func(key, journal registry.Key) error {
		original, err := readProxySettings(key)
		if err != nil {
			return err
		}
		record := proxyRecovery{Port: port, Original: original, Transition: true}
		if original.Server == record.installed().Server {
			return ErrProxyRecovery
		}
		if err := writeProxyRecovery(journal, record); err != nil {
			return err
		}
		if key.SetStringValue("ProxyServer", record.installed().Server) != nil || key.SetDWordValue("ProxyEnable", 1) != nil {
			return ErrProxyRecovery
		}
		record.Transition = false
		if err := writeProxyRecovery(journal, record); err != nil {
			return err
		}
		notifyProxyChanged()
		return nil
	})
}
