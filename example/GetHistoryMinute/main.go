package main

import (
	"github.com/easyspace-ai/tdx-api"
	"github.com/easyspace-ai/tdx-api/example/common"
	"github.com/injoyai/logs"
)

func main() {

	common.Test(func(c *tdx.Client) {
		resp, err := c.GetHistoryMinute("20250314", "sz000001")
		logs.PanicErr(err)

		for _, v := range resp.List {
			logs.Debug(v)
		}

		logs.Debug(resp.Count)

	})
}
