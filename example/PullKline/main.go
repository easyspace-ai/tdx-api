package main

import (
	"context"
	"github.com/easyspace-ai/tdx_api"
	"github.com/easyspace-ai/tdx_api/extend"
	"github.com/injoyai/logs"
	"path/filepath"
	"time"
)

func main() {

	m, err := tdx.NewManage(nil)
	logs.PanicErr(err)

	err = extend.NewPullKline(extend.PullKlineConfig{
		Codes:   []string{"sz000001"},
		Tables:  []string{extend.Year},
		Dir:     filepath.Join(tdx.DefaultDatabaseDir, "kline"),
		Limit:   1,
		StartAt: time.Time{},
	}).Run(context.Background(), m)
	logs.PanicErr(err)

}
