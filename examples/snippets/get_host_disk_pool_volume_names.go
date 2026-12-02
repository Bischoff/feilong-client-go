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

const lineFormat = "%-20s %s\n"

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

	result, err := client.GetHostDiskPoolVolumeNames(pool)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	fmt.Printf(lineFormat, "Pool", "Volumes")
	for pool, vol := range result.Output {
		fmt.Printf(lineFormat, pool, vol.DiskPoolVolumes)
	}
}
