/**
  Copyright Contributors to the Feilong Project.

  SPDX-License-Identifier: Apache-2.0
**/

package main

import (
	"fmt"
	"os"

	"github.com/Bischoff/feilong-client-go"
)

func main() {
	connector := os.Getenv("ZVM_CONNECTOR")
	if connector == "" {
		fmt.Fprintln(os.Stderr, "Please define variable $ZVM_CONNECTOR")
		os.Exit(1)
	}
	client := feilong.NewClient(&connector, nil)

	adminToken := os.Getenv("ZVM_ADMIN_TOKEN")
	if adminToken != "" {
		err := client.CreateToken(adminToken)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
	}

	var pool *string = nil
	if len(os.Args) == 2 {
		// e.g. "ECKD:VMPOOL"
		pool = &os.Args[1]
	}

	result, err := client.GetHostDiskPoolDetails(pool)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	for p, l := range result.Output {
		fmt.Printf("Pool %s:\n\n", p)
		for _, volume := range l {
			fmt.Printf("Volume name:         %s\n", volume.VolumeName)
			fmt.Printf("Device type:         %s\n", volume.DeviceType)
			fmt.Printf("Start cylinder:      %s\n", volume.StartCylinder)
			fmt.Printf("Free size:           %d\n", volume.FreeSize)
			fmt.Printf("DASD group:          %s\n", volume.DASDGroup)
			fmt.Printf("Region name:         %s\n\n", volume.RegionName)
		}
	}
}
