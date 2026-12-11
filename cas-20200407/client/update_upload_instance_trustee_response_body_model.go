// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateUploadInstanceTrusteeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *UpdateUploadInstanceTrusteeResponseBody
	GetId() *int64
	SetInstanceId(v string) *UpdateUploadInstanceTrusteeResponseBody
	GetInstanceId() *string
	SetName(v string) *UpdateUploadInstanceTrusteeResponseBody
	GetName() *string
	SetRequestId(v string) *UpdateUploadInstanceTrusteeResponseBody
	GetRequestId() *string
	SetStatus(v string) *UpdateUploadInstanceTrusteeResponseBody
	GetStatus() *string
	SetTrusteeFlag(v int32) *UpdateUploadInstanceTrusteeResponseBody
	GetTrusteeFlag() *int32
}

type UpdateUploadInstanceTrusteeResponseBody struct {
	// The ID of the certificate.
	//
	// example:
	//
	// 121345
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The instance ID of the external subordinate CA to be enabled.
	//
	// example:
	//
	// cas-ivauto-hqito6
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The custom certificate name. The name can be up to 128 characters in length and can contain all types of characters, including letters, digits, and underscores.
	//
	// > Certificate names must be unique for the same user.
	//
	// example:
	//
	// cert_name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 5890029B-938A-589E-98B9-3DEC7BA7C400
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The operation performed on the CA certificate. The value is fixed as **REVOKE**, which indicates that the CA certificate is revoked and the status of the CA certificate is changed to **REVOKE**.
	//
	// > This operation is supported only when the current status of the CA certificate is **ISSUE**. You can call the [DescribeCACertificate](https://help.aliyun.com/document_detail/465954.html) operation to query the current status of the CA certificate.
	//
	// example:
	//
	// ISSUE
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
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

func (s UpdateUploadInstanceTrusteeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateUploadInstanceTrusteeResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateUploadInstanceTrusteeResponseBody) GetId() *int64 {
	return s.Id
}

func (s *UpdateUploadInstanceTrusteeResponseBody) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpdateUploadInstanceTrusteeResponseBody) GetName() *string {
	return s.Name
}

func (s *UpdateUploadInstanceTrusteeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateUploadInstanceTrusteeResponseBody) GetStatus() *string {
	return s.Status
}

func (s *UpdateUploadInstanceTrusteeResponseBody) GetTrusteeFlag() *int32 {
	return s.TrusteeFlag
}

func (s *UpdateUploadInstanceTrusteeResponseBody) SetId(v int64) *UpdateUploadInstanceTrusteeResponseBody {
	s.Id = &v
	return s
}

func (s *UpdateUploadInstanceTrusteeResponseBody) SetInstanceId(v string) *UpdateUploadInstanceTrusteeResponseBody {
	s.InstanceId = &v
	return s
}

func (s *UpdateUploadInstanceTrusteeResponseBody) SetName(v string) *UpdateUploadInstanceTrusteeResponseBody {
	s.Name = &v
	return s
}

func (s *UpdateUploadInstanceTrusteeResponseBody) SetRequestId(v string) *UpdateUploadInstanceTrusteeResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateUploadInstanceTrusteeResponseBody) SetStatus(v string) *UpdateUploadInstanceTrusteeResponseBody {
	s.Status = &v
	return s
}

func (s *UpdateUploadInstanceTrusteeResponseBody) SetTrusteeFlag(v int32) *UpdateUploadInstanceTrusteeResponseBody {
	s.TrusteeFlag = &v
	return s
}

func (s *UpdateUploadInstanceTrusteeResponseBody) Validate() error {
	return dara.Validate(s)
}
