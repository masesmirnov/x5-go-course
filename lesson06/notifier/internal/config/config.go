package config

import "os"

func EmailAddress() string {
	if v := os.Getenv("NOTIFY_EMAIL"); v != "" {
		return v
	}
	return "student@example.com"
}

func DeviceID() string {
	if v := os.Getenv("NOTIFY_DEVICE_ID"); v != "" {
		return v
	}
	return "device-42"
}
