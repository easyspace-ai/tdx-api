package main

import (
	"github.com/easyspace-ai/tdx_api"
	"github.com/injoyai/logs"
)

func main() {
	ls := tdx.FastHosts(tdx.Hosts...)
	for _, v := range ls {
		logs.Debug(v.Host, v.Spend)
	}
	logs.Debug("总数量:", len(ls))
}
