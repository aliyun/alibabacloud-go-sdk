// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateUploadInstanceTrusteeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCertificateId(v int64) *UpdateUploadInstanceTrusteeRequest
	GetCertificateId() *int64
	SetInstanceId(v string) *UpdateUploadInstanceTrusteeRequest
	GetInstanceId() *string
	SetName(v string) *UpdateUploadInstanceTrusteeRequest
	GetName() *string
	SetTrusteeFlag(v int32) *UpdateUploadInstanceTrusteeRequest
	GetTrusteeFlag() *int32
}

type UpdateUploadInstanceTrusteeRequest struct {
	// The ID of the certificate. You must specify either CertificateId or OrderId. They cannot both be empty.
	//
	// example:
	//
	// 18594156
	CertificateId *int64 `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
	// The ID of the instance. You can obtain the instance ID by purchasing a subscription instance in the Alibaba Cloud Management Console. The format is cas_dv-cn-XXX.
	//
	// example:
	//
	// cas-ivauto-hqito6
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The custom certificate name. The name can be up to 128 characters in length and can contain all types of characters, including letters, digits, and underscores.
	//
	// > Certificate names must be unique within the same account.
	//
	// example:
	//
	// cert-1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether hosting is enabled. Valid values:
	//
	// - 1: Yes.
	//
	// - 0: No.
	//
	// example:
	//
	// 1
	TrusteeFlag *int32 `json:"TrusteeFlag,omitempty" xml:"TrusteeFlag,omitempty"`
}

func (s UpdateUploadInstanceTrusteeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateUploadInstanceTrusteeRequest) GoString() string {
	return s.String()
}

func (s *UpdateUploadInstanceTrusteeRequest) GetCertificateId() *int64 {
	return s.CertificateId
}

func (s *UpdateUploadInstanceTrusteeRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpdateUploadInstanceTrusteeRequest) GetName() *string {
	return s.Name
}

func (s *UpdateUploadInstanceTrusteeRequest) GetTrusteeFlag() *int32 {
	return s.TrusteeFlag
}

func (s *UpdateUploadInstanceTrusteeRequest) SetCertificateId(v int64) *UpdateUploadInstanceTrusteeRequest {
	s.CertificateId = &v
	return s
}

func (s *UpdateUploadInstanceTrusteeRequest) SetInstanceId(v string) *UpdateUploadInstanceTrusteeRequest {
	s.InstanceId = &v
	return s
}

func (s *UpdateUploadInstanceTrusteeRequest) SetName(v string) *UpdateUploadInstanceTrusteeRequest {
	s.Name = &v
	return s
}

func (s *UpdateUploadInstanceTrusteeRequest) SetTrusteeFlag(v int32) *UpdateUploadInstanceTrusteeRequest {
	s.TrusteeFlag = &v
	return s
}

func (s *UpdateUploadInstanceTrusteeRequest) Validate() error {
	return dara.Validate(s)
}
