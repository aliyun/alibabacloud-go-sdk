// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUploadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CreateUploadResponseBodyData) *CreateUploadResponseBody
	GetData() *CreateUploadResponseBodyData
	SetRequestId(v string) *CreateUploadResponseBody
	GetRequestId() *string
}

type CreateUploadResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	Data *CreateUploadResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateUploadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateUploadResponseBody) GoString() string {
	return s.String()
}

func (s *CreateUploadResponseBody) GetData() *CreateUploadResponseBodyData {
	return s.Data
}

func (s *CreateUploadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateUploadResponseBody) SetData(v *CreateUploadResponseBodyData) *CreateUploadResponseBody {
	s.Data = v
	return s
}

func (s *CreateUploadResponseBody) SetRequestId(v string) *CreateUploadResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateUploadResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateUploadResponseBodyData struct {
	// 客户端期望的文件 SHA-256 摘要，用于上传校验。
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	ExpectedSha256 *string `json:"ExpectedSha256,omitempty" xml:"ExpectedSha256,omitempty"`
	// 过期时刻，示例使用 ISO 8601 格式。
	//
	// example:
	//
	// 2026-11-12T00:00:00Z
	ExpiresAt *string `json:"ExpiresAt,omitempty" xml:"ExpiresAt,omitempty"`
	// 表单字段。
	FormFields map[string]*string `json:"FormFields,omitempty" xml:"FormFields,omitempty"`
	// 业务响应的 HTTP 头，例如 Content-Type。
	Headers map[string]*string `json:"Headers,omitempty" xml:"Headers,omitempty"`
	// 方式。
	//
	// example:
	//
	// PUT
	Method *string `json:"Method,omitempty" xml:"Method,omitempty"`
	// 用途。
	//
	// example:
	//
	// CHAT_ATTACHMENT
	Purpose *string `json:"Purpose,omitempty" xml:"Purpose,omitempty"`
	// 上传授权要求的文件大小，单位为字节。
	//
	// example:
	//
	// 128
	RequiredSizeBytes *int64 `json:"RequiredSizeBytes,omitempty" xml:"RequiredSizeBytes,omitempty"`
	// 上传 ID。
	//
	// example:
	//
	// 62911584-31ea-5300-a449-e1d87f2cb843
	UploadId *string `json:"UploadId,omitempty" xml:"UploadId,omitempty"`
	// 访问资源的 URL。
	//
	// example:
	//
	// https://example.com/artifacts/report.json
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s CreateUploadResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateUploadResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateUploadResponseBodyData) GetExpectedSha256() *string {
	return s.ExpectedSha256
}

func (s *CreateUploadResponseBodyData) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *CreateUploadResponseBodyData) GetFormFields() map[string]*string {
	return s.FormFields
}

func (s *CreateUploadResponseBodyData) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateUploadResponseBodyData) GetMethod() *string {
	return s.Method
}

func (s *CreateUploadResponseBodyData) GetPurpose() *string {
	return s.Purpose
}

func (s *CreateUploadResponseBodyData) GetRequiredSizeBytes() *int64 {
	return s.RequiredSizeBytes
}

func (s *CreateUploadResponseBodyData) GetUploadId() *string {
	return s.UploadId
}

func (s *CreateUploadResponseBodyData) GetUrl() *string {
	return s.Url
}

func (s *CreateUploadResponseBodyData) SetExpectedSha256(v string) *CreateUploadResponseBodyData {
	s.ExpectedSha256 = &v
	return s
}

func (s *CreateUploadResponseBodyData) SetExpiresAt(v string) *CreateUploadResponseBodyData {
	s.ExpiresAt = &v
	return s
}

func (s *CreateUploadResponseBodyData) SetFormFields(v map[string]*string) *CreateUploadResponseBodyData {
	s.FormFields = v
	return s
}

func (s *CreateUploadResponseBodyData) SetHeaders(v map[string]*string) *CreateUploadResponseBodyData {
	s.Headers = v
	return s
}

func (s *CreateUploadResponseBodyData) SetMethod(v string) *CreateUploadResponseBodyData {
	s.Method = &v
	return s
}

func (s *CreateUploadResponseBodyData) SetPurpose(v string) *CreateUploadResponseBodyData {
	s.Purpose = &v
	return s
}

func (s *CreateUploadResponseBodyData) SetRequiredSizeBytes(v int64) *CreateUploadResponseBodyData {
	s.RequiredSizeBytes = &v
	return s
}

func (s *CreateUploadResponseBodyData) SetUploadId(v string) *CreateUploadResponseBodyData {
	s.UploadId = &v
	return s
}

func (s *CreateUploadResponseBodyData) SetUrl(v string) *CreateUploadResponseBodyData {
	s.Url = &v
	return s
}

func (s *CreateUploadResponseBodyData) Validate() error {
	return dara.Validate(s)
}
