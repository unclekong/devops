package config

// LDAP 平台账号的 LDAP 认证配置
type LDAP struct {
	Enable       bool              `mapstructure:"enable" json:"enable" yaml:"enable"`                      // 是否启用 LDAP 认证
	Host         string            `mapstructure:"host" json:"host" yaml:"host"`                            // LDAP 服务地址
	Port         int               `mapstructure:"port" json:"port" yaml:"port"`                            // LDAP 服务端口
	UseTLS       bool              `mapstructure:"use-tls" json:"use-tls" yaml:"use-tls"`                   // 是否使用 LDAPS
	BindDN       string            `mapstructure:"bind-dn" json:"bind-dn" yaml:"bind-dn"`                   // 管理员绑定 DN
	BindPassword string            `mapstructure:"bind-password" json:"bind-password" yaml:"bind-password"` // 管理员绑定密码
	BaseDN       string            `mapstructure:"base-dn" json:"base-dn" yaml:"base-dn"`                   // 用户搜索 Base DN
	UserFilter   string            `mapstructure:"user-filter" json:"user-filter" yaml:"user-filter"`       // 用户过滤器，%s 会被替换为用户名
	NicknameAttr string            `mapstructure:"nickname-attr" json:"nickname-attr" yaml:"nickname-attr"` // 昵称属性，如 displayName
	EmailAttr    string            `mapstructure:"email-attr" json:"email-attr" yaml:"email-attr"`          // 邮箱属性，如 mail
	RoleAttr     string            `mapstructure:"role-attr" json:"role-attr" yaml:"role-attr"`             // 角色属性，如 memberOf
	RoleMap      map[string]uint   `mapstructure:"role-map" json:"role-map" yaml:"role-map"`                // LDAP 角色名 -> 平台角色ID
	RolePrefix   string            `mapstructure:"role-prefix" json:"role-prefix" yaml:"role-prefix"`       // 角色值前缀，如 cn=
	DefaultRole  uint              `mapstructure:"default-role" json:"default-role" yaml:"default-role"`     // 未匹配到角色时的默认角色ID
}
