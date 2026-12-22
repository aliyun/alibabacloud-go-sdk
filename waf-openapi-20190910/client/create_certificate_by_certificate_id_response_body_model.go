// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCertificateByCertificateIdResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCertificateId(v int64) *CreateCertificateByCertificateIdResponseBody
	GetCertificateId() *int64
	SetRequestId(v string) *CreateCertificateByCertificateIdResponseBody
	GetRequestId() *string
}

type CreateCertificateByCertificateIdResponseBody struct {
	// The ID of the added certificate.
	//
	// example:
	//
	// 3384669
	CertificateId *int64 `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19160D5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateCertificateByCertificateIdResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateCertificateByCertificateIdResponseBody) GoString() string {
	return s.String()
}

func (s *CreateCertificateByCertificateIdResponseBody) GetCertificateId() *int64 {
	return s.CertificateId
}

func (s *CreateCertificateByCertificateIdResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateCertificateByCertificateIdResponseBody) SetCertificateId(v int64) *CreateCertificateByCertificateIdResponseBody {
	s.CertificateId = &v
	return s
}

func (s *CreateCertificateByCertificateIdResponseBody) SetRequestId(v string) *CreateCertificateByCertificateIdResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateCertificateByCertificateIdResponseBody) Validate() error {
	return dara.Validate(s)
}
