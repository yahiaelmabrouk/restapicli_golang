package main

import (
	"os"
	"requests/cmd"
)

func main() {
	cmd.Execute(os.Args[1:])
}
