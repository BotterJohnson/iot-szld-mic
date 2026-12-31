package idgen

// 本地每个入口限一个活跃进程。6 用于律动，7 预留给集成，1023 只用于迁移。
// 扩容须先分配独立节点，进程重启时还需保证时钟超过此前逻辑水位。
var (
	initAdmin  = newGenerator(1)
	platform   = newGenerator(2)
	identity   = newGenerator(3)
	initAccess = newGenerator(4)
	device     = newGenerator(5)
	rhythm     = newGenerator(6)
)

// InitAdmin 为初始管理员和开发账号初始化命令发号。
func InitAdmin() int64 { return initAdmin.next() }

// Platform 为平台服务的操作记录和登录审计发号。
func Platform() int64 { return platform.next() }

// Identity 为身份服务的注册、账号、权限和关联记录统一发号。
func Identity() int64 { return identity.next() }

// InitAccess 为权限初始化命令独立发号，不与管理员初始化共用节点。
func InitAccess() int64 { return initAccess.next() }

// Device 为设备服务发号，隔离身份与平台服务节点。
func Device() int64 { return device.next() }

// Rhythm 为版本、修订、独立模式与处方使用独立发号节点。
func Rhythm() int64 { return rhythm.next() }
