// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBeginAssetUploadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *BeginAssetUploadResponseBody
	GetCode() *string
	SetData(v *BeginAssetUploadResponseBodyData) *BeginAssetUploadResponseBody
	GetData() *BeginAssetUploadResponseBodyData
	SetHttpStatusCode(v int32) *BeginAssetUploadResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *BeginAssetUploadResponseBody
	GetMessage() *string
	SetRequestId(v string) *BeginAssetUploadResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *BeginAssetUploadResponseBody
	GetSuccess() *bool
}

type BeginAssetUploadResponseBody struct {
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 包含 assetId、uploadId、实际 status、contentType，以及有效 UPLOADING 会话的 uploadUrl、headers 和 expiresAt。携带 sourceETag 的 Begin 复用当前上传目标时，可返回 PENDING、PROCESSING 或 COMPLETED，此时不返回上传地址，无需再次上传或确认；应依据 status 判断是否完成。显式提供相同 clientToken 且未传 sourceETag 的 PENDING 重放仍须通过 CompleteAssetUpload 补交调度。完成 PUT 上传后，CompleteAssetUpload 必须传回此 uploadId。uploadUrl 统一使用 OSS 公网地址；不返回固定上传方法或固定大小上限。签名到期不代表上传意图失效。
	Data *BeginAssetUploadResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	Success   *bool   `json:"success,omitempty" xml:"success,omitempty"`
}

func (s BeginAssetUploadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BeginAssetUploadResponseBody) GoString() string {
	return s.String()
}

func (s *BeginAssetUploadResponseBody) GetCode() *string {
	return s.Code
}

func (s *BeginAssetUploadResponseBody) GetData() *BeginAssetUploadResponseBodyData {
	return s.Data
}

func (s *BeginAssetUploadResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *BeginAssetUploadResponseBody) GetMessage() *string {
	return s.Message
}

func (s *BeginAssetUploadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BeginAssetUploadResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *BeginAssetUploadResponseBody) SetCode(v string) *BeginAssetUploadResponseBody {
	s.Code = &v
	return s
}

func (s *BeginAssetUploadResponseBody) SetData(v *BeginAssetUploadResponseBodyData) *BeginAssetUploadResponseBody {
	s.Data = v
	return s
}

func (s *BeginAssetUploadResponseBody) SetHttpStatusCode(v int32) *BeginAssetUploadResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *BeginAssetUploadResponseBody) SetMessage(v string) *BeginAssetUploadResponseBody {
	s.Message = &v
	return s
}

func (s *BeginAssetUploadResponseBody) SetRequestId(v string) *BeginAssetUploadResponseBody {
	s.RequestId = &v
	return s
}

func (s *BeginAssetUploadResponseBody) SetSuccess(v bool) *BeginAssetUploadResponseBody {
	s.Success = &v
	return s
}

func (s *BeginAssetUploadResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BeginAssetUploadResponseBodyData struct {
	// 本次上传所属资产的稳定 ID。
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// 平台校验或推导后的原件 MIME 类型；返回上传签名时与 headers 中的 Content-Type 一致，上传必须原样携带。
	//
	// example:
	//
	// application/pdf
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// ISO 8601 UTC 时间，仅随有效 UPLOADING 会话的 uploadUrl 返回；客户端 token 幂等重放（须显式提供并命中最近一次 Begin 保存的 token）或来源版本去重命中有效上传会话时可获取刷新后的签名。签名过期不等于上传意图过期。
	//
	// example:
	//
	// 2026-10-27T02:15:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// 仅随有效 UPLOADING 会话的 uploadUrl 返回。上传必须原样带入的签名请求头，包括 Content-Type 及不可覆盖写入约束所需的头；不得自行增加、更改或省略参与签名的头。旧上传地址也不得改写已存在的原件对象。
	//
	// example:
	//
	// {"Content-Type":"application/pdf"}
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// 新登记上传为 UPLOADING；客户端 token 幂等重放（须显式提供并命中最近一次 Begin 保存的 token）或来源版本去重均返回实际状态，仅 UPLOADING 且上传意图有效时可签发 URL。携带 sourceETag 的 Begin 复用当前上传目标时，可返回 PENDING、PROCESSING 或 COMPLETED，无需再次上传或确认；PENDING 按相同 taskKey 补交调度，不递增加工代次。显式提供相同 clientToken 且未传 sourceETag 的 PENDING 重放仍须通过 CompleteAssetUpload 补交调度。版本相同不表示处理完成。客户端 token 幂等命中 FAILED 时返回失败状态；新的上传意图遇到 FAILED 或上传意图过期时按规则创建新会话。
	//
	// example:
	//
	// UPLOADING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 本次上传会话的稳定标识，完成 PUT 上传后调用 CompleteAssetUpload 时必传。客户端提供的 clientToken 命中最近一次 Begin 保存的 token 且规范化请求相同，或指定稳定 assetId、overwrite=true 并满足 sourceETag 去重条件时复用当前 uploadId 和加工代次；来源版本去重不要求提供 clientToken。其他合法的新上传意图生成新的 uploadId 和内部原件路径，未提供 clientToken 不保证跨请求重试幂等。
	//
	// example:
	//
	// upload-001
	UploadId *string `json:"uploadId,omitempty" xml:"uploadId,omitempty"`
	// 仅限该资产原件对象的短期预签名 PUT URL，统一使用 OSS 公网地址；仅 UPLOADING 且上传意图有效时返回。客户端 token 幂等重放（须显式提供并命中最近一次 Begin 保存的 token）或来源版本去重命中有效上传会话时刷新同一对象路径的签名，不用于覆盖已确认上传的原件；PENDING、PROCESSING、COMPLETED 或 FAILED 均不返回。不得记录到普通日志。
	//
	// example:
	//
	// https://example.com/tenants/1234567890123456/workspaces/ws-001/kb/kb-001/assets/asset-001/original/upload-001/source?signature=REDACTED
	UploadUrl *string `json:"uploadUrl,omitempty" xml:"uploadUrl,omitempty"`
}

func (s BeginAssetUploadResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s BeginAssetUploadResponseBodyData) GoString() string {
	return s.String()
}

func (s *BeginAssetUploadResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *BeginAssetUploadResponseBodyData) GetContentType() *string {
	return s.ContentType
}

func (s *BeginAssetUploadResponseBodyData) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *BeginAssetUploadResponseBodyData) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BeginAssetUploadResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *BeginAssetUploadResponseBodyData) GetUploadId() *string {
	return s.UploadId
}

func (s *BeginAssetUploadResponseBodyData) GetUploadUrl() *string {
	return s.UploadUrl
}

func (s *BeginAssetUploadResponseBodyData) SetAssetId(v string) *BeginAssetUploadResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *BeginAssetUploadResponseBodyData) SetContentType(v string) *BeginAssetUploadResponseBodyData {
	s.ContentType = &v
	return s
}

func (s *BeginAssetUploadResponseBodyData) SetExpiresAt(v string) *BeginAssetUploadResponseBodyData {
	s.ExpiresAt = &v
	return s
}

func (s *BeginAssetUploadResponseBodyData) SetHeaders(v map[string]*string) *BeginAssetUploadResponseBodyData {
	s.Headers = v
	return s
}

func (s *BeginAssetUploadResponseBodyData) SetStatus(v string) *BeginAssetUploadResponseBodyData {
	s.Status = &v
	return s
}

func (s *BeginAssetUploadResponseBodyData) SetUploadId(v string) *BeginAssetUploadResponseBodyData {
	s.UploadId = &v
	return s
}

func (s *BeginAssetUploadResponseBodyData) SetUploadUrl(v string) *BeginAssetUploadResponseBodyData {
	s.UploadUrl = &v
	return s
}

func (s *BeginAssetUploadResponseBodyData) Validate() error {
	return dara.Validate(s)
}
