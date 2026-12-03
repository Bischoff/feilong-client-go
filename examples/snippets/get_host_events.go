/**
  Copyright Contributors to the Feilong Project.

  SPDX-License-Identifier: Apache-2.0
**/

package main

import (
	"fmt"
	"os"
	"time"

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

	// First call without "since": no events, only the sequence to start from
	result, err := client.GetHostEvents(nil, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	since := result.Output.LastSeq
	fmt.Println("Waiting for guest logon and logoff events, press Ctrl+C to stop")

	// Then long polls
	timeout := 30
	for {
		start := time.Now()
		result, err = client.GetHostEvents(&since, &timeout)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}

		if !result.Output.Active {
			fmt.Fprintln(os.Stderr, "Warning: events are not collected, query the power state of the guests instead")
		}
		if result.Output.Missed {
			fmt.Fprintln(os.Stderr, "Warning: events may have been lost, query the power state of the guests to resynchronize")
		}
		for _, event := range result.Output.Events {
			fmt.Printf("%s  %-6s  %s\n", time.Unix(event.Time, 0).Format("2006-01-02 15:04:05"), event.Type, event.UserId)
		}

		since = result.Output.LastSeq

		// Without events and without "missed", the server should have waited for the timeout:
		// if it returned at once, avoid a busy loop
		if len(result.Output.Events) == 0 && !result.Output.Missed && time.Since(start) < time.Second {
			fmt.Fprintln(os.Stderr, "Warning: the server returned at once without events, waiting one second")
			time.Sleep(time.Second)
		}
	}
}
