package main

import (
	"errors"
	"os/exec"
	"strings"
)

func main() {
	ssid, err := currentSSID()
	if err != nil {
		return
	}

	println("Current SSID:", ssid)
}
func currentSSID() (string, error) {
	out, err := exec.Command(
		"nmcli",
		"-t",
		"-f", "ACTIVE,SSID",
		"device", "wifi", "list",
	).Output()

	if err != nil {
		return "", err
	}

	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "yes:") {
			ssid := strings.TrimPrefix(line, "yes:")
			if ssid != "" {
				return ssid, nil
			}
		}
	}

	return "", errors.New("not connected to any network")
}
