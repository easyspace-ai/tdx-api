package main

import (
	"github.com/easyspace-ai/tdx-api"
	"github.com/easyspace-ai/tdx-api/example/common"
	"github.com/injoyai/logs"
)

func main() {
	common.Test(func(c *tdx.Client) {

		resp, err := c.GetHistoryTradeDay("20251010", "sz000001")
		logs.PanicErr(err)

		ks := resp.List.Klines()

		for _, v := range ks {
			logs.Debug(v)
		}

	})
}
