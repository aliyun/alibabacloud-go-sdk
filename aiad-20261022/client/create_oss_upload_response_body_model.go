// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateOssUploadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessKeyId(v string) *CreateOssUploadResponseBody
	GetAccessKeyId() *string
	SetAccessKeySecret(v string) *CreateOssUploadResponseBody
	GetAccessKeySecret() *string
	SetBucket(v string) *CreateOssUploadResponseBody
	GetBucket() *string
	SetEndpoint(v string) *CreateOssUploadResponseBody
	GetEndpoint() *string
	SetExpiration(v string) *CreateOssUploadResponseBody
	GetExpiration() *string
	SetObjectKey(v string) *CreateOssUploadResponseBody
	GetObjectKey() *string
	SetPreviewUrl(v string) *CreateOssUploadResponseBody
	GetPreviewUrl() *string
	SetRegion(v string) *CreateOssUploadResponseBody
	GetRegion() *string
	SetRequestId(v string) *CreateOssUploadResponseBody
	GetRequestId() *string
	SetSecurityToken(v string) *CreateOssUploadResponseBody
	GetSecurityToken() *string
	SetSuccess(v bool) *CreateOssUploadResponseBody
	GetSuccess() *bool
	SetUploadRecordId(v string) *CreateOssUploadResponseBody
	GetUploadRecordId() *string
}

type CreateOssUploadResponseBody struct {
	// The temporary AccessKey ID for this upload.
	//
	// example:
	//
	// STS.ABC1****9XYZ
	AccessKeyId *string `json:"AccessKeyId,omitempty" xml:"AccessKeyId,omitempty"`
	// The temporary AccessKey secret for this upload.
	//
	// example:
	//
	// a6Ft****s8Qp
	AccessKeySecret *string `json:"AccessKeySecret,omitempty" xml:"AccessKeySecret,omitempty"`
	// The destination bucket for this upload.
	//
	// example:
	//
	// creative-assets-7c82a9
	Bucket *string `json:"Bucket,omitempty" xml:"Bucket,omitempty"`
	// The destination OSS endpoint for this upload.
	//
	// example:
	//
	// https://oss-cn-shanghai.aliyuncs.com
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The expiration time of the temporary upload credential.
	//
	// example:
	//
	// 2030-01-07T04:00:00Z
	Expiration *string `json:"Expiration,omitempty" xml:"Expiration,omitempty"`
	// The destination object key for this upload.
	//
	// example:
	//
	// assets/2030/01/07/08/image/d493ec9b612371f1b3e6bb9d5492a201.png
	ObjectKey *string `json:"ObjectKey,omitempty" xml:"ObjectKey,omitempty"`
	// The temporary URL for preview. This value may be empty.
	//
	// example:
	//
	// https://cdn.example.com/assets/2030/01/07/08/image/d493ec9b612371f1b3e6bb9d5492a201.png
	PreviewUrl *string `json:"PreviewUrl,omitempty" xml:"PreviewUrl,omitempty"`
	// The region associated with the temporary credentials. This value may be empty.
	//
	// example:
	//
	// cn-shanghai
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The ID of the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// C7B3E87C-586C-5EB7-AEA8-5A5DFFD7F359
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The security token that is used together with the temporary access key.
	//
	// example:
	//
	// CAIS****9w==
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// Indicates whether the request was successful. The value is true if the request is successful.
	//
	// This parameter is required.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the upload record. You can use this ID to confirm the upload or reference the file.
	//
	// example:
	//
	// upl_5811457b1f3949239c7183159b67a2ec
	UploadRecordId *string `json:"UploadRecordId,omitempty" xml:"UploadRecordId,omitempty"`
}

func (s CreateOssUploadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateOssUploadResponseBody) GoString() string {
	return s.String()
}

func (s *CreateOssUploadResponseBody) GetAccessKeyId() *string {
	return s.AccessKeyId
}

func (s *CreateOssUploadResponseBody) GetAccessKeySecret() *string {
	return s.AccessKeySecret
}

func (s *CreateOssUploadResponseBody) GetBucket() *string {
	return s.Bucket
}

func (s *CreateOssUploadResponseBody) GetEndpoint() *string {
	return s.Endpoint
}

func (s *CreateOssUploadResponseBody) GetExpiration() *string {
	return s.Expiration
}

func (s *CreateOssUploadResponseBody) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *CreateOssUploadResponseBody) GetPreviewUrl() *string {
	return s.PreviewUrl
}

func (s *CreateOssUploadResponseBody) GetRegion() *string {
	return s.Region
}

func (s *CreateOssUploadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateOssUploadResponseBody) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *CreateOssUploadResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateOssUploadResponseBody) GetUploadRecordId() *string {
	return s.UploadRecordId
}

func (s *CreateOssUploadResponseBody) SetAccessKeyId(v string) *CreateOssUploadResponseBody {
	s.AccessKeyId = &v
	return s
}

func (s *CreateOssUploadResponseBody) SetAccessKeySecret(v string) *CreateOssUploadResponseBody {
	s.AccessKeySecret = &v
	return s
}

func (s *CreateOssUploadResponseBody) SetBucket(v string) *CreateOssUploadResponseBody {
	s.Bucket = &v
	return s
}

func (s *CreateOssUploadResponseBody) SetEndpoint(v string) *CreateOssUploadResponseBody {
	s.Endpoint = &v
	return s
}

func (s *CreateOssUploadResponseBody) SetExpiration(v string) *CreateOssUploadResponseBody {
	s.Expiration = &v
	return s
}

func (s *CreateOssUploadResponseBody) SetObjectKey(v string) *CreateOssUploadResponseBody {
	s.ObjectKey = &v
	return s
}

func (s *CreateOssUploadResponseBody) SetPreviewUrl(v string) *CreateOssUploadResponseBody {
	s.PreviewUrl = &v
	return s
}

func (s *CreateOssUploadResponseBody) SetRegion(v string) *CreateOssUploadResponseBody {
	s.Region = &v
	return s
}

func (s *CreateOssUploadResponseBody) SetRequestId(v string) *CreateOssUploadResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateOssUploadResponseBody) SetSecurityToken(v string) *CreateOssUploadResponseBody {
	s.SecurityToken = &v
	return s
}

func (s *CreateOssUploadResponseBody) SetSuccess(v bool) *CreateOssUploadResponseBody {
	s.Success = &v
	return s
}

func (s *CreateOssUploadResponseBody) SetUploadRecordId(v string) *CreateOssUploadResponseBody {
	s.UploadRecordId = &v
	return s
}

func (s *CreateOssUploadResponseBody) Validate() error {
	return dara.Validate(s)
}
