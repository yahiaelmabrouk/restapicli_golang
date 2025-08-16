package cmd

import (
	"fmt"
	"os"
	"requests/client"
	"strings"
)

func Execute(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: restcli [get|post|put|delete] <url> [-d data] [-H header]")
		os.Exit(1)
	}
	method := strings.ToUpper(args[0])
	url := args[1]
	var data string
	headers := make(map[string]string)

	for i := 2; i < len(args); i++ {
		switch args[i] {
		case "-d":
			i++
			if i < len(args) {
				data = args[i]
			}
		case "-H":
			i++
			if i < len(args) {
				parts := strings.SplitN(args[i], ":", 2)
				if len(parts) == 2 {
					headers[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
				}
			}
		}
	}

	resp, err := client.SendRequest(method, url, data, headers)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	fmt.Println("Status:", resp.Status)
	for k, v := range resp.Headers {
		fmt.Printf("%s: %s\n", k, v)
	}
	fmt.Println()
	fmt.Println(resp.Body)
}
