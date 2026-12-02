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

	yes := true
	volumeConnectorParams := feilong.GetVolumeConnectorParams {
		Reserve: &yes,
	}
	result, err := client.GetVolumeConnector(userid, &volumeConnectorParams)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	fmt.Printf("Connection info for %s:\n", userid)
	for _, fcp := range result.Output.FCP {
		fmt.Printf("  FCP: %s\n", fcp)
	}
	for _, wwpn := range result.Output.WWPNs {
		fmt.Printf("  WWPN: %s\n", wwpn)
	}
	fmt.Printf("  Host: %s\n", result.Output.Host)
}
