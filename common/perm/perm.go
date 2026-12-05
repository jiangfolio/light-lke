package perm

import "regexp"

// 权限码三段式：{模块}:{资源}:{动作}，段内多单词用 _
const Pattern = `^[a-z]+(_[a-z]+)*:[a-z]+(_[a-z]+)*:[a-z]+(_[a-z]+)*$`

var codeRegexp = regexp.MustCompile(Pattern)

const (
	SystemOrgCreate = "system:org:create"
	SystemOrgUpdate = "system:org:update"
	SystemOrgDelete = "system:org:delete"
	SystemOrgDetail = "system:org:detail"
	SystemOrgPage   = "system:org:page"
	SystemOrgTree   = "system:org:tree"

	SystemUserCreate      = "system:user:create"
	SystemUserUpdate      = "system:user:update"
	SystemUserDelete      = "system:user:delete"
	SystemUserDetail      = "system:user:detail"
	SystemUserPage        = "system:user:page"
	SystemUserBindRoles   = "system:user:bind_roles"
	SystemUserUnbindRoles = "system:user:unbind_roles"
	SystemUserResources   = "system:user:resources"

	SystemRoleCreate          = "system:role:create"
	SystemRoleUpdate          = "system:role:update"
	SystemRoleDelete          = "system:role:delete"
	SystemRoleDetail          = "system:role:detail"
	SystemRolePage            = "system:role:page"
	SystemRoleBindResources   = "system:role:bind_resources"
	SystemRoleUnbindResources = "system:role:unbind_resources"

	SystemResourceCreate = "system:resource:create"
	SystemResourceUpdate = "system:resource:update"
	SystemResourceDelete = "system:resource:delete"
	SystemResourceDetail = "system:resource:detail"
	SystemResourcePage   = "system:resource:page"
	SystemResourceList   = "system:resource:list"
	SystemResourceTree   = "system:resource:tree"

	SystemAuditLoginPage   = "system:audit:login_page"
	SystemAuditOperPage    = "system:audit:oper_page"
	SystemAuditLoginExport = "system:audit:login_export"
	SystemAuditOperExport  = "system:audit:oper_export"
	SystemAuditIntegrity   = "system:audit:integrity"

	SystemUserUnlock = "system:user:unlock"

	SystemConfigPage   = "system:config:page"
	SystemConfigDetail = "system:config:detail"
	SystemConfigUpdate = "system:config:update"

	SystemSecurityConfigPage   = "system:security_config:page"
	SystemSecurityConfigUpdate = "system:security_config:update"

	SystemDictCreate = "system:dict:create"
	SystemDictUpdate = "system:dict:update"
	SystemDictDelete = "system:dict:delete"
	SystemDictDetail = "system:dict:detail"
	SystemDictPage   = "system:dict:page"

	SystemNoticeCreate = "system:notice:create"
	SystemNoticeUpdate = "system:notice:update"
	SystemNoticeDelete = "system:notice:delete"
	SystemNoticeDetail = "system:notice:detail"
	SystemNoticePage   = "system:notice:page"

	SystemFileUpload      = "system:file:upload"
	SystemFilePage        = "system:file:page"
	SystemFileDetail      = "system:file:detail"
	SystemFileDelete      = "system:file:delete"
	SystemFileDownloadURL = "system:file:download_url"

	BizUserCreate = "biz:user:create"
	BizUserUpdate = "biz:user:update"
	BizUserDelete = "biz:user:delete"
	BizUserDetail = "biz:user:detail"
	BizUserPage   = "biz:user:page"

	BizRagPage    = "biz:rag:page"
	BizRagDetail  = "biz:rag:detail"
	BizRagCreate  = "biz:rag:create"
	BizRagUpdate  = "biz:rag:update"
	BizRagDelete  = "biz:rag:delete"
	BizRagReindex = "biz:rag:reindex"

	SystemSessionPage   = "system:session:page"
	SystemSessionStats  = "system:session:stats"
	SystemSessionTokens = "system:session:tokens"
	SystemSessionKick   = "system:session:kick"
)

// Valid 校验权限码格式。
func Valid(code string) bool {
	return codeRegexp.MatchString(code)
}
