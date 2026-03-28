package main

import (
	"github.com/easyspace-ai/tdx-api"
	"github.com/easyspace-ai/tdx-api/example/common"
	"github.com/injoyai/logs"
)

func main() {
	common.Test(func(c *tdx.Client) {

		_, err := tdx.NewWorkdaySqlite(c) //"./workday.db"
		logs.PanicErr(err)

		_, err = tdx.NewCodesSqlite(c) //"./codes.db"
		logs.PanicErr(err)

		c.Close()
	})
}
