// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFileStorageCredentialWithEnvResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetFileStorageCredentialWithEnvResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *GetFileStorageCredentialWithEnvResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetFileStorageCredentialWithEnvResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetFileStorageCredentialWithEnvResponseBody
	GetRequestId() *string
	SetStorageCredential(v *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) *GetFileStorageCredentialWithEnvResponseBody
	GetStorageCredential() *GetFileStorageCredentialWithEnvResponseBodyStorageCredential
	SetSuccess(v bool) *GetFileStorageCredentialWithEnvResponseBody
	GetSuccess() *bool
}

type GetFileStorageCredentialWithEnvResponseBody struct {
	// The backend response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The details of the backend exception.
	//
	// example:
	//
	// internal error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 82E78D6B-AA8F-1FEF-8AA3-5C9DA2A79140
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The details of the temporary read and write authorization.
	StorageCredential *GetFileStorageCredentialWithEnvResponseBodyStorageCredential `json:"StorageCredential,omitempty" xml:"StorageCredential,omitempty" type:"Struct"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetFileStorageCredentialWithEnvResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetFileStorageCredentialWithEnvResponseBody) GoString() string {
	return s.String()
}

func (s *GetFileStorageCredentialWithEnvResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetFileStorageCredentialWithEnvResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetFileStorageCredentialWithEnvResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetFileStorageCredentialWithEnvResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetFileStorageCredentialWithEnvResponseBody) GetStorageCredential() *GetFileStorageCredentialWithEnvResponseBodyStorageCredential {
	return s.StorageCredential
}

func (s *GetFileStorageCredentialWithEnvResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetFileStorageCredentialWithEnvResponseBody) SetCode(v string) *GetFileStorageCredentialWithEnvResponseBody {
	s.Code = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBody) SetHttpStatusCode(v int32) *GetFileStorageCredentialWithEnvResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBody) SetMessage(v string) *GetFileStorageCredentialWithEnvResponseBody {
	s.Message = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBody) SetRequestId(v string) *GetFileStorageCredentialWithEnvResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBody) SetStorageCredential(v *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) *GetFileStorageCredentialWithEnvResponseBody {
	s.StorageCredential = v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBody) SetSuccess(v bool) *GetFileStorageCredentialWithEnvResponseBody {
	s.Success = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBody) Validate() error {
	if s.StorageCredential != nil {
		if err := s.StorageCredential.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFileStorageCredentialWithEnvResponseBodyStorageCredential struct {
	// The temporary AccessKey ID.
	//
	// example:
	//
	// sts.xxx
	AccessId *string `json:"AccessId,omitempty" xml:"AccessId,omitempty"`
	// The temporary AccessKey ID.
	//
	// example:
	//
	// sts.xxx
	AccessKey *string `json:"AccessKey,omitempty" xml:"AccessKey,omitempty"`
	// The bucket for file storage.
	//
	// example:
	//
	// dataphin
	Bucket *string `json:"Bucket,omitempty" xml:"Bucket,omitempty"`
	// The endpoint.
	//
	// example:
	//
	// oss-cn-shanghai.aliyuncs.com
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The expiration time.
	//
	// example:
	//
	// 17343434343434
	Expiration *int64 `json:"Expiration,omitempty" xml:"Expiration,omitempty"`
	// The storage object.
	//
	// example:
	//
	// 1023231111/abc
	ObjectName *string `json:"ObjectName,omitempty" xml:"ObjectName,omitempty"`
	// region
	//
	// example:
	//
	// cn-shanghai
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The temporary security token.
	//
	// example:
	//
	// sts.token
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The type of the storage cluster. Valid values: oss and ceph.
	//
	// example:
	//
	// oss
	StorageType *string `json:"StorageType,omitempty" xml:"StorageType,omitempty"`
}

func (s GetFileStorageCredentialWithEnvResponseBodyStorageCredential) String() string {
	return dara.Prettify(s)
}

func (s GetFileStorageCredentialWithEnvResponseBodyStorageCredential) GoString() string {
	return s.String()
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) GetAccessId() *string {
	return s.AccessId
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) GetBucket() *string {
	return s.Bucket
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) GetEndpoint() *string {
	return s.Endpoint
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) GetExpiration() *int64 {
	return s.Expiration
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) GetObjectName() *string {
	return s.ObjectName
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) GetRegion() *string {
	return s.Region
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) GetStorageType() *string {
	return s.StorageType
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) SetAccessId(v string) *GetFileStorageCredentialWithEnvResponseBodyStorageCredential {
	s.AccessId = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) SetAccessKey(v string) *GetFileStorageCredentialWithEnvResponseBodyStorageCredential {
	s.AccessKey = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) SetBucket(v string) *GetFileStorageCredentialWithEnvResponseBodyStorageCredential {
	s.Bucket = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) SetEndpoint(v string) *GetFileStorageCredentialWithEnvResponseBodyStorageCredential {
	s.Endpoint = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) SetExpiration(v int64) *GetFileStorageCredentialWithEnvResponseBodyStorageCredential {
	s.Expiration = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) SetObjectName(v string) *GetFileStorageCredentialWithEnvResponseBodyStorageCredential {
	s.ObjectName = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) SetRegion(v string) *GetFileStorageCredentialWithEnvResponseBodyStorageCredential {
	s.Region = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) SetSecurityToken(v string) *GetFileStorageCredentialWithEnvResponseBodyStorageCredential {
	s.SecurityToken = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) SetStorageType(v string) *GetFileStorageCredentialWithEnvResponseBodyStorageCredential {
	s.StorageType = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvResponseBodyStorageCredential) Validate() error {
	return dara.Validate(s)
}
