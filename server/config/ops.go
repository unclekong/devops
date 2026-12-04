package config

// Ops 运维平台初始化配置
type Ops struct {
	SeedDemo      bool   `mapstructure:"seed-demo" json:"seed-demo" yaml:"seed-demo"`                // 是否写入演示数据
	AdminUsername string `mapstructure:"admin-username" json:"admin-username" yaml:"admin-username"` // 首次启动创建的管理员账号
	AdminPassword string `mapstructure:"admin-password" json:"admin-password" yaml:"admin-password"` // 首次启动创建的管理员密码
}
