package localdev

import (
	"time"
	_ "time/tzdata" // Windows 或精简镜像缺少系统时区库时使用随程序打包的数据。
)

const businessZone = "Asia/Shanghai"

// init 在各后端入口启动前统一业务和日志的本地时区，不调整真实时刻或显式 UTC 协议。
func init() {
	location, err := time.LoadLocation(businessZone)
	if err != nil {
		panic("无法加载北京时间时区")
	}
	time.Local = location
}
