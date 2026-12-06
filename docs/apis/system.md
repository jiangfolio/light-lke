# 系统服务（system）API

> 由 `goctl api doc` 从 `system.api` 生成后人工润色。

- 服务：`system`
- 默认端口：`8888`
- 路径前缀：`/api/v1`
- 统一响应包络见 [README.md](./README.md)；下列「响应」描述的是 `data` 载荷。
- 接口数：**101**

## 模块

- 认证（5）
- 认证 / 邮箱（3）
- 认证 / 密码（3）
- 组织（6）
- 用户（6）
- 用户 / 头像（2）
- 用户 / 角色绑定（2）
- 用户 / 资源（1）
- 个人中心（2）
- 角色（7）
- 资源（7）
- 审计（5）
- 审计 / 我的日志（2）
- 配置（4）
- 配置 / 安全策略（2）
- 字典（1）
- 字典 / 类型（5）
- 字典 / 项（5）
- 通知公告（7）
- 文件（3）
- 文件 / 下载（3）
- 文件 / 上传（6）
- 快捷入口（4）
- 门户用户（biz_user）（6）
- 在线会话（4）

## 认证

### 1. GET `/api/v1/auth/captcha`

- **说明**：认证-获取图形验证码
- **鉴权**：公开
- **Request 类型**：`-`
- **Response 类型**：`CaptchaResp`

#### 入参

无请求体 / 无查询参数结构。

#### 响应

```golang
type CaptchaResp struct {
	CaptchaId string `json:"captcha_id"`
	CaptchaImage string `json:"captcha_image"`
}
```

### 2. POST `/api/v1/auth/login`

- **说明**：认证-登录
- **鉴权**：公开
- **Request 类型**：`LoginReq`
- **Response 类型**：`LoginResp`

#### 入参

```golang
type LoginReq struct {
	LoginType string `json:"login_type,optional"` // password | email_otp，默认 password
	Username string `json:"username,optional"`
	Password string `json:"password,optional"`
	Email string `json:"email,optional"`
	OtpCode string `json:"otp_code,optional"`
	Channel string `json:"channel,optional"` // email | sms，默认 email
	CaptchaId string `json:"captcha_id,optional"`
	CaptchaCode string `json:"captcha_code,optional"`
}
```

#### 响应

```golang
type LoginResp struct {
	Token string `json:"token"`
	MustChangePassword string `json:"must_change_password"`
	User LoginUser `json:"user"`
}

type LoginUser struct {
	Id string `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar string `json:"avatar"`
	OrgId string `json:"org_id"`
	Email string `json:"email"`
}
```

### 3. POST `/api/v1/auth/logout`

- **说明**：认证-登出
- **鉴权**：Auth + OperLog
- **Request 类型**：`-`
- **Response 类型**：`-`

#### 入参

无请求体 / 无查询参数结构。

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 4. GET `/api/v1/auth/public_key`

- **说明**：认证-获取国密公钥
- **鉴权**：公开
- **Request 类型**：`-`
- **Response 类型**：`PublicKeyResp`

#### 入参

无请求体 / 无查询参数结构。

#### 响应

```golang
type PublicKeyResp struct {
	PublicKey string `json:"public_key"`
}
```

### 5. POST `/api/v1/auth/reauth`

- **说明**：认证-二次确认（密码）
- **鉴权**：Auth + OperLog
- **Request 类型**：`ReauthReq`
- **Response 类型**：`ReauthResp`

#### 入参

```golang
type ReauthReq struct {
	Password string `json:"password"`
}
```

#### 响应

```golang
type ReauthResp struct {
	ReauthTicket string `json:"reauth_ticket"`
}
```

## 认证 / 邮箱

### 6. POST `/api/v1/auth/email/bind/confirm`

- **说明**：绑定邮箱-确认
- **鉴权**：Auth + OperLog
- **Request 类型**：`BindEmailConfirmReq`
- **Response 类型**：`-`

#### 入参

```golang
type BindEmailConfirmReq struct {
	Email string `json:"email"`
	OtpCode string `json:"otp_code"`
	Channel string `json:"channel,optional"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 7. POST `/api/v1/auth/email/bind/send_code`

- **说明**：绑定邮箱-发送验证码
- **鉴权**：Auth + OperLog
- **Request 类型**：`BindEmailSendReq`
- **Response 类型**：`-`

#### 入参

```golang
type BindEmailSendReq struct {
	Email string `json:"email"`
	CaptchaId string `json:"captcha_id"`
	CaptchaCode string `json:"captcha_code"`
	Channel string `json:"channel,optional"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 8. POST `/api/v1/auth/email/send_code`

- **说明**：发送邮箱登录验证码
- **鉴权**：公开
- **Request 类型**：`SendEmailCodeReq`
- **Response 类型**：`-`

#### 入参

```golang
type SendEmailCodeReq struct {
	Email string `json:"email"`
	CaptchaId string `json:"captcha_id"`
	CaptchaCode string `json:"captcha_code"`
	Channel string `json:"channel,optional"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 认证 / 密码

### 9. POST `/api/v1/auth/change_password`

- **说明**：修改密码
- **鉴权**：Auth + OperLog
- **Request 类型**：`ChangePasswordReq`
- **Response 类型**：`-`

#### 入参

```golang
type ChangePasswordReq struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 10. POST `/api/v1/auth/password/forgot/reset`

- **说明**：忘记密码-重置
- **鉴权**：公开
- **Request 类型**：`ForgotResetReq`
- **Response 类型**：`-`

#### 入参

```golang
type ForgotResetReq struct {
	Token string `json:"token"` // 邮件链接中的一次性令牌，不携带邮箱
	NewPassword string `json:"new_password"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 11. POST `/api/v1/auth/password/forgot/send_code`

- **说明**：忘记密码-发送验证码
- **鉴权**：公开
- **Request 类型**：`ForgotSendCodeReq`
- **Response 类型**：`-`

#### 入参

```golang
type ForgotSendCodeReq struct {
	Email string `json:"email"`
	CaptchaId string `json:"captcha_id"`
	CaptchaCode string `json:"captcha_code"`
	Channel string `json:"channel,optional"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 组织

### 12. POST `/api/v1/org/create`

- **说明**：组织-创建
- **鉴权**：Auth + OperLog
- **Request 类型**：`OrgCreateReq`
- **Response 类型**：`IdResp`

#### 入参

```golang
type OrgCreateReq struct {
	ParentId string `json:"parent_id,optional"`
	Name string `json:"name"`
	Code string `json:"code"`
	Sort string `json:"sort,optional"`
	Status string `json:"status,optional"`
}
```

#### 响应

```golang
type IdResp struct {
	Id string `json:"id"`
}
```

### 13. POST `/api/v1/org/delete`

- **说明**：组织-删除
- **鉴权**：Auth + OperLog
- **Request 类型**：`IdsReq`
- **Response 类型**：`-`

#### 入参

```golang
type IdsReq struct {
	Ids []string `json:"ids"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 14. GET `/api/v1/org/detail`

- **说明**：组织-详情
- **鉴权**：Auth + OperLog
- **Request 类型**：`OrgDetailReq`
- **Response 类型**：`OrgItem`

#### 入参

```golang
type OrgDetailReq struct {
	Id string `form:"id"`
}
```

#### 响应

```golang
type OrgItem struct {
	Id string `json:"id"`
	ParentId string `json:"parent_id"`
	Name string `json:"name"`
	Code string `json:"code"`
	Sort string `json:"sort"`
	Status string `json:"status"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 15. GET `/api/v1/org/page`

- **说明**：组织-分页列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`OrgPageReq`
- **Response 类型**：`OrgPageResp`

#### 入参

```golang
type OrgPageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	Name string `form:"name,optional"`
	Code string `form:"code,optional"`
	Status string `form:"status,optional"`
}
```

#### 响应

```golang
type OrgPageResp struct {
	Items []OrgItem `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}

type OrgItem struct {
	Id string `json:"id"`
	ParentId string `json:"parent_id"`
	Name string `json:"name"`
	Code string `json:"code"`
	Sort string `json:"sort"`
	Status string `json:"status"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 16. GET `/api/v1/org/tree`

- **说明**：组织-树形列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`OrgTreeReq`
- **Response 类型**：`OrgTreeResp`

#### 入参

```golang
type OrgTreeReq struct {
	Name string `form:"name,optional"`
	Code string `form:"code,optional"`
	Status string `form:"status,optional"`
}
```

#### 响应

```golang
type OrgTreeResp struct {
	Items []OrgNode `json:"items"`
}
```

### 17. POST `/api/v1/org/update`

- **说明**：组织-更新
- **鉴权**：Auth + OperLog
- **Request 类型**：`OrgUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type OrgUpdateReq struct {
	Id string `json:"id"`
	ParentId string `json:"parent_id,optional"`
	Name string `json:"name,optional"`
	Code string `json:"code,optional"`
	Sort string `json:"sort,optional"`
	Status string `json:"status,optional"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 用户

### 18. POST `/api/v1/user/create`

- **说明**：用户-创建
- **鉴权**：Auth + OperLog
- **Request 类型**：`UserCreateReq`
- **Response 类型**：`IdResp`

#### 入参

```golang
type UserCreateReq struct {
	OrgId string `json:"org_id"`
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname,optional"`
	Status string `json:"status,optional"`
}
```

#### 响应

```golang
type IdResp struct {
	Id string `json:"id"`
}
```

### 19. POST `/api/v1/user/delete`

- **说明**：用户-删除
- **鉴权**：Auth + OperLog
- **Request 类型**：`IdsReq`
- **Response 类型**：`-`

#### 入参

```golang
type IdsReq struct {
	Ids []string `json:"ids"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 20. GET `/api/v1/user/detail`

- **说明**：用户-详情
- **鉴权**：Auth + OperLog
- **Request 类型**：`UserDetailReq`
- **Response 类型**：`UserItem`

#### 入参

```golang
type UserDetailReq struct {
	Id string `form:"id"`
}
```

#### 响应

```golang
type UserItem struct {
	Id string `json:"id"`
	OrgId string `json:"org_id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar string `json:"avatar"`
	Status string `json:"status"`
	FailCount string `json:"fail_count"`
	LockedUntil string `json:"locked_until"`
	RoleIds []string `json:"role_ids"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 21. GET `/api/v1/user/page`

- **说明**：用户-分页列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`UserPageReq`
- **Response 类型**：`UserPageResp`

#### 入参

```golang
type UserPageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	Username string `form:"username,optional"`
	OrgId string `form:"org_id,optional"`
	Status string `form:"status,optional"`
}
```

#### 响应

```golang
type UserPageResp struct {
	Items []UserItem `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}

type UserItem struct {
	Id string `json:"id"`
	OrgId string `json:"org_id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar string `json:"avatar"`
	Status string `json:"status"`
	FailCount string `json:"fail_count"`
	LockedUntil string `json:"locked_until"`
	RoleIds []string `json:"role_ids"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 22. POST `/api/v1/user/unlock`

- **说明**：用户-解锁
- **鉴权**：Auth + OperLog
- **Request 类型**：`UserUnlockReq`
- **Response 类型**：`-`

#### 入参

```golang
type UserUnlockReq struct {
	Id string `json:"id"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 23. POST `/api/v1/user/update`

- **说明**：用户-更新
- **鉴权**：Auth + OperLog
- **Request 类型**：`UserUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type UserUpdateReq struct {
	Id string `json:"id"`
	OrgId string `json:"org_id,optional"`
	Nickname string `json:"nickname,optional"`
	Password string `json:"password,optional"`
	Status string `json:"status,optional"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 用户 / 头像

### 24. GET `/api/v1/user/avatar`

- **说明**：获取用户头像
- **鉴权**：公开
- **响应形态**：二进制/文件流（或 CSV），**不走**统一 JSON 包络
- **Request 类型**：`UserAvatarGetReq`
- **Response 类型**：`-`

#### 入参

```golang
type UserAvatarGetReq struct {
	Id string `form:"id"`
}
```

#### 响应

见上方「响应形态」；无 JSON `data` 结构（错误时可能返回 JSON 包络）。

### 25. POST `/api/v1/user/avatar/update`

- **说明**：更新用户头像
- **鉴权**：Auth + OperLog
- **Request 类型**：`UserAvatarUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type UserAvatarUpdateReq struct {
	Avatar string `json:"avatar"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 用户 / 角色绑定

### 26. POST `/api/v1/user/bind_roles`

- **说明**：用户-绑定角色
- **鉴权**：Auth + OperLog
- **Request 类型**：`UserBindRolesReq`
- **Response 类型**：`-`

#### 入参

```golang
type UserBindRolesReq struct {
	UserId string `json:"user_id"`
	RoleIds []string `json:"role_ids"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 27. POST `/api/v1/user/unbind_roles`

- **说明**：用户-解绑角色
- **鉴权**：Auth + OperLog
- **Request 类型**：`UserBindRolesReq`
- **Response 类型**：`-`

#### 入参

```golang
type UserBindRolesReq struct {
	UserId string `json:"user_id"`
	RoleIds []string `json:"role_ids"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 用户 / 资源

### 28. GET `/api/v1/user/resources`

- **说明**：用户-用户资源树
- **鉴权**：Auth + OperLog
- **Request 类型**：`UserResourcesReq`
- **Response 类型**：`UserResourcesResp`

#### 入参

```golang
type UserResourcesReq struct {
	UserId string `form:"user_id,optional"`
}
```

#### 响应

```golang
type UserResourcesResp struct {
	Resources []ResourceNode `json:"resources"`
	Perms []string `json:"perms"`
}
```

## 个人中心

### 29. GET `/api/v1/profile/me`

- **说明**：个人中心-当前用户信息
- **鉴权**：Auth + OperLog
- **Request 类型**：`-`
- **Response 类型**：`ProfileMeResp`

#### 入参

无请求体 / 无查询参数结构。

#### 响应

```golang
type ProfileMeResp struct {
	Id string `json:"id"`
	OrgId string `json:"org_id"`
	OrgName string `json:"org_name"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar string `json:"avatar"`
	Status string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 30. POST `/api/v1/profile/update`

- **说明**：个人中心-更新
- **鉴权**：Auth + OperLog
- **Request 类型**：`ProfileUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type ProfileUpdateReq struct {
	Nickname string `json:"nickname"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 角色

### 31. POST `/api/v1/role/bind_resources`

- **说明**：角色-绑定资源
- **鉴权**：Auth + OperLog
- **Request 类型**：`RoleBindResourcesReq`
- **Response 类型**：`-`

#### 入参

```golang
type RoleBindResourcesReq struct {
	RoleId string `json:"role_id"`
	ResourceIds []string `json:"resource_ids"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 32. POST `/api/v1/role/create`

- **说明**：角色-创建
- **鉴权**：Auth + OperLog
- **Request 类型**：`RoleCreateReq`
- **Response 类型**：`IdResp`

#### 入参

```golang
type RoleCreateReq struct {
	Name string `json:"name"`
	Code string `json:"code"`
	DataScope string `json:"data_scope,optional"`
	OrgIds []string `json:"org_ids,optional"`
	Remark string `json:"remark,optional"`
	Status string `json:"status,optional"`
}
```

#### 响应

```golang
type IdResp struct {
	Id string `json:"id"`
}
```

### 33. POST `/api/v1/role/delete`

- **说明**：角色-删除
- **鉴权**：Auth + OperLog
- **Request 类型**：`IdsReq`
- **Response 类型**：`-`

#### 入参

```golang
type IdsReq struct {
	Ids []string `json:"ids"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 34. GET `/api/v1/role/detail`

- **说明**：角色-详情
- **鉴权**：Auth + OperLog
- **Request 类型**：`RoleDetailReq`
- **Response 类型**：`RoleItem`

#### 入参

```golang
type RoleDetailReq struct {
	Id string `form:"id"`
}
```

#### 响应

```golang
type RoleItem struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
	DataScope string `json:"data_scope"`
	OrgIds []string `json:"org_ids"`
	ResourceIds []string `json:"resource_ids"`
	Remark string `json:"remark"`
	Status string `json:"status"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 35. GET `/api/v1/role/page`

- **说明**：角色-分页列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`RolePageReq`
- **Response 类型**：`RolePageResp`

#### 入参

```golang
type RolePageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	Name string `form:"name,optional"`
	Code string `form:"code,optional"`
	Status string `form:"status,optional"`
}
```

#### 响应

```golang
type RolePageResp struct {
	Items []RoleItem `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}

type RoleItem struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
	DataScope string `json:"data_scope"`
	OrgIds []string `json:"org_ids"`
	ResourceIds []string `json:"resource_ids"`
	Remark string `json:"remark"`
	Status string `json:"status"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 36. POST `/api/v1/role/unbind_resources`

- **说明**：角色-解绑资源
- **鉴权**：Auth + OperLog
- **Request 类型**：`RoleBindResourcesReq`
- **Response 类型**：`-`

#### 入参

```golang
type RoleBindResourcesReq struct {
	RoleId string `json:"role_id"`
	ResourceIds []string `json:"resource_ids"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 37. POST `/api/v1/role/update`

- **说明**：角色-更新
- **鉴权**：Auth + OperLog
- **Request 类型**：`RoleUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type RoleUpdateReq struct {
	Id string `json:"id"`
	Name string `json:"name,optional"`
	Code string `json:"code,optional"`
	DataScope string `json:"data_scope,optional"`
	OrgIds []string `json:"org_ids,optional"`
	Remark string `json:"remark,optional"`
	Status string `json:"status,optional"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 资源

### 38. POST `/api/v1/resource/create`

- **说明**：资源-创建
- **鉴权**：Auth + OperLog
- **Request 类型**：`ResourceCreateReq`
- **Response 类型**：`IdResp`

#### 入参

```golang
type ResourceCreateReq struct {
	ParentId string `json:"parent_id,optional"`
	Name string `json:"name"`
	Type string `json:"type"`
	PermCode string `json:"perm_code,optional"`
	Path string `json:"path,optional"`
	ComponentPath string `json:"component_path,optional"`
	Redirect string `json:"redirect,optional"`
	RouteName string `json:"route_name,optional"`
	Icon string `json:"icon,optional"`
	Hidden string `json:"hidden,optional"`
	KeepAlive string `json:"keep_alive,optional"`
	Affix string `json:"affix,optional"`
	Sort string `json:"sort,optional"`
	Status string `json:"status,optional"`
}
```

#### 响应

```golang
type IdResp struct {
	Id string `json:"id"`
}
```

### 39. POST `/api/v1/resource/delete`

- **说明**：资源-删除
- **鉴权**：Auth + OperLog
- **Request 类型**：`IdsReq`
- **Response 类型**：`-`

#### 入参

```golang
type IdsReq struct {
	Ids []string `json:"ids"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 40. GET `/api/v1/resource/detail`

- **说明**：资源-详情
- **鉴权**：Auth + OperLog
- **Request 类型**：`ResourceDetailReq`
- **Response 类型**：`ResourceItem`

#### 入参

```golang
type ResourceDetailReq struct {
	Id string `form:"id"`
}
```

#### 响应

```golang
type ResourceItem struct {
	Id string `json:"id"`
	ParentId string `json:"parent_id"`
	Name string `json:"name"`
	Type string `json:"type"`
	PermCode string `json:"perm_code"`
	Path string `json:"path"`
	ComponentPath string `json:"component_path"`
	Redirect string `json:"redirect"`
	RouteName string `json:"route_name"`
	Icon string `json:"icon"`
	Hidden string `json:"hidden"`
	KeepAlive string `json:"keep_alive"`
	Affix string `json:"affix"`
	Sort string `json:"sort"`
	Status string `json:"status"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 41. GET `/api/v1/resource/list`

- **说明**：资源-列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`ResourceListReq`
- **Response 类型**：`ResourceListResp`

#### 入参

```golang
type ResourceListReq struct {
	ParentId string `form:"parent_id,optional"`
	Type string `form:"type,optional"`
	Name string `form:"name,optional"`
	Status string `form:"status,optional"`
}
```

#### 响应

```golang
type ResourceListResp struct {
	Items []ResourceItem `json:"items"`
}

type ResourceItem struct {
	Id string `json:"id"`
	ParentId string `json:"parent_id"`
	Name string `json:"name"`
	Type string `json:"type"`
	PermCode string `json:"perm_code"`
	Path string `json:"path"`
	ComponentPath string `json:"component_path"`
	Redirect string `json:"redirect"`
	RouteName string `json:"route_name"`
	Icon string `json:"icon"`
	Hidden string `json:"hidden"`
	KeepAlive string `json:"keep_alive"`
	Affix string `json:"affix"`
	Sort string `json:"sort"`
	Status string `json:"status"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 42. GET `/api/v1/resource/page`

- **说明**：资源-分页列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`ResourcePageReq`
- **Response 类型**：`ResourcePageResp`

#### 入参

```golang
type ResourcePageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	Name string `form:"name,optional"`
	Type string `form:"type,optional"`
	ParentId string `form:"parent_id,optional"`
	Status string `form:"status,optional"`
}
```

#### 响应

```golang
type ResourcePageResp struct {
	Items []ResourceItem `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}

type ResourceItem struct {
	Id string `json:"id"`
	ParentId string `json:"parent_id"`
	Name string `json:"name"`
	Type string `json:"type"`
	PermCode string `json:"perm_code"`
	Path string `json:"path"`
	ComponentPath string `json:"component_path"`
	Redirect string `json:"redirect"`
	RouteName string `json:"route_name"`
	Icon string `json:"icon"`
	Hidden string `json:"hidden"`
	KeepAlive string `json:"keep_alive"`
	Affix string `json:"affix"`
	Sort string `json:"sort"`
	Status string `json:"status"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 43. GET `/api/v1/resource/tree`

- **说明**：资源-树形列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`ResourceTreeReq`
- **Response 类型**：`ResourceTreeResp`

#### 入参

```golang
type ResourceTreeReq struct {
	Name string `form:"name,optional"`
	Type string `form:"type,optional"`
	Status string `form:"status,optional"`
}
```

#### 响应

```golang
type ResourceTreeResp struct {
	Items []ResourceTreeNode `json:"items"`
}
```

### 44. POST `/api/v1/resource/update`

- **说明**：资源-更新
- **鉴权**：Auth + OperLog
- **Request 类型**：`ResourceUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type ResourceUpdateReq struct {
	Id string `json:"id"`
	ParentId string `json:"parent_id,optional"`
	Name string `json:"name,optional"`
	Type string `json:"type,optional"`
	PermCode string `json:"perm_code,optional"`
	Path string `json:"path,optional"`
	ComponentPath string `json:"component_path,optional"`
	Redirect string `json:"redirect,optional"`
	RouteName string `json:"route_name,optional"`
	Icon string `json:"icon,optional"`
	Hidden string `json:"hidden,optional"`
	KeepAlive string `json:"keep_alive,optional"`
	Affix string `json:"affix,optional"`
	Sort string `json:"sort,optional"`
	Status string `json:"status,optional"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 审计

### 45. GET `/api/v1/audit/integrity_check`

- **说明**：审计-审计完整性巡检
- **鉴权**：Auth + OperLog
- **Request 类型**：`AuditIntegrityCheckReq`
- **Response 类型**：`AuditIntegrityCheckResp`

#### 入参

```golang
type AuditIntegrityCheckReq struct {
	Limit string `form:"limit,optional"`
}
```

#### 响应

```golang
type AuditIntegrityCheckResp struct {
	LoginOk string `json:"login_ok"`
	OperOk string `json:"oper_ok"`
	LoginChecked string `json:"login_checked"`
	OperChecked string `json:"oper_checked"`
	Message string `json:"message"`
}
```

### 46. GET `/api/v1/audit/login_export`

- **说明**：审计-登录日志导出
- **鉴权**：Auth + OperLog
- **响应形态**：二进制/文件流（或 CSV），**不走**统一 JSON 包络
- **Request 类型**：`AuditLoginExportReq`
- **Response 类型**：`-`

#### 入参

```golang
type AuditLoginExportReq struct {
	Username string `form:"username,optional"`
	Result string `form:"result,optional"`
	CreatedFrom string `form:"created_from,optional"` // 2006-01-02 15:04:05
	CreatedTo string `form:"created_to,optional"`
}
```

#### 响应

见上方「响应形态」；无 JSON `data` 结构（错误时可能返回 JSON 包络）。

### 47. GET `/api/v1/audit/login_page`

- **说明**：审计-登录日志分页
- **鉴权**：Auth + OperLog
- **Request 类型**：`AuditLoginPageReq`
- **Response 类型**：`AuditLoginPageResp`

#### 入参

```golang
type AuditLoginPageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	Username string `form:"username,optional"`
	Result string `form:"result,optional"`
}
```

#### 响应

```golang
type AuditLoginPageResp struct {
	Items []AuditLoginItem `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}
```

### 48. GET `/api/v1/audit/oper_export`

- **说明**：审计-操作日志导出
- **鉴权**：Auth + OperLog
- **响应形态**：二进制/文件流（或 CSV），**不走**统一 JSON 包络
- **Request 类型**：`AuditOperExportReq`
- **Response 类型**：`-`

#### 入参

```golang
type AuditOperExportReq struct {
	Username string `form:"username,optional"`
	Module string `form:"module,optional"`
	Result string `form:"result,optional"`
	CreatedFrom string `form:"created_from,optional"`
	CreatedTo string `form:"created_to,optional"`
}
```

#### 响应

见上方「响应形态」；无 JSON `data` 结构（错误时可能返回 JSON 包络）。

### 49. GET `/api/v1/audit/oper_page`

- **说明**：审计-操作日志分页
- **鉴权**：Auth + OperLog
- **Request 类型**：`AuditOperPageReq`
- **Response 类型**：`AuditOperPageResp`

#### 入参

```golang
type AuditOperPageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	Username string `form:"username,optional"`
	Module string `form:"module,optional"`
	Result string `form:"result,optional"`
}
```

#### 响应

```golang
type AuditOperPageResp struct {
	Items []AuditOperItem `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}
```

## 审计 / 我的日志

### 50. GET `/api/v1/audit/my_login_page`

- **说明**：审计-我的登录日志
- **鉴权**：Auth + OperLog
- **Request 类型**：`AuditLoginMyPageReq`
- **Response 类型**：`AuditLoginPageResp`

#### 入参

```golang
type AuditLoginMyPageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	Result string `form:"result,optional"`
}
```

#### 响应

```golang
type AuditLoginPageResp struct {
	Items []AuditLoginItem `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}
```

### 51. GET `/api/v1/audit/my_oper_page`

- **说明**：审计-我的操作日志
- **鉴权**：Auth + OperLog
- **Request 类型**：`AuditOperMyPageReq`
- **Response 类型**：`AuditOperPageResp`

#### 入参

```golang
type AuditOperMyPageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	Module string `form:"module,optional"`
	Result string `form:"result,optional"`
}
```

#### 响应

```golang
type AuditOperPageResp struct {
	Items []AuditOperItem `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}
```

## 配置

### 52. GET `/api/v1/config/detail`

- **说明**：配置-详情
- **鉴权**：Auth + OperLog
- **Request 类型**：`ConfigDetailReq`
- **Response 类型**：`ConfigItem`

#### 入参

```golang
type ConfigDetailReq struct {
	Id string `form:"id,optional"`
	ConfigKey string `form:"config_key,optional"`
}
```

#### 响应

```golang
type ConfigItem struct {
	Id string `json:"id"`
	ConfigKey string `json:"config_key"`
	ConfigValue string `json:"config_value"`
	ValueType string `json:"value_type"`
	GroupName string `json:"group_name"`
	Remark string `json:"remark"`
	Status string `json:"status"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 53. GET `/api/v1/config/page`

- **说明**：配置-分页列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`ConfigPageReq`
- **Response 类型**：`ConfigPageResp`

#### 入参

```golang
type ConfigPageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	GroupName string `form:"group_name,optional"`
	ConfigKey string `form:"config_key,optional"`
	Status string `form:"status,optional"`
}
```

#### 响应

```golang
type ConfigPageResp struct {
	Items []ConfigItem `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}

type ConfigItem struct {
	Id string `json:"id"`
	ConfigKey string `json:"config_key"`
	ConfigValue string `json:"config_value"`
	ValueType string `json:"value_type"`
	GroupName string `json:"group_name"`
	Remark string `json:"remark"`
	Status string `json:"status"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 54. GET `/api/v1/config/public`

- **说明**：配置-公开访问
- **鉴权**：公开
- **Request 类型**：`-`
- **Response 类型**：`ConfigPublicResp`

#### 入参

无请求体 / 无查询参数结构。

#### 响应

```golang
type ConfigPublicResp struct {
	Items []ConfigPublicItem `json:"items"`
}
```

### 55. POST `/api/v1/config/update`

- **说明**：配置-更新
- **鉴权**：Auth + OperLog
- **Request 类型**：`ConfigUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type ConfigUpdateReq struct {
	Items []ConfigUpdateItem `json:"items"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 配置 / 安全策略

### 56. GET `/api/v1/config/security/page`

- **说明**：配置-分页列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`SecurityConfigPageReq`
- **Response 类型**：`ConfigPageResp`

#### 入参

```golang
type SecurityConfigPageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	ConfigKey string `form:"config_key,optional"`
	Status string `form:"status,optional"`
}
```

#### 响应

```golang
type ConfigPageResp struct {
	Items []ConfigItem `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}

type ConfigItem struct {
	Id string `json:"id"`
	ConfigKey string `json:"config_key"`
	ConfigValue string `json:"config_value"`
	ValueType string `json:"value_type"`
	GroupName string `json:"group_name"`
	Remark string `json:"remark"`
	Status string `json:"status"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 57. POST `/api/v1/config/security/update`

- **说明**：配置-更新
- **鉴权**：Auth + OperLog
- **Request 类型**：`ConfigUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type ConfigUpdateReq struct {
	Items []ConfigUpdateItem `json:"items"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 字典

### 58. GET `/api/v1/dict/by_code`

- **说明**：字典-按编码查询
- **鉴权**：Auth + OperLog
- **Request 类型**：`DictByCodeReq`
- **Response 类型**：`DictByCodeResp`

#### 入参

```golang
type DictByCodeReq struct {
	DictCode string `form:"dict_code"`
}
```

#### 响应

```golang
type DictByCodeResp struct {
	Items []DictByCodeItem `json:"items"`
}
```

## 字典 / 类型

### 59. POST `/api/v1/dict/type/create`

- **说明**：字典-创建
- **鉴权**：Auth + OperLog
- **Request 类型**：`DictTypeCreateReq`
- **Response 类型**：`IdResp`

#### 入参

```golang
type DictTypeCreateReq struct {
	DictCode string `json:"dict_code"`
	Label string `json:"label"`
	Sort string `json:"sort,optional"`
	Status string `json:"status,optional"`
	Remark string `json:"remark,optional"`
}
```

#### 响应

```golang
type IdResp struct {
	Id string `json:"id"`
}
```

### 60. POST `/api/v1/dict/type/delete`

- **说明**：字典-删除
- **鉴权**：Auth + OperLog
- **Request 类型**：`IdsReq`
- **Response 类型**：`-`

#### 入参

```golang
type IdsReq struct {
	Ids []string `json:"ids"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 61. GET `/api/v1/dict/type/detail`

- **说明**：字典-详情
- **鉴权**：Auth + OperLog
- **Request 类型**：`DictTypeDetailReq`
- **Response 类型**：`DictInfo`

#### 入参

```golang
type DictTypeDetailReq struct {
	Id string `form:"id"`
}
```

#### 响应

```golang
type DictInfo struct {
	Id string `json:"id"`
	ParentId string `json:"parent_id"`
	DictCode string `json:"dict_code"`
	Label string `json:"label"`
	Value string `json:"value"`
	Sort string `json:"sort"`
	Status string `json:"status"`
	Remark string `json:"remark"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 62. GET `/api/v1/dict/type/page`

- **说明**：字典-分页列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`DictTypePageReq`
- **Response 类型**：`DictTypePageResp`

#### 入参

```golang
type DictTypePageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	DictCode string `form:"dict_code,optional"`
	Label string `form:"label,optional"`
	Status string `form:"status,optional"`
}
```

#### 响应

```golang
type DictTypePageResp struct {
	Items []DictInfo `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}

type DictInfo struct {
	Id string `json:"id"`
	ParentId string `json:"parent_id"`
	DictCode string `json:"dict_code"`
	Label string `json:"label"`
	Value string `json:"value"`
	Sort string `json:"sort"`
	Status string `json:"status"`
	Remark string `json:"remark"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 63. POST `/api/v1/dict/type/update`

- **说明**：字典-更新
- **鉴权**：Auth + OperLog
- **Request 类型**：`DictTypeUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type DictTypeUpdateReq struct {
	Id string `json:"id"`
	Label string `json:"label,optional"`
	Sort string `json:"sort,optional"`
	Status string `json:"status,optional"`
	Remark string `json:"remark,optional"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 字典 / 项

### 64. POST `/api/v1/dict/item/create`

- **说明**：字典-创建
- **鉴权**：Auth + OperLog
- **Request 类型**：`DictItemCreateReq`
- **Response 类型**：`IdResp`

#### 入参

```golang
type DictItemCreateReq struct {
	ParentId string `json:"parent_id"`
	Label string `json:"label"`
	Value string `json:"value"`
	Sort string `json:"sort,optional"`
	Status string `json:"status,optional"`
	Remark string `json:"remark,optional"`
}
```

#### 响应

```golang
type IdResp struct {
	Id string `json:"id"`
}
```

### 65. POST `/api/v1/dict/item/delete`

- **说明**：字典-删除
- **鉴权**：Auth + OperLog
- **Request 类型**：`IdsReq`
- **Response 类型**：`-`

#### 入参

```golang
type IdsReq struct {
	Ids []string `json:"ids"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 66. GET `/api/v1/dict/item/detail`

- **说明**：字典-详情
- **鉴权**：Auth + OperLog
- **Request 类型**：`DictItemDetailReq`
- **Response 类型**：`DictInfo`

#### 入参

```golang
type DictItemDetailReq struct {
	Id string `form:"id"`
}
```

#### 响应

```golang
type DictInfo struct {
	Id string `json:"id"`
	ParentId string `json:"parent_id"`
	DictCode string `json:"dict_code"`
	Label string `json:"label"`
	Value string `json:"value"`
	Sort string `json:"sort"`
	Status string `json:"status"`
	Remark string `json:"remark"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 67. GET `/api/v1/dict/item/page`

- **说明**：字典-分页列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`DictItemPageReq`
- **Response 类型**：`DictItemPageResp`

#### 入参

```golang
type DictItemPageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	ParentId string `form:"parent_id"`
	Label string `form:"label,optional"`
	Value string `form:"value,optional"`
	Status string `form:"status,optional"`
}
```

#### 响应

```golang
type DictItemPageResp struct {
	Items []DictInfo `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}

type DictInfo struct {
	Id string `json:"id"`
	ParentId string `json:"parent_id"`
	DictCode string `json:"dict_code"`
	Label string `json:"label"`
	Value string `json:"value"`
	Sort string `json:"sort"`
	Status string `json:"status"`
	Remark string `json:"remark"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 68. POST `/api/v1/dict/item/update`

- **说明**：字典-更新
- **鉴权**：Auth + OperLog
- **Request 类型**：`DictItemUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type DictItemUpdateReq struct {
	Id string `json:"id"`
	Label string `json:"label,optional"`
	Value string `json:"value,optional"`
	Sort string `json:"sort,optional"`
	Status string `json:"status,optional"`
	Remark string `json:"remark,optional"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 通知公告

### 69. POST `/api/v1/notice/create`

- **说明**：公告-创建
- **鉴权**：Auth + OperLog
- **Request 类型**：`NoticeCreateReq`
- **Response 类型**：`IdResp`

#### 入参

```golang
type NoticeCreateReq struct {
	Title string `json:"title"`
	Content string `json:"content"`
	Type string `json:"type"`
	Side string `json:"side"`
	Sort string `json:"sort,optional"`
	Remark string `json:"remark,optional"`
}
```

#### 响应

```golang
type IdResp struct {
	Id string `json:"id"`
}
```

### 70. POST `/api/v1/notice/delete`

- **说明**：公告-删除
- **鉴权**：Auth + OperLog
- **Request 类型**：`IdsReq`
- **Response 类型**：`-`

#### 入参

```golang
type IdsReq struct {
	Ids []string `json:"ids"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 71. GET `/api/v1/notice/detail`

- **说明**：公告-详情
- **鉴权**：Auth + OperLog
- **Request 类型**：`NoticeDetailReq`
- **Response 类型**：`NoticeInfo`

#### 入参

```golang
type NoticeDetailReq struct {
	Id string `form:"id"`
}
```

#### 响应

```golang
type NoticeInfo struct {
	Id string `json:"id"`
	Title string `json:"title"`
	Content string `json:"content"`
	Type string `json:"type"`
	Status string `json:"status"`
	Side string `json:"side"`
	Sort string `json:"sort"`
	PublishAt string `json:"publish_at"`
	Remark string `json:"remark"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 72. GET `/api/v1/notice/page`

- **说明**：公告-分页列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`NoticePageReq`
- **Response 类型**：`NoticePageResp`

#### 入参

```golang
type NoticePageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	Side string `form:"side,optional"`
	Title string `form:"title,optional"`
	Type string `form:"type,optional"`
	Status string `form:"status,optional"`
}
```

#### 响应

```golang
type NoticePageResp struct {
	Items []NoticeInfo `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}

type NoticeInfo struct {
	Id string `json:"id"`
	Title string `json:"title"`
	Content string `json:"content"`
	Type string `json:"type"`
	Status string `json:"status"`
	Side string `json:"side"`
	Sort string `json:"sort"`
	PublishAt string `json:"publish_at"`
	Remark string `json:"remark"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 73. GET `/api/v1/notice/published_detail`

- **说明**：公告-已发布公告详情
- **鉴权**：Auth + OperLog
- **Request 类型**：`NoticePublishedDetailReq`
- **Response 类型**：`NoticeInfo`

#### 入参

```golang
type NoticePublishedDetailReq struct {
	Id string `form:"id"`
}
```

#### 响应

```golang
type NoticeInfo struct {
	Id string `json:"id"`
	Title string `json:"title"`
	Content string `json:"content"`
	Type string `json:"type"`
	Status string `json:"status"`
	Side string `json:"side"`
	Sort string `json:"sort"`
	PublishAt string `json:"publish_at"`
	Remark string `json:"remark"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 74. GET `/api/v1/notice/published_page`

- **说明**：公告-已发布公告分页
- **鉴权**：Auth + OperLog
- **Request 类型**：`NoticePublishedPageReq`
- **Response 类型**：`NoticePageResp`

#### 入参

```golang
type NoticePublishedPageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	Side string `form:"side,optional"`
	Title string `form:"title,optional"`
	Type string `form:"type,optional"`
}
```

#### 响应

```golang
type NoticePageResp struct {
	Items []NoticeInfo `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}

type NoticeInfo struct {
	Id string `json:"id"`
	Title string `json:"title"`
	Content string `json:"content"`
	Type string `json:"type"`
	Status string `json:"status"`
	Side string `json:"side"`
	Sort string `json:"sort"`
	PublishAt string `json:"publish_at"`
	Remark string `json:"remark"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 75. POST `/api/v1/notice/update`

- **说明**：公告-更新
- **鉴权**：Auth + OperLog
- **Request 类型**：`NoticeUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type NoticeUpdateReq struct {
	Id string `json:"id"`
	Title string `json:"title,optional"`
	Content string `json:"content,optional"`
	Type string `json:"type,optional"`
	Status string `json:"status,optional"`
	Side string `json:"side,optional"`
	Sort string `json:"sort,optional"`
	Remark string `json:"remark,optional"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 文件

### 76. POST `/api/v1/file/delete`

- **说明**：文件-删除
- **鉴权**：Auth + OperLog
- **Request 类型**：`FileDeleteReq`
- **Response 类型**：`-`

#### 入参

```golang
type FileDeleteReq struct {
	Ids []string `json:"ids"`
	Source string `json:"source"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 77. GET `/api/v1/file/detail`

- **说明**：文件-详情
- **鉴权**：Auth + OperLog
- **Request 类型**：`FileDetailReq`
- **Response 类型**：`FileInfo`

#### 入参

```golang
type FileDetailReq struct {
	Id string `form:"id"`
	Source string `form:"source"`
}
```

#### 响应

```golang
type FileInfo struct {
	Id string `json:"id"`
	Source string `json:"source"`
	ObjectKey string `json:"object_key"`
	OriginalName string `json:"original_name"`
	ContentType string `json:"content_type"`
	SizeBytes string `json:"size_bytes"`
	MerkleSha256 string `json:"merkle_sha256"`
	ChunkCount string `json:"chunk_count"`
	Provider string `json:"provider"`
	AccessMode string `json:"access_mode"`
	BizType string `json:"biz_type"`
	BizId string `json:"biz_id"`
	Url string `json:"url,optional"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 78. GET `/api/v1/file/page`

- **说明**：文件-分页列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`FilePageReq`
- **Response 类型**：`FilePageResp`

#### 入参

```golang
type FilePageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	Source string `form:"source,optional"`
	OriginalName string `form:"original_name,optional"`
	ObjectKey string `form:"object_key,optional"`
	BizType string `form:"biz_type,optional"`
}
```

#### 响应

```golang
type FilePageResp struct {
	Items []FileInfo `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}

type FileInfo struct {
	Id string `json:"id"`
	Source string `json:"source"`
	ObjectKey string `json:"object_key"`
	OriginalName string `json:"original_name"`
	ContentType string `json:"content_type"`
	SizeBytes string `json:"size_bytes"`
	MerkleSha256 string `json:"merkle_sha256"`
	ChunkCount string `json:"chunk_count"`
	Provider string `json:"provider"`
	AccessMode string `json:"access_mode"`
	BizType string `json:"biz_type"`
	BizId string `json:"biz_id"`
	Url string `json:"url,optional"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

## 文件 / 下载

### 79. GET `/api/v1/file/download`

- **说明**：文件-下载文件流
- **鉴权**：Auth
- **响应形态**：二进制/文件流（或 CSV），**不走**统一 JSON 包络
- **Request 类型**：`FileKeyReq`
- **Response 类型**：`-`

#### 入参

```golang
type FileKeyReq struct {
	Key string `form:"key"`
}
```

#### 响应

见上方「响应形态」；无 JSON `data` 结构（错误时可能返回 JSON 包络）。

### 80. GET `/api/v1/file/download_url`

- **说明**：文件-获取下载 URL
- **鉴权**：Auth + OperLog
- **Request 类型**：`FileDownloadUrlReq`
- **Response 类型**：`FileDownloadUrlResp`

#### 入参

```golang
type FileDownloadUrlReq struct {
	Id string `form:"id"`
	Source string `form:"source"`
}
```

#### 响应

```golang
type FileDownloadUrlResp struct {
	DownloadUrl string `json:"download_url"`
	ExpiresAt string `json:"expires_at,optional"`
}
```

### 81. GET `/api/v1/file/public`

- **说明**：文件-公开访问
- **鉴权**：公开
- **响应形态**：二进制/文件流（或 CSV），**不走**统一 JSON 包络
- **Request 类型**：`FileKeyReq`
- **Response 类型**：`-`

#### 入参

```golang
type FileKeyReq struct {
	Key string `form:"key"`
}
```

#### 响应

见上方「响应形态」；无 JSON `data` 结构（错误时可能返回 JSON 包络）。

## 文件 / 上传

### 82. POST `/api/v1/file/upload/abort`

- **说明**：取消分片上传
- **鉴权**：Auth + OperLog
- **Request 类型**：`FileUploadAbortReq`
- **Response 类型**：`-`

#### 入参

```golang
type FileUploadAbortReq struct {
	ObjectKey string `json:"object_key"`
	UploadId string `json:"upload_id"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 83. POST `/api/v1/file/upload/complete`

- **说明**：完成分片上传
- **鉴权**：Auth + OperLog
- **Request 类型**：`FileUploadCompleteReq`
- **Response 类型**：`FileUploadCompleteResp`

#### 入参

```golang
type FileUploadCompleteReq struct {
	ObjectKey string `json:"object_key"`
	UploadId string `json:"upload_id"`
	MerkleSha256 string `json:"merkle_sha256,optional"`
	Parts []FileUploadCompletePart `json:"parts,optional"`
}
```

#### 响应

```golang
type FileUploadCompleteResp struct {
	Id string `json:"id"`
	ObjectKey string `json:"object_key"`
	Size string `json:"size"`
	MerkleSha256 string `json:"merkle_sha256"`
	ChunkCount string `json:"chunk_count"`
	Url string `json:"url,optional"`
}
```

### 84. POST `/api/v1/file/upload/init`

- **说明**：初始化分片上传
- **鉴权**：Auth + OperLog
- **Request 类型**：`FileUploadInitReq`
- **Response 类型**：`FileUploadInitResp`

#### 入参

```golang
type FileUploadInitReq struct {
	OriginalName string `json:"original_name"`
	ContentType string `json:"content_type,optional"`
	BizType string `json:"biz_type,optional"`
	BizId string `json:"biz_id,optional"`
}
```

#### 响应

```golang
type FileUploadInitResp struct {
	UploadId string `json:"upload_id"`
	ObjectKey string `json:"object_key"`
	Provider string `json:"provider"`
	AccessMode string `json:"access_mode"`
	ChunkSize string `json:"chunk_size"`
	MaxParts string `json:"max_parts"`
	UploadVia string `json:"upload_via"`
	PublicUrl string `json:"public_url,optional"`
}
```

### 85. PUT `/api/v1/file/upload/part`

- **说明**：上传分片（请求体为二进制）
- **鉴权**：Auth
- **请求体**：原始二进制分片内容（非 JSON）；query/form 见入参结构
- **Request 类型**：`FilePutPartReq`
- **Response 类型**：`FilePutPartResp`

#### 入参

```golang
type FilePutPartReq struct {
	Key string `form:"key"`
	UploadId string `form:"upload_id"`
	PartNumber string `form:"part_number"`
}
```

#### 响应

```golang
type FilePutPartResp struct {
	PartNumber string `json:"part_number"`
	Size string `json:"size"`
	Sha256 string `json:"sha256"`
}
```

### 86. POST `/api/v1/file/upload/part_url`

- **说明**：获取分片上传 URL
- **鉴权**：Auth + OperLog
- **Request 类型**：`FileUploadPartUrlReq`
- **Response 类型**：`FileUploadPartUrlResp`

#### 入参

```golang
type FileUploadPartUrlReq struct {
	ObjectKey string `json:"object_key"`
	UploadId string `json:"upload_id"`
	PartNumber string `json:"part_number"`
	Size string `json:"size,optional"`
	ChunkSha256 string `json:"chunk_sha256,optional"`
}
```

#### 响应

```golang
type FileUploadPartUrlResp struct {
	UploadUrl string `json:"upload_url"`
	Headers map[string]string `json:"headers,optional"`
	ExpiresAt string `json:"expires_at"`
}
```

### 87. GET `/api/v1/file/upload/parts`

- **说明**：已上传分片列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`FileUploadPartsReq`
- **Response 类型**：`FileUploadPartsResp`

#### 入参

```golang
type FileUploadPartsReq struct {
	ObjectKey string `form:"object_key"`
	UploadId string `form:"upload_id"`
}
```

#### 响应

```golang
type FileUploadPartsResp struct {
	Items []FileUploadPartItem `json:"items"`
}
```

## 快捷入口

### 88. POST `/api/v1/shortcut/create`

- **说明**：快捷入口-创建
- **鉴权**：Auth + OperLog
- **Request 类型**：`ShortcutCreateReq`
- **Response 类型**：`IdResp`

#### 入参

```golang
type ShortcutCreateReq struct {
	ResourceId string `json:"resource_id"`
	Sort string `json:"sort,optional"`
}
```

#### 响应

```golang
type IdResp struct {
	Id string `json:"id"`
}
```

### 89. POST `/api/v1/shortcut/delete`

- **说明**：快捷入口-删除
- **鉴权**：Auth + OperLog
- **Request 类型**：`IdsReq`
- **Response 类型**：`-`

#### 入参

```golang
type IdsReq struct {
	Ids []string `json:"ids"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 90. GET `/api/v1/shortcut/list`

- **说明**："拉当前用户快捷入口；登录即可，结果集有上限"
- **鉴权**：Auth + OperLog
- **Request 类型**：`-`
- **Response 类型**：`ShortcutListResp`

#### 入参

无请求体 / 无查询参数结构。

#### 响应

```golang
type ShortcutListResp struct {
	Items []ShortcutItem `json:"items"`
}
```

### 91. POST `/api/v1/shortcut/update`

- **说明**：快捷入口-更新
- **鉴权**：Auth + OperLog
- **Request 类型**：`ShortcutUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type ShortcutUpdateReq struct {
	Id string `json:"id"`
	ResourceId string `json:"resource_id,optional"`
	Sort string `json:"sort,optional"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 门户用户（biz_user）

### 92. POST `/api/v1/biz/user/create`

- **说明**：门户用户-创建
- **鉴权**：Auth + OperLog
- **Request 类型**：`BizUserCreateReq`
- **Response 类型**：`IdResp`

#### 入参

```golang
type BizUserCreateReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname,optional"`
	Status string `json:"status,optional"`
}
```

#### 响应

```golang
type IdResp struct {
	Id string `json:"id"`
}
```

### 93. POST `/api/v1/biz/user/delete`

- **说明**：门户用户-删除
- **鉴权**：Auth + OperLog
- **Request 类型**：`IdsReq`
- **Response 类型**：`-`

#### 入参

```golang
type IdsReq struct {
	Ids []string `json:"ids"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 94. GET `/api/v1/biz/user/detail`

- **说明**：门户用户-详情
- **鉴权**：Auth + OperLog
- **Request 类型**：`BizUserDetailReq`
- **Response 类型**：`BizUserItem`

#### 入参

```golang
type BizUserDetailReq struct {
	Id string `form:"id"`
}
```

#### 响应

```golang
type BizUserItem struct {
	Id string `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Status string `json:"status"`
	FailCount string `json:"fail_count"`
	LockedUntil string `json:"locked_until"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 95. GET `/api/v1/biz/user/page`

- **说明**：门户用户-分页列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`BizUserPageReq`
- **Response 类型**：`BizUserPageResp`

#### 入参

```golang
type BizUserPageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	Username string `form:"username,optional"`
	Status string `form:"status,optional"`
}
```

#### 响应

```golang
type BizUserPageResp struct {
	Items []BizUserItem `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}

type BizUserItem struct {
	Id string `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Status string `json:"status"`
	FailCount string `json:"fail_count"`
	LockedUntil string `json:"locked_until"`
	CreatedBy string `json:"created_by"`
	UpdatedBy string `json:"updated_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 96. POST `/api/v1/biz/user/unlock`

- **说明**：门户用户-解锁
- **鉴权**：Auth + OperLog
- **Request 类型**：`BizUserUnlockReq`
- **Response 类型**：`-`

#### 入参

```golang
type BizUserUnlockReq struct {
	Id string `json:"id"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 97. POST `/api/v1/biz/user/update`

- **说明**：门户用户-更新
- **鉴权**：Auth + OperLog
- **Request 类型**：`BizUserUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type BizUserUpdateReq struct {
	Id string `json:"id"`
	Nickname string `json:"nickname,optional"`
	Password string `json:"password,optional"`
	Status string `json:"status,optional"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 在线会话

### 98. POST `/api/v1/session/kick`

- **说明**：会话-踢出会话
- **鉴权**：Auth + OperLog
- **Request 类型**：`SessionKickReq`
- **Response 类型**：`-`

#### 入参

```golang
type SessionKickReq struct {
	Realm string `json:"realm"`
	UserId string `json:"user_id"`
	TokenId string `json:"token_id,optional"` // 空则踢该用户全部
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 99. GET `/api/v1/session/page`

- **说明**：会话-分页列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`SessionPageReq`
- **Response 类型**：`SessionPageResp`

#### 入参

```golang
type SessionPageReq struct {
	Page string `form:"page"`
	PageSize string `form:"page_size"`
	Realm string `form:"realm,optional"` // admin | biz；缺省由逻辑返回业务错误
	Username string `form:"username,optional"`
}
```

#### 响应

```golang
type SessionPageResp struct {
	Items []SessionItem `json:"items"`
	Page string `json:"page"`
	PageSize string `json:"page_size"`
	Total string `json:"total"`
}
```

### 100. GET `/api/v1/session/stats`

- **说明**：会话-会话统计
- **鉴权**：Auth + OperLog
- **Request 类型**：`-`
- **Response 类型**：`SessionStatsResp`

#### 入参

无请求体 / 无查询参数结构。

#### 响应

```golang
type SessionStatsResp struct {
	OnlineTotal string `json:"online_total"`
	IssuedTotal string `json:"issued_total"`
	Issued1h string `json:"issued_1h"`
	AdminOnline string `json:"admin_online"`
	BizOnline string `json:"biz_online"`
	AdminRatioPct string `json:"admin_ratio_pct"`
	BizRatioPct string `json:"biz_ratio_pct"`
}
```

### 101. GET `/api/v1/session/tokens`

- **说明**：会话-会话 Token 列表
- **鉴权**：Auth + OperLog
- **Request 类型**：`SessionTokensReq`
- **Response 类型**：`SessionTokensResp`

#### 入参

```golang
type SessionTokensReq struct {
	Realm string `form:"realm"`
	UserId string `form:"user_id"`
}
```

#### 响应

```golang
type SessionTokensResp struct {
	Items []SessionTokenItem `json:"items"`
}
```

---

共 **101** 个接口。
