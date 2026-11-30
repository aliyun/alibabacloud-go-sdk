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
	// 本次上传专用 STS 临时 AccessKeyId；不得记录到日志。
	AccessKeyId *string `json:"AccessKeyId,omitempty" xml:"AccessKeyId,omitempty"`
	// 本次上传专用 STS 临时密钥；不得持久化或记录到日志。
	AccessKeySecret *string `json:"AccessKeySecret,omitempty" xml:"AccessKeySecret,omitempty"`
	// 本次上传目标 Bucket；调用方使用签发结果，不自行指定。
	Bucket *string `json:"Bucket,omitempty" xml:"Bucket,omitempty"`
	// 本次上传目标 OSS Endpoint。
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// 临时上传凭证过期时间。
	Expiration *string `json:"Expiration,omitempty" xml:"Expiration,omitempty"`
	// 本次上传目标对象键。
	ObjectKey *string `json:"ObjectKey,omitempty" xml:"ObjectKey,omitempty"`
	// 预览临时地址，可能为空。
	PreviewUrl *string `json:"PreviewUrl,omitempty" xml:"PreviewUrl,omitempty"`
	// 临时凭证附带的区域，可能为空。
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// 本次请求标识。
	//
	// This parameter is required.
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// 本次上传专用 STS SecurityToken。
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// POP 成功响应固定为 true；由 PopResponseAdvice 在 DTO 外补充。
	//
	// This parameter is required.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// 上传记录业务句柄；值是服务端返回的字符串，不是自增主键。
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
