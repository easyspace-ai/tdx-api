package main

import (
	"github.com/easyspace-ai/tdx-api"
	"github.com/easyspace-ai/tdx-api/example/common"
	"github.com/easyspace-ai/tdx-api/protocol"
	"github.com/injoyai/logs"
	"time"
)

func main() {
	common.Test(func(c *tdx.Client) {
		old := time.Now().Add(-time.Hour * 24 * 17)
		resp, err := c.GetKlineUntil(protocol.TypeKlineDay, "sz000001", func(k *protocol.Kline) bool {
			return k.Time.Sub(old) < 0
		})
		logs.PanicErr(err)
		for _, v := range resp.List {
			logs.Debug(v)
		}
		logs.Debug(resp.Count)
	})
}
