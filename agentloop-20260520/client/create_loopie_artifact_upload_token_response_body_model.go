// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLoopieArtifactUploadTokenResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *CreateLoopieArtifactUploadTokenResponseBody
	GetAccessId() *string
	SetArtifactPath(v string) *CreateLoopieArtifactUploadTokenResponseBody
	GetArtifactPath() *string
	SetDir(v string) *CreateLoopieArtifactUploadTokenResponseBody
	GetDir() *string
	SetExpire(v int64) *CreateLoopieArtifactUploadTokenResponseBody
	GetExpire() *int64
	SetHost(v string) *CreateLoopieArtifactUploadTokenResponseBody
	GetHost() *string
	SetMaxSize(v int64) *CreateLoopieArtifactUploadTokenResponseBody
	GetMaxSize() *int64
	SetPolicy(v string) *CreateLoopieArtifactUploadTokenResponseBody
	GetPolicy() *string
	SetRequestId(v string) *CreateLoopieArtifactUploadTokenResponseBody
	GetRequestId() *string
	SetSecurityToken(v string) *CreateLoopieArtifactUploadTokenResponseBody
	GetSecurityToken() *string
	SetSignature(v string) *CreateLoopieArtifactUploadTokenResponseBody
	GetSignature() *string
	SetSuccessActionStatus(v string) *CreateLoopieArtifactUploadTokenResponseBody
	GetSuccessActionStatus() *string
}

type CreateLoopieArtifactUploadTokenResponseBody struct {
	// The AccessKey ID of the upload credential, which corresponds to the OSSAccessKeyId form field.
	//
	// example:
	//
	// STS.****
	AccessId *string `json:"accessId,omitempty" xml:"accessId,omitempty"`
	// The Loopie artifact directory. After the upload, concatenate the file name to this directory to obtain the artifact file path.
	//
	// example:
	//
	// upload/
	ArtifactPath *string `json:"artifactPath,omitempty" xml:"artifactPath,omitempty"`
	// The OSS object key prefix. Concatenate the file name to this prefix to form the key of the upload form.
	//
	// example:
	//
	// example/upload/
	Dir *string `json:"dir,omitempty" xml:"dir,omitempty"`
	// The expiration time of the upload credential. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1796115900
	Expire *int64 `json:"expire,omitempty" xml:"expire,omitempty"`
	// The form submission URL of OSS PostObject.
	//
	// example:
	//
	// https://example-bucket.oss-cn-beijing.aliyuncs.com
	Host *string `json:"host,omitempty" xml:"host,omitempty"`
	// The maximum size of a single uploaded file, in bytes.
	//
	// example:
	//
	// 104857600
	MaxSize *int64 `json:"maxSize,omitempty" xml:"maxSize,omitempty"`
	// The Base64-encoded upload policy, which corresponds to the policy form field.
	//
	// example:
	//
	// eyJleHBpcmF0aW9uIjoi****
	Policy *string `json:"policy,omitempty" xml:"policy,omitempty"`
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 7B6B5D4C-3F28-4AE2-9BCF-98B4A7A3C211
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The Security Token Service (STS) temporary security token. If this field is returned, specify it in the x-oss-security-token form field.
	//
	// example:
	//
	// CAISdemo****
	SecurityToken *string `json:"securityToken,omitempty" xml:"securityToken,omitempty"`
	// The signature of the upload policy, which corresponds to the signature form field.
	//
	// example:
	//
	// demoSign****
	Signature *string `json:"signature,omitempty" xml:"signature,omitempty"`
	// The HTTP status code returned by OSS upon a successful upload, which corresponds to the success_action_status form field.
	//
	// example:
	//
	// 200
	SuccessActionStatus *string `json:"successActionStatus,omitempty" xml:"successActionStatus,omitempty"`
}

func (s CreateLoopieArtifactUploadTokenResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateLoopieArtifactUploadTokenResponseBody) GoString() string {
	return s.String()
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) GetAccessId() *string {
	return s.AccessId
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) GetArtifactPath() *string {
	return s.ArtifactPath
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) GetDir() *string {
	return s.Dir
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) GetExpire() *int64 {
	return s.Expire
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) GetHost() *string {
	return s.Host
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) GetMaxSize() *int64 {
	return s.MaxSize
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) GetPolicy() *string {
	return s.Policy
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) GetSignature() *string {
	return s.Signature
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) GetSuccessActionStatus() *string {
	return s.SuccessActionStatus
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) SetAccessId(v string) *CreateLoopieArtifactUploadTokenResponseBody {
	s.AccessId = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) SetArtifactPath(v string) *CreateLoopieArtifactUploadTokenResponseBody {
	s.ArtifactPath = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) SetDir(v string) *CreateLoopieArtifactUploadTokenResponseBody {
	s.Dir = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) SetExpire(v int64) *CreateLoopieArtifactUploadTokenResponseBody {
	s.Expire = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) SetHost(v string) *CreateLoopieArtifactUploadTokenResponseBody {
	s.Host = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) SetMaxSize(v int64) *CreateLoopieArtifactUploadTokenResponseBody {
	s.MaxSize = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) SetPolicy(v string) *CreateLoopieArtifactUploadTokenResponseBody {
	s.Policy = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) SetRequestId(v string) *CreateLoopieArtifactUploadTokenResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) SetSecurityToken(v string) *CreateLoopieArtifactUploadTokenResponseBody {
	s.SecurityToken = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) SetSignature(v string) *CreateLoopieArtifactUploadTokenResponseBody {
	s.Signature = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) SetSuccessActionStatus(v string) *CreateLoopieArtifactUploadTokenResponseBody {
	s.SuccessActionStatus = &v
	return s
}

func (s *CreateLoopieArtifactUploadTokenResponseBody) Validate() error {
	return dara.Validate(s)
}
