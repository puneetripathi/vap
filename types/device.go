package types

import "os/exec"

type Device struct {
	UDID        string
	IP          string
	ExposedPort int
	AppiumPort  int
	DeviceType  string
	Cmd         *exec.Cmd
}
