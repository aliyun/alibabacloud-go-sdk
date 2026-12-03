// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadUserCertificateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCertId(v int64) *UploadUserCertificateResponseBody
	GetCertId() *int64
	SetRequestId(v string) *UploadUserCertificateResponseBody
	GetRequestId() *string
	SetResourceId(v string) *UploadUserCertificateResponseBody
	GetResourceId() *string
	SetUploadInstanceId(v int64) *UploadUserCertificateResponseBody
	GetUploadInstanceId() *int64
	SetUploadInstanceInstanceId(v string) *UploadUserCertificateResponseBody
	GetUploadInstanceInstanceId() *string
}

type UploadUserCertificateResponseBody struct {
	// The certificate ID.
	//
	// example:
	//
	// 12345
	CertId *int64 `json:"CertId,omitempty" xml:"CertId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// BDB81BA2-E1F5-4D08-A2DD-4BE2BF44C90E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The instance ID of the certificate to be operated on.
	//
	// example:
	//
	// cas-upload-xki1d0
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The primary key of the upload instance.
	//
	// example:
	//
	// 888
	UploadInstanceId *int64 `json:"UploadInstanceId,omitempty" xml:"UploadInstanceId,omitempty"`
	// The identifier of the upload instance.
	//
	// example:
	//
	// cas-upload-566ecc695fe349829e29
	UploadInstanceInstanceId *string `json:"UploadInstanceInstanceId,omitempty" xml:"UploadInstanceInstanceId,omitempty"`
}

func (s UploadUserCertificateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UploadUserCertificateResponseBody) GoString() string {
	return s.String()
}

func (s *UploadUserCertificateResponseBody) GetCertId() *int64 {
	return s.CertId
}

func (s *UploadUserCertificateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UploadUserCertificateResponseBody) GetResourceId() *string {
	return s.ResourceId
}

func (s *UploadUserCertificateResponseBody) GetUploadInstanceId() *int64 {
	return s.UploadInstanceId
}

func (s *UploadUserCertificateResponseBody) GetUploadInstanceInstanceId() *string {
	return s.UploadInstanceInstanceId
}

func (s *UploadUserCertificateResponseBody) SetCertId(v int64) *UploadUserCertificateResponseBody {
	s.CertId = &v
	return s
}

func (s *UploadUserCertificateResponseBody) SetRequestId(v string) *UploadUserCertificateResponseBody {
	s.RequestId = &v
	return s
}

func (s *UploadUserCertificateResponseBody) SetResourceId(v string) *UploadUserCertificateResponseBody {
	s.ResourceId = &v
	return s
}

func (s *UploadUserCertificateResponseBody) SetUploadInstanceId(v int64) *UploadUserCertificateResponseBody {
	s.UploadInstanceId = &v
	return s
}

func (s *UploadUserCertificateResponseBody) SetUploadInstanceInstanceId(v string) *UploadUserCertificateResponseBody {
	s.UploadInstanceInstanceId = &v
	return s
}

func (s *UploadUserCertificateResponseBody) Validate() error {
	return dara.Validate(s)
}
