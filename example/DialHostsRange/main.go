package main

import (
	"github.com/easyspace-ai/tdx-api"
	"github.com/injoyai/logs"
)

func main() {
	_, err := tdx.DialHostsRange([]string{"1", "2", "127.0.0.1"})
	logs.PrintErr(err)
}
