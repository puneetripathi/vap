package appium

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"vzdh-automation-scheduler/types"
)

func RunAppiumInstance(d types.Device, debug bool) *exec.Cmd  {
	fmt.Printf("Starting appium instance for %v at port: %v\n",d.UDID, d.AppiumPort)
	apm, err := exec.LookPath("appium")
	if err != nil {
		fmt.Println(err)
		return nil
	}

	cmd := exec.Command(
		apm,
		"--address", "127.0.0.1",
		"--port", strconv.FormatInt(int64(d.AppiumPort), 10),
		"--log", "appium.log",
		"--log-level", "debug",
		"--use-driver", "uiautomator2",
	)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Println(err)
		return nil
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		fmt.Println(err)
		return nil
	}

	if err := cmd.Start(); err != nil {
		fmt.Println(err)
		return nil
	}

	// MUST be goroutines
		go io.Copy(os.Stdout, stdout)
		go io.Copy(os.Stderr, stderr)

	return cmd
}