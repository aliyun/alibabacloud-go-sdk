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
	// The destination bucket for the current upload.
	//
	// example:
	//
	// creative-assets-7c82a9
	Bucket *string `json:"Bucket,omitempty" xml:"Bucket,omitempty"`
	// The destination OSS endpoint for the current upload.
	//
	// example:
	//
	// https://oss-cn-shanghai.aliyuncs.com
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The file size, in bytes.
	//
	// example:
	//
	// 245760
	FileSize *int64 `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
	// The media asset business ID.
	//
	// example:
	//
	// d493ec9b612371f1b3e6bb9d5492a201
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The destination object key for the current upload.
	//
	// example:
	//
	// assets/2030/01/07/08/image/d493ec9b612371f1b3e6bb9d5492a201.png
	ObjectKey *string `json:"ObjectKey,omitempty" xml:"ObjectKey,omitempty"`
	// The ID of the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1F48455F-482B-5E6A-94DD-C633F3BB6629
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The current status.
	//
	// example:
	//
	// REGISTERED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Indicates whether the request is successful. A value of `true` indicates that the request is successful.
	//
	// This parameter is required.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The upload record ID, which can be used to confirm the upload or reference the file.
	//
	// example:
	//
	// upl_5811457b1f3949239c7183159b67a2ec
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
