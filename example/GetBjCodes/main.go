package main

import (
	"github.com/easyspace-ai/tdx-api/extend"
	"github.com/injoyai/logs"
)

func main() {
	ls, err := extend.GetBjCodes()
	if err != nil {
		logs.Err(err)
		return
	}
	for _, v := range ls {
		logs.Debug(v)
	}
	logs.Debug("总数量:", len(ls))
}
