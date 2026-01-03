package main

import (
	"fmt"
	"time"
	"vzdh-automation-scheduler/adb"
	"vzdh-automation-scheduler/appium"
	"vzdh-automation-scheduler/proxy"
	"vzdh-automation-scheduler/types"
)

func main() {
	devices := make(map[string]types.Device, 0)

	fmt.Println("Starting device listeners...")

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
	    udids, err := adb.PollAndroidDevices()
	    if err != nil {
	        fmt.Println("There was an issue fetching android devices:", err)
	        continue
	    }

	    for _, udid := range udids {
	        if _, exists := devices[udid]; !exists {
	            devices[udid] = types.Device{
	                UDID:       udid,
	                IP:     "127.0.0.1",
	                AppiumPort:       4723,
					ExposedPort: 6970,
	                DeviceType: "android",
	            }

				// Every new device start an appium instance
				appium.RunAppiumInstance(devices[udid], false)
				
				// Map the appium server instance to reverse proxy
				proxy.StartReverseProxy(devices[udid], false)

				fmt.Printf("%v -> %v\n", devices[udid].ExposedPort, devices[udid].AppiumPort)
	        }
	    }
	}
}