package config

import "testing"

func TestEmailAddress(t *testing.T) {
	t.Setenv("NOTIFY_EMAIL", "")
	if got := EmailAddress(); got != "student@example.com" {
		t.Errorf("EmailAddress() = %q, want student@example.com", got)
	}
	t.Setenv("NOTIFY_EMAIL", "anna@example.com")
	if got := EmailAddress(); got != "anna@example.com" {
		t.Errorf("EmailAddress() = %q, want anna@example.com", got)
	}
}

func TestDeviceID(t *testing.T) {
	t.Setenv("NOTIFY_DEVICE_ID", "")
	if got := DeviceID(); got != "device-42" {
		t.Errorf("DeviceID() = %q, want device-42", got)
	}
	t.Setenv("NOTIFY_DEVICE_ID", "device-7")
	if got := DeviceID(); got != "device-7" {
		t.Errorf("DeviceID() = %q, want device-7", got)
	}
}
