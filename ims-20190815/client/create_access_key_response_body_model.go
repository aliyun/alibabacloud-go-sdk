// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAccessKeyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessKey(v *CreateAccessKeyResponseBodyAccessKey) *CreateAccessKeyResponseBody
	GetAccessKey() *CreateAccessKeyResponseBodyAccessKey
	SetRequestId(v string) *CreateAccessKeyResponseBody
	GetRequestId() *string
}

type CreateAccessKeyResponseBody struct {
	// The access key.
	AccessKey *CreateAccessKeyResponseBodyAccessKey `json:"AccessKey,omitempty" xml:"AccessKey,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 19DDD9F7-AFCC-4D72-8CBA-CCE5A142E7AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateAccessKeyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAccessKeyResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAccessKeyResponseBody) GetAccessKey() *CreateAccessKeyResponseBodyAccessKey {
	return s.AccessKey
}

func (s *CreateAccessKeyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAccessKeyResponseBody) SetAccessKey(v *CreateAccessKeyResponseBodyAccessKey) *CreateAccessKeyResponseBody {
	s.AccessKey = v
	return s
}

func (s *CreateAccessKeyResponseBody) SetRequestId(v string) *CreateAccessKeyResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAccessKeyResponseBody) Validate() error {
	if s.AccessKey != nil {
		if err := s.AccessKey.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAccessKeyResponseBodyAccessKey struct {
	// The access key ID.
	//
	// example:
	//
	// yourAccessKeyID
	AccessKeyId *string `json:"AccessKeyId,omitempty" xml:"AccessKeyId,omitempty"`
	// The access key.
	//
	// example:
	//
	// yourAccessKeySecret
	AccessKeySecret *string `json:"AccessKeySecret,omitempty" xml:"AccessKeySecret,omitempty"`
	// The creation time of the access key. Format: RFC 3339 (UTC). Example: 2020-10-15T08:08:54Z.
	//
	// example:
	//
	// 2020-10-15T08:08:54Z
	CreateDate *string `json:"CreateDate,omitempty" xml:"CreateDate,omitempty"`
	// The status of the access key. Valid values:
	//
	// - Active: Activated.
	//
	// - Inactive: Disabled.
	//
	// example:
	//
	// Active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s CreateAccessKeyResponseBodyAccessKey) String() string {
	return dara.Prettify(s)
}

func (s CreateAccessKeyResponseBodyAccessKey) GoString() string {
	return s.String()
}

func (s *CreateAccessKeyResponseBodyAccessKey) GetAccessKeyId() *string {
	return s.AccessKeyId
}

func (s *CreateAccessKeyResponseBodyAccessKey) GetAccessKeySecret() *string {
	return s.AccessKeySecret
}

func (s *CreateAccessKeyResponseBodyAccessKey) GetCreateDate() *string {
	return s.CreateDate
}

func (s *CreateAccessKeyResponseBodyAccessKey) GetStatus() *string {
	return s.Status
}

func (s *CreateAccessKeyResponseBodyAccessKey) SetAccessKeyId(v string) *CreateAccessKeyResponseBodyAccessKey {
	s.AccessKeyId = &v
	return s
}

func (s *CreateAccessKeyResponseBodyAccessKey) SetAccessKeySecret(v string) *CreateAccessKeyResponseBodyAccessKey {
	s.AccessKeySecret = &v
	return s
}

func (s *CreateAccessKeyResponseBodyAccessKey) SetCreateDate(v string) *CreateAccessKeyResponseBodyAccessKey {
	s.CreateDate = &v
	return s
}

func (s *CreateAccessKeyResponseBodyAccessKey) SetStatus(v string) *CreateAccessKeyResponseBodyAccessKey {
	s.Status = &v
	return s
}

func (s *CreateAccessKeyResponseBodyAccessKey) Validate() error {
	return dara.Validate(s)
}
