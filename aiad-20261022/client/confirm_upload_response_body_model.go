// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfirmUploadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBucket(v string) *ConfirmUploadResponseBody
	GetBucket() *string
	SetEndpoint(v string) *ConfirmUploadResponseBody
	GetEndpoint() *string
	SetFileSize(v int64) *ConfirmUploadResponseBody
	GetFileSize() *int64
	SetMediaId(v string) *ConfirmUploadResponseBody
	GetMediaId() *string
	SetObjectKey(v string) *ConfirmUploadResponseBody
	GetObjectKey() *string
	SetRequestId(v string) *ConfirmUploadResponseBody
	GetRequestId() *string
	SetStatus(v string) *ConfirmUploadResponseBody
	GetStatus() *string
	SetSuccess(v bool) *ConfirmUploadResponseBody
	GetSuccess() *bool
	SetUploadRecordId(v string) *ConfirmUploadResponseBody
	GetUploadRecordId() *string
}

type ConfirmUploadResponseBody struct {
	// 本次上传目标 Bucket；调用方使用签发结果，不自行指定。
	Bucket *string `json:"Bucket,omitempty" xml:"Bucket,omitempty"`
	// 本次上传目标 OSS Endpoint。
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// 文件大小，字节。
	FileSize *int64 `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
	// 媒资业务 ID。
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// 本次上传目标对象键。
	ObjectKey *string `json:"ObjectKey,omitempty" xml:"ObjectKey,omitempty"`
	// 本次请求标识。
	//
	// This parameter is required.
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// 状态；不同模块的枚举见状态说明。
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// POP 成功响应固定为 true；由 PopResponseAdvice 在 DTO 外补充。
	//
	// This parameter is required.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// 上传记录业务句柄；值是服务端返回的字符串，不是自增主键。
	UploadRecordId *string `json:"UploadRecordId,omitempty" xml:"UploadRecordId,omitempty"`
}

func (s ConfirmUploadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ConfirmUploadResponseBody) GoString() string {
	return s.String()
}

func (s *ConfirmUploadResponseBody) GetBucket() *string {
	return s.Bucket
}

func (s *ConfirmUploadResponseBody) GetEndpoint() *string {
	return s.Endpoint
}

func (s *ConfirmUploadResponseBody) GetFileSize() *int64 {
	return s.FileSize
}

func (s *ConfirmUploadResponseBody) GetMediaId() *string {
	return s.MediaId
}

func (s *ConfirmUploadResponseBody) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *ConfirmUploadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ConfirmUploadResponseBody) GetStatus() *string {
	return s.Status
}

func (s *ConfirmUploadResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ConfirmUploadResponseBody) GetUploadRecordId() *string {
	return s.UploadRecordId
}

func (s *ConfirmUploadResponseBody) SetBucket(v string) *ConfirmUploadResponseBody {
	s.Bucket = &v
	return s
}

func (s *ConfirmUploadResponseBody) SetEndpoint(v string) *ConfirmUploadResponseBody {
	s.Endpoint = &v
	return s
}

func (s *ConfirmUploadResponseBody) SetFileSize(v int64) *ConfirmUploadResponseBody {
	s.FileSize = &v
	return s
}

func (s *ConfirmUploadResponseBody) SetMediaId(v string) *ConfirmUploadResponseBody {
	s.MediaId = &v
	return s
}

func (s *ConfirmUploadResponseBody) SetObjectKey(v string) *ConfirmUploadResponseBody {
	s.ObjectKey = &v
	return s
}

func (s *ConfirmUploadResponseBody) SetRequestId(v string) *ConfirmUploadResponseBody {
	s.RequestId = &v
	return s
}

func (s *ConfirmUploadResponseBody) SetStatus(v string) *ConfirmUploadResponseBody {
	s.Status = &v
	return s
}

func (s *ConfirmUploadResponseBody) SetSuccess(v bool) *ConfirmUploadResponseBody {
	s.Success = &v
	return s
}

func (s *ConfirmUploadResponseBody) SetUploadRecordId(v string) *ConfirmUploadResponseBody {
	s.UploadRecordId = &v
	return s
}

func (s *ConfirmUploadResponseBody) Validate() error {
	return dara.Validate(s)
}
