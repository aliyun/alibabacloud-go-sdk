// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCompleteUploadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CompleteUploadResponseBodyData) *CompleteUploadResponseBody
	GetData() *CompleteUploadResponseBodyData
	SetRequestId(v string) *CompleteUploadResponseBody
	GetRequestId() *string
}

type CompleteUploadResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	Data *CompleteUploadResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CompleteUploadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CompleteUploadResponseBody) GoString() string {
	return s.String()
}

func (s *CompleteUploadResponseBody) GetData() *CompleteUploadResponseBodyData {
	return s.Data
}

func (s *CompleteUploadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CompleteUploadResponseBody) SetData(v *CompleteUploadResponseBodyData) *CompleteUploadResponseBody {
	s.Data = v
	return s
}

func (s *CompleteUploadResponseBody) SetRequestId(v string) *CompleteUploadResponseBody {
	s.RequestId = &v
	return s
}

func (s *CompleteUploadResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CompleteUploadResponseBodyData struct {
	// 实际文件大小，单位为字节。
	//
	// example:
	//
	// 16
	ActualSizeBytes *int64 `json:"ActualSizeBytes,omitempty" xml:"ActualSizeBytes,omitempty"`
	// 错误。
	Error *CompleteUploadResponseBodyDataError `json:"Error,omitempty" xml:"Error,omitempty" type:"Struct"`
	// 过期时刻，示例使用 ISO 8601 格式。
	//
	// example:
	//
	// 2026-11-12T00:00:00Z
	ExpiresAt *string `json:"ExpiresAt,omitempty" xml:"ExpiresAt,omitempty"`
	// 文件名称。
	//
	// example:
	//
	// login.md
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// 材料引用。
	MaterialRef *CompleteUploadResponseBodyDataMaterialRef `json:"MaterialRef,omitempty" xml:"MaterialRef,omitempty" type:"Struct"`
	// 上传文件解析任务的状态。
	//
	// example:
	//
	// processing
	ParseStatus *string `json:"ParseStatus,omitempty" xml:"ParseStatus,omitempty"`
	// 用途。
	//
	// example:
	//
	// CHAT_ATTACHMENT
	Purpose *string `json:"Purpose,omitempty" xml:"Purpose,omitempty"`
	// 当前资源或操作的处理状态。
	//
	// example:
	//
	// RUNNING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// 上传 ID。
	//
	// example:
	//
	// 62911584-31ea-5300-a449-e1d87f2cb843
	UploadId *string `json:"UploadId,omitempty" xml:"UploadId,omitempty"`
	// 服务端核验得到的文件 SHA-256 摘要。
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	VerifiedSha256 *string `json:"VerifiedSha256,omitempty" xml:"VerifiedSha256,omitempty"`
}

func (s CompleteUploadResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CompleteUploadResponseBodyData) GoString() string {
	return s.String()
}

func (s *CompleteUploadResponseBodyData) GetActualSizeBytes() *int64 {
	return s.ActualSizeBytes
}

func (s *CompleteUploadResponseBodyData) GetError() *CompleteUploadResponseBodyDataError {
	return s.Error
}

func (s *CompleteUploadResponseBodyData) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *CompleteUploadResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *CompleteUploadResponseBodyData) GetMaterialRef() *CompleteUploadResponseBodyDataMaterialRef {
	return s.MaterialRef
}

func (s *CompleteUploadResponseBodyData) GetParseStatus() *string {
	return s.ParseStatus
}

func (s *CompleteUploadResponseBodyData) GetPurpose() *string {
	return s.Purpose
}

func (s *CompleteUploadResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *CompleteUploadResponseBodyData) GetUploadId() *string {
	return s.UploadId
}

func (s *CompleteUploadResponseBodyData) GetVerifiedSha256() *string {
	return s.VerifiedSha256
}

func (s *CompleteUploadResponseBodyData) SetActualSizeBytes(v int64) *CompleteUploadResponseBodyData {
	s.ActualSizeBytes = &v
	return s
}

func (s *CompleteUploadResponseBodyData) SetError(v *CompleteUploadResponseBodyDataError) *CompleteUploadResponseBodyData {
	s.Error = v
	return s
}

func (s *CompleteUploadResponseBodyData) SetExpiresAt(v string) *CompleteUploadResponseBodyData {
	s.ExpiresAt = &v
	return s
}

func (s *CompleteUploadResponseBodyData) SetFileName(v string) *CompleteUploadResponseBodyData {
	s.FileName = &v
	return s
}

func (s *CompleteUploadResponseBodyData) SetMaterialRef(v *CompleteUploadResponseBodyDataMaterialRef) *CompleteUploadResponseBodyData {
	s.MaterialRef = v
	return s
}

func (s *CompleteUploadResponseBodyData) SetParseStatus(v string) *CompleteUploadResponseBodyData {
	s.ParseStatus = &v
	return s
}

func (s *CompleteUploadResponseBodyData) SetPurpose(v string) *CompleteUploadResponseBodyData {
	s.Purpose = &v
	return s
}

func (s *CompleteUploadResponseBodyData) SetStatus(v string) *CompleteUploadResponseBodyData {
	s.Status = &v
	return s
}

func (s *CompleteUploadResponseBodyData) SetUploadId(v string) *CompleteUploadResponseBodyData {
	s.UploadId = &v
	return s
}

func (s *CompleteUploadResponseBodyData) SetVerifiedSha256(v string) *CompleteUploadResponseBodyData {
	s.VerifiedSha256 = &v
	return s
}

func (s *CompleteUploadResponseBodyData) Validate() error {
	if s.Error != nil {
		if err := s.Error.Validate(); err != nil {
			return err
		}
	}
	if s.MaterialRef != nil {
		if err := s.MaterialRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CompleteUploadResponseBodyDataError struct {
	// 代码。
	//
	// example:
	//
	// ResourceNotFound
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// 消息。
	//
	// example:
	//
	// 登录用例已完成
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
}

func (s CompleteUploadResponseBodyDataError) String() string {
	return dara.Prettify(s)
}

func (s CompleteUploadResponseBodyDataError) GoString() string {
	return s.String()
}

func (s *CompleteUploadResponseBodyDataError) GetCode() *string {
	return s.Code
}

func (s *CompleteUploadResponseBodyDataError) GetMessage() *string {
	return s.Message
}

func (s *CompleteUploadResponseBodyDataError) SetCode(v string) *CompleteUploadResponseBodyDataError {
	s.Code = &v
	return s
}

func (s *CompleteUploadResponseBodyDataError) SetMessage(v string) *CompleteUploadResponseBodyDataError {
	s.Message = &v
	return s
}

func (s *CompleteUploadResponseBodyDataError) Validate() error {
	return dara.Validate(s)
}

type CompleteUploadResponseBodyDataMaterialRef struct {
	// 文件内容的 SHA-256 摘要，使用十六进制字符串表示。
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	Sha256 *string `json:"Sha256,omitempty" xml:"Sha256,omitempty"`
	// 内容大小，单位为字节。
	//
	// example:
	//
	// 128
	SizeBytes *int64 `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
	// 上传 ID。
	//
	// example:
	//
	// 62911584-31ea-5300-a449-e1d87f2cb843
	UploadId *string `json:"UploadId,omitempty" xml:"UploadId,omitempty"`
}

func (s CompleteUploadResponseBodyDataMaterialRef) String() string {
	return dara.Prettify(s)
}

func (s CompleteUploadResponseBodyDataMaterialRef) GoString() string {
	return s.String()
}

func (s *CompleteUploadResponseBodyDataMaterialRef) GetSha256() *string {
	return s.Sha256
}

func (s *CompleteUploadResponseBodyDataMaterialRef) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *CompleteUploadResponseBodyDataMaterialRef) GetUploadId() *string {
	return s.UploadId
}

func (s *CompleteUploadResponseBodyDataMaterialRef) SetSha256(v string) *CompleteUploadResponseBodyDataMaterialRef {
	s.Sha256 = &v
	return s
}

func (s *CompleteUploadResponseBodyDataMaterialRef) SetSizeBytes(v int64) *CompleteUploadResponseBodyDataMaterialRef {
	s.SizeBytes = &v
	return s
}

func (s *CompleteUploadResponseBodyDataMaterialRef) SetUploadId(v string) *CompleteUploadResponseBodyDataMaterialRef {
	s.UploadId = &v
	return s
}

func (s *CompleteUploadResponseBodyDataMaterialRef) Validate() error {
	return dara.Validate(s)
}
