package main

import (
	"github.com/easyspace-ai/tdx-api"
	"github.com/easyspace-ai/tdx-api/example/common"
	"github.com/easyspace-ai/tdx-api/protocol"
	"github.com/injoyai/logs"
)

func main() {
	common.Test(func(c *tdx.Client) {
		resp, err := c.GetCode(protocol.ExchangeSH, 369)
		logs.PanicErr(err)

		for i, v := range resp.List {
			logs.Debug(i, v, v.LastPrice)
		}
		logs.Debug("总数:", resp.Count)
	})
}
