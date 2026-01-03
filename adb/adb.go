package adb

import (
	"fmt"
	"os/exec"
	"strings"
)

func PollAndroidDevices() ([]string, error) {
	// Looks for environment variable absolute path
	adb, err := exec.LookPath("adb")
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	// Pass arguments along with the proccess execution
	cmd := exec.Command(adb, "devices")

	// .Output() runs the command and waits for it to exit, and get the output
	out, err := cmd.Output()
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	udids := getDeviceUDIDs(string(out))

	return udids, nil
}

func getDeviceUDIDs(out string) []string {
	udids := make([]string, 0)

	for _, line := range strings.Split(out, "\n") {
		// Skip header line
		if(strings.HasPrefix(line, "List of devices attached")) {
			continue
		}

		fields := strings.Fields(line) // Splits line based on one or more whitespace

		// Make sure that line is not empty
		if(len(fields) < 2) {
			continue
		} 

		udid := fields[0]
		perm := strings.Fields(line)[1]

		// If and only if the device is connected, then add it to udids
		if(perm == "device") {
			udids = append(udids, udid)
		}
	}

	return udids
}