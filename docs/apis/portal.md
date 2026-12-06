# 门户服务（portal）API

> 由 `goctl api doc` 从 `portal.api` 生成后人工润色。

- 服务：`portal`
- 默认端口：`8890`
- 路径前缀：`/api/v1`
- 统一响应包络见 [README.md](./README.md)；下列「响应」描述的是 `data` 载荷。
- 接口数：**27**

## 模块

- 认证（6）
- 认证 / 邮箱（3）
- 认证 / 密码（3）
- 个人中心（2）
- 个人中心 / 头像（2）
- 配置（1）
- 字典（1）
- 文件 / 下载（3）
- 文件 / 上传（6）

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
	LoginType string `json:"login_type,optional"`
	Username string `json:"username,optional"`
	Password string `json:"password,optional"`
	Email string `json:"email,optional"`
	OtpCode string `json:"otp_code,optional"`
	Channel string `json:"channel,optional"`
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

### 4. GET `/api/v1/auth/public/key`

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

### 6. POST `/api/v1/auth/register`

- **说明**：认证-注册
- **鉴权**：公开
- **Request 类型**：`RegisterReq`
- **Response 类型**：`-`

#### 入参

```golang
type RegisterReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname,optional"`
	Email string `json:"email,optional"`
	CaptchaId string `json:"captcha_id"`
	CaptchaCode string `json:"captcha_code"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 认证 / 邮箱

### 7. POST `/api/v1/auth/email/bind/confirm`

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

### 8. POST `/api/v1/auth/email/bind/send/code`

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

### 9. POST `/api/v1/auth/email/send/code`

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

### 10. POST `/api/v1/auth/password/change`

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

### 11. POST `/api/v1/auth/password/forgot/reset`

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

### 12. POST `/api/v1/auth/password/forgot/send/code`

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

## 个人中心

### 13. GET `/api/v1/profile/me`

- **说明**：个人中心-当前用户信息
- **鉴权**：Auth
- **Request 类型**：`-`
- **Response 类型**：`MeResp`

#### 入参

无请求体 / 无查询参数结构。

#### 响应

```golang
type MeResp struct {
	Id string `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar string `json:"avatar"`
	Email string `json:"email"`
	Status string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
```

### 14. POST `/api/v1/profile/update`

- **说明**：个人中心-更新
- **鉴权**：Auth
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

## 个人中心 / 头像

### 15. GET `/api/v1/profile/avatar`

- **说明**：获取头像
- **鉴权**：公开
- **响应形态**：二进制/文件流（或 CSV），**不走**统一 JSON 包络
- **Request 类型**：`ProfileAvatarGetReq`
- **Response 类型**：`-`

#### 入参

```golang
type ProfileAvatarGetReq struct {
	Id string `form:"id"`
}
```

#### 响应

见上方「响应形态」；无 JSON `data` 结构（错误时可能返回 JSON 包络）。

### 16. POST `/api/v1/profile/avatar/update`

- **说明**：更新头像
- **鉴权**：Auth
- **Request 类型**：`ProfileAvatarUpdateReq`
- **Response 类型**：`-`

#### 入参

```golang
type ProfileAvatarUpdateReq struct {
	Avatar string `json:"avatar"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

## 配置

### 17. GET `/api/v1/config/public`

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

## 字典

### 18. GET `/api/v1/dict/by/code`

- **说明**：字典-按编码查询
- **鉴权**：公开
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

## 文件 / 下载

### 19. GET `/api/v1/file/download`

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

### 20. GET `/api/v1/file/download/url`

- **说明**：文件-获取下载 URL
- **鉴权**：Auth + OperLog
- **Request 类型**：`FileDownloadUrlReq`
- **Response 类型**：`FileDownloadUrlResp`

#### 入参

```golang
type FileDownloadUrlReq struct {
	Id string `form:"id"`
}
```

#### 响应

```golang
type FileDownloadUrlResp struct {
	DownloadUrl string `json:"download_url"`
	ExpiresAt string `json:"expires_at,optional"`
}
```

### 21. GET `/api/v1/file/public`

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

### 22. POST `/api/v1/file/upload/abort`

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

### 23. POST `/api/v1/file/upload/complete`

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

### 24. POST `/api/v1/file/upload/init`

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

### 25. PUT `/api/v1/file/upload/part`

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

### 26. POST `/api/v1/file/upload/part/url`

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

### 27. GET `/api/v1/file/upload/parts`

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

---

共 **27** 个接口。
