package main

import (
	"github.com/easyspace-ai/tdx_api"
	"github.com/injoyai/logs"
)

func main() {

	for _, v := range tdx.Hosts {

		c, err := tdx.Dial(v)
		if err != nil {
			logs.Errf("[%s:7709] %v", v, err)
			continue
		}
		c.Close()
		logs.Debugf("[%s:7709] 连接成功...\n", v)

	}

}
