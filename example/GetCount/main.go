package main

import (
	"github.com/easyspace-ai/tdx-api"
	"github.com/easyspace-ai/tdx-api/protocol"
	"github.com/injoyai/logs"
)

func main() {
	c, err := tdx.Dial("124.71.187.122:7709")
	logs.PanicErr(err)

	resp, err := c.GetCount(protocol.ExchangeSH)
	logs.PanicErr(err)

	logs.Debug(resp.Count)

	<-c.Done()
}
