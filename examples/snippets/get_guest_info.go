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

	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Please specify guest userid")
		os.Exit(1)
	}
	userid := os.Args[1]

	result, err := client.GetGuestInfo(userid)
	if feilong.IsNotFound(err) {
		fmt.Fprintf(os.Stderr, "Guest %s does not exist or is not managed by Feilong\n", userid)
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	fmt.Printf("Information for %s:\n", userid)
	fmt.Printf("  Maximum memory: %d KiB\n", result.Output.MaxMemKB)
	fmt.Printf("  Number of CPUs: %d\n", result.Output.NumCPUs)
	fmt.Printf("  CPU time: %d µs\n", result.Output.CPUTimeMuSec)
	fmt.Printf("  Power state: %s\n", result.Output.PowerState)
	fmt.Printf("  Current memory: %d KiB\n", result.Output.MemKB)
	fmt.Printf("  Number of online CPUs: %d\n", result.Output.OnlineCPUNum)
	fmt.Printf("  Operating system and distribution: %s\n", result.Output.OSDistro)
	fmt.Printf("  Kernel information: %s\n", result.Output.KernelInfo)
}
