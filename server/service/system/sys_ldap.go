package system

import (
	"crypto/tls"
	"errors"
	"fmt"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/go-ldap/ldap/v3"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ldapLogin LDAP 认证登录：校验密码、同步用户并按 LDAP 角色分配平台权限
func ldapLogin(username, password string) (*system.SysUser, error) {
	cfg := global.GVA_CONFIG.LDAP
	if password == "" {
		return nil, errors.New("密码不能为空")
	}
	conn, err := ldapDial(cfg.Host, cfg.Port, cfg.UseTLS)
	if err != nil {
		return nil, fmt.Errorf("连接 LDAP 服务失败: %w", err)
	}
	defer conn.Close()

	if cfg.BindDN != "" {
		if err := conn.Bind(cfg.BindDN, cfg.BindPassword); err != nil {
			return nil, fmt.Errorf("LDAP 服务账号绑定失败: %w", err)
		}
	}

	filter := fmt.Sprintf(cfg.UserFilter, ldap.EscapeFilter(username))
	attributes := []string{"dn", "cn", "uid", "displayName", "mail", "memberOf"}
	search := ldap.NewSearchRequest(
		cfg.BaseDN, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 2, 10, false,
		filter, attributes, nil,
	)
	result, err := conn.Search(search)
	if err != nil {
		return nil, fmt.Errorf("LDAP 用户查询失败: %w", err)
	}
	if len(result.Entries) == 0 {
		return nil, errors.New("用户名不存在")
	}
	entry := result.Entries[0]

	if err := conn.Bind(entry.DN, password); err != nil {
		return nil, errors.New("密码错误")
	}

	nickname := entry.GetAttributeValue(cfg.NicknameAttr)
	if nickname == "" {
		nickname = entry.GetAttributeValue("cn")
	}
	if nickname == "" {
		nickname = username
	}
	email := entry.GetAttributeValue(cfg.EmailAttr)
	roles := entry.GetAttributeValues(cfg.RoleAttr)
	authorityID := resolveLDAPRole(roles)

	return syncLDAPUser(username, nickname, email, authorityID)
}

func ldapDial(host string, port int, useTLS bool) (*ldap.Conn, error) {
	address := fmt.Sprintf("%s:%d", host, port)
	if useTLS {
		return ldap.DialTLS("tcp", address, &tls.Config{ServerName: host})
	}
	return ldap.Dial("tcp", address)
}

// resolveLDAPRole 根据 LDAP 角色值匹配平台角色，多个角色时取权限最高的一个
func resolveLDAPRole(roles []string) uint {
	cfg := global.GVA_CONFIG.LDAP
	if len(cfg.RoleMap) == 0 {
		return cfg.DefaultRole
	}
	var matched uint
	for _, raw := range roles {
		role := normalizeRoleValue(raw, cfg.RolePrefix)
		for name, authorityID := range cfg.RoleMap {
			if strings.EqualFold(role, name) && (matched == 0 || authorityID < matched) {
				matched = authorityID
			}
		}
	}
	if matched == 0 {
		return cfg.DefaultRole
	}
	return matched
}

// normalizeRoleValue 从 memberOf 等 DN 中提取角色名，例如 cn=ops-admin,ou=groups,dc=x -> ops-admin
func normalizeRoleValue(raw, prefix string) string {
	value := strings.TrimSpace(raw)
	if idx := strings.Index(value, ","); idx >= 0 {
		value = value[:idx]
	}
	if idx := strings.Index(value, "="); idx >= 0 {
		value = value[idx+1:]
	}
	if prefix != "" {
		value = strings.TrimPrefix(value, strings.TrimSuffix(prefix, "="))
		value = strings.TrimPrefix(value, "=")
	}
	return strings.TrimSpace(value)
}

// syncLDAPUser 将 LDAP 用户同步到平台用户表
func syncLDAPUser(username, nickname, email string, authorityID uint) (*system.SysUser, error) {
	db := global.GVA_DB
	var user system.SysUser
	err := db.Where("username = ?", username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		user = system.SysUser{
			UUID:        uuid.New(),
			Username:    username,
			Password:    utils.BcryptHash(uuid.NewString()),
			NickName:    nickname,
			Email:       email,
			AuthorityId: authorityID,
			Enable:      1,
		}
		if err := db.Create(&user).Error; err != nil {
			return nil, fmt.Errorf("创建平台用户失败: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("查询平台用户失败: %w", err)
	} else {
		updates := map[string]any{"nick_name": nickname, "email": email, "authority_id": authorityID}
		if err := db.Model(&user).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("更新平台用户失败: %w", err)
		}
		user.NickName = nickname
		user.Email = email
		user.AuthorityId = authorityID
	}

	var authority system.SysAuthority
	if err := db.Where("authority_id = ?", authorityID).First(&authority).Error; err == nil {
		_ = db.Model(&user).Association("Authorities").Replace([]system.SysAuthority{authority})
	}

	var result system.SysUser
	if err := db.Preload("Authorities").Preload("Authority").Where("id = ?", user.ID).First(&result).Error; err != nil {
		return nil, err
	}
	MenuServiceApp.UserAuthorityDefaultRouter(&result)
	return &result, nil
}
