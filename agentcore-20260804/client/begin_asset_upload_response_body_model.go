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
	// 返回 assetId、uploadId 和当前 status。仅有效的 UPLOADING 会话返回上传地址。携带 sourceETag 复用会话且状态为 PENDING、PROCESSING 或 COMPLETED 时，无需再次上传或确认。未携带 sourceETag、使用相同 clientToken 重试并收到 PENDING 时，请重试 CompleteAssetUpload。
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
	// 上传地址的过期时间，采用 ISO 8601 格式，时区为 UTC。
	//
	// example:
	//
	// 2026-10-27T02:15:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// PUT 上传时必须原样携带的请求头，包括 Content-Type。请勿修改或省略参与签名的请求头。
	//
	// example:
	//
	// {"Content-Type":"application/pdf"}
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// 当前上传或处理状态。新建会话为 UPLOADING，复用会话时返回实际状态。
	//
	// example:
	//
	// UPLOADING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 上传会话标识。PUT 成功后，调用 CompleteAssetUpload 时须原样传入。
	//
	// example:
	//
	// upload-001
	UploadId *string `json:"uploadId,omitempty" xml:"uploadId,omitempty"`
	// 临时 PUT 上传地址，仅在上传会话有效且状态为 UPLOADING 时返回。请勿记录签名地址。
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
