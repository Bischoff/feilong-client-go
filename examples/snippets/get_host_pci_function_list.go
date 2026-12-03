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

	result, err := client.GetHostPCIFunctionList()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	for _, pcif := range result.Output {
		fmt.Printf("PCIF:                %s\n", pcif.PCIF)
		fmt.Printf("Status:              %s\n", pcif.Status)
		fmt.Printf("UserId:              %s\n", pcif.UserId)
		fmt.Printf("State:               %s\n", pcif.State)
		fmt.Printf("Type:                %s\n", pcif.Type)
		fmt.Println()
	}
}
