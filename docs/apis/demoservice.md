# 示例服务（demoservice）API

> 由 `goctl api doc` 从 `demoservice.api` 生成后人工润色。

- 服务：`demoservice`
- 默认端口：`8889`
- 路径前缀：`/api/v1`
- 统一响应包络见 [README.md](./README.md)；下列「响应」描述的是 `data` 载荷。
- 接口数：**10**

## 模块

- 示例（1）
- 文件（1）
- 文件 / 上传（6）
- 文件 / 下载（2）

## 示例

### 1. GET `/api/v1/hello`

- **说明**：Hello 示例
- **鉴权**：公开
- **Request 类型**：`HelloReq`
- **Response 类型**：`HelloResp`

#### 入参

```golang
type HelloReq struct {
	UserId string `form:"user_id,optional"`
}
```

#### 响应

```golang
type HelloResp struct {
	Message string `json:"message"`
	UserId string `json:"user_id"`
}
```

## 文件

### 2. GET `/api/v1/file/head`

- **说明**：文件-文件元信息
- **鉴权**：公开
- **Request 类型**：`FileHeadReq`
- **Response 类型**：`FileHeadResp`

#### 入参

```golang
type FileHeadReq struct {
	Key string `form:"key"`
}
```

#### 响应

```golang
type FileHeadResp struct {
	Key string `json:"key"`
	Size string `json:"size"`
	MerkleSha256 string `json:"merkle_sha256"`
	ChunkCount string `json:"chunk_count"`
	PublicUrl string `json:"public_url,optional"`
}
```

## 文件 / 上传

### 3. POST `/api/v1/file/upload/abort`

- **说明**：取消分片上传
- **鉴权**：公开
- **Request 类型**：`FileUploadAbortReq`
- **Response 类型**：`-`

#### 入参

```golang
type FileUploadAbortReq struct {
	Key string `json:"key"`
	UploadId string `json:"upload_id"`
}
```

#### 响应

无业务 `data`（成功时包络中可无 `data` 字段）。

### 4. POST `/api/v1/file/upload/complete`

- **说明**：完成分片上传
- **鉴权**：公开
- **Request 类型**：`FileUploadCompleteReq`
- **Response 类型**：`FileUploadCompleteResp`

#### 入参

```golang
type FileUploadCompleteReq struct {
	Key string `json:"key"`
	UploadId string `json:"upload_id"`
	MerkleSha256 string `json:"merkle_sha256,optional"`
	Parts []FileUploadCompletePart `json:"parts,optional"`
}
```

#### 响应

```golang
type FileUploadCompleteResp struct {
	Key string `json:"key"`
	Size string `json:"size"`
	MerkleSha256 string `json:"merkle_sha256"`
	ChunkCount string `json:"chunk_count"`
	PublicUrl string `json:"public_url,optional"`
}
```

### 5. POST `/api/v1/file/upload/init`

- **说明**：初始化分片上传
- **鉴权**：公开
- **Request 类型**：`FileUploadInitReq`
- **Response 类型**：`FileUploadInitResp`

#### 入参

```golang
type FileUploadInitReq struct {
	Key string `json:"key"`
	ContentType string `json:"content_type,optional"`
}
```

#### 响应

```golang
type FileUploadInitResp struct {
	UploadId string `json:"upload_id"`
	Provider string `json:"provider"`
	AccessMode string `json:"access_mode"`
	ChunkSize string `json:"chunk_size"`
	MaxParts string `json:"max_parts"`
	UploadVia string `json:"upload_via"`
	PublicUrl string `json:"public_url,optional"`
}
```

### 6. PUT `/api/v1/file/upload/part`

- **说明**：上传分片（请求体为二进制）
- **鉴权**：公开
- **请求体**：原始二进制分片内容（非 JSON）；query/form 见入参结构
- **Request 类型**：`FileUploadPartsReq`
- **Response 类型**：`FilePutPartResp`

#### 入参

```golang
type FileUploadPartsReq struct {
	Key string `form:"key"`
	UploadId string `form:"upload_id"`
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

### 7. POST `/api/v1/file/upload/part_url`

- **说明**：获取分片上传 URL
- **鉴权**：公开
- **Request 类型**：`FileUploadPartUrlReq`
- **Response 类型**：`FileUploadPartUrlResp`

#### 入参

```golang
type FileUploadPartUrlReq struct {
	Key string `json:"key"`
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

### 8. GET `/api/v1/file/upload/parts`

- **说明**：已上传分片列表
- **鉴权**：公开
- **Request 类型**：`FileUploadPartsReq`
- **Response 类型**：`FileUploadPartsResp`

#### 入参

```golang
type FileUploadPartsReq struct {
	Key string `form:"key"`
	UploadId string `form:"upload_id"`
}
```

#### 响应

```golang
type FileUploadPartsResp struct {
	Items []FileUploadPartItem `json:"items"`
}
```

## 文件 / 下载

### 9. GET `/api/v1/file/download`

- **说明**：文件-下载文件流
- **鉴权**：公开
- **响应形态**：二进制/文件流（或 CSV），**不走**统一 JSON 包络
- **Request 类型**：`FileHeadReq`
- **Response 类型**：`-`

#### 入参

```golang
type FileHeadReq struct {
	Key string `form:"key"`
}
```

#### 响应

见上方「响应形态」；无 JSON `data` 结构（错误时可能返回 JSON 包络）。

### 10. GET `/api/v1/file/public`

- **说明**：文件-公开访问
- **鉴权**：公开
- **响应形态**：二进制/文件流（或 CSV），**不走**统一 JSON 包络
- **Request 类型**：`FileHeadReq`
- **Response 类型**：`-`

#### 入参

```golang
type FileHeadReq struct {
	Key string `form:"key"`
}
```

#### 响应

见上方「响应形态」；无 JSON `data` 结构（错误时可能返回 JSON 包络）。

---

共 **10** 个接口。
