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

const lineFormat = "%-27s%-11s%-18.16s%-10s%-12s%-9s %s\n"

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

	result, err := client.ListImages(nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	fmt.Printf(
		lineFormat,
		"Image",
		"Distro",
		"Checksum",
		"Size",
		"Bytes",
		"Type",
		"Comments",
	)
	for _, s := range result.Output {
		fmt.Printf(
			lineFormat,
			s.ImageName,
			s.ImageOSDistro,
			s.Checksum,
			s.DiskSizeUnits,
			s.ImageSizeInBytes,
			s.Type,
			s.Comments,
		)
	}
	fmt.Printf("\n")
}
