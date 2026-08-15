package main

import (
	_ "github.com/xtls/xray-core/app/proxyman/command"
	_ "github.com/xtls/xray-core/app/stats/command"
	_ "github.com/xtls/xray-core/common/protocol"
	_ "github.com/xtls/xray-core/common/serial"
	_ "github.com/xtls/xray-core/proxy/vless"
	_ "github.com/xtls/xray-core/proxy/vmess"
)

func init() {}
