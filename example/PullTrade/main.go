package main

import (
	"context"
	"github.com/easyspace-ai/tdx_api"
	"github.com/easyspace-ai/tdx_api/extend"
	"github.com/injoyai/logs"
)

func main() {

	pt := extend.NewPullTrade("./data/trade")

	m, err := tdx.NewManage(nil)
	logs.PanicErr(err)

	err = pt.PullYear(context.Background(), m, 2025, "sz000001")
	logs.Err(err)

}
