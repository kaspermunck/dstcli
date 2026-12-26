package main

import "github.com/kaspermunck/dstcli/cmd"

var version = "dev"

func main() {
	cmd.Execute(version)
}
