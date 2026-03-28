package main

import (
	"github.com/easyspace-ai/tdx_api"
	"github.com/easyspace-ai/tdx_api/example/common"
	"github.com/easyspace-ai/tdx_api/protocol"
	"github.com/injoyai/logs"
)

func main() {
	common.Test(func(c *tdx.Client) {
		resp, err := c.GetCodeAll(protocol.ExchangeSZ)
		logs.PanicErr(err)

		for _, v := range resp.List {
			logs.Debug(v)
		}

		logs.Debug("总数：", resp.Count)
	})
}
