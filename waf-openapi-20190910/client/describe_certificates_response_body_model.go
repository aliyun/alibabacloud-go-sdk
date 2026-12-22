// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCertificatesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCertificates(v []*DescribeCertificatesResponseBodyCertificates) *DescribeCertificatesResponseBody
	GetCertificates() []*DescribeCertificatesResponseBodyCertificates
	SetRequestId(v string) *DescribeCertificatesResponseBody
	GetRequestId() *string
}

type DescribeCertificatesResponseBody struct {
	// The information about the SSL certificates associated with the domain name.
	Certificates []*DescribeCertificatesResponseBodyCertificates `json:"Certificates,omitempty" xml:"Certificates,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// ECF65091-3704-55D5-BC88-EC208B0E238C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeCertificatesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeCertificatesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeCertificatesResponseBody) GetCertificates() []*DescribeCertificatesResponseBodyCertificates {
	return s.Certificates
}

func (s *DescribeCertificatesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeCertificatesResponseBody) SetCertificates(v []*DescribeCertificatesResponseBodyCertificates) *DescribeCertificatesResponseBody {
	s.Certificates = v
	return s
}

func (s *DescribeCertificatesResponseBody) SetRequestId(v string) *DescribeCertificatesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeCertificatesResponseBody) Validate() error {
	if s.Certificates != nil {
		for _, item := range s.Certificates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeCertificatesResponseBodyCertificates struct {
	// The ID of the certificate.
	//
	// example:
	//
	// 2329260
	CertificateId *int64 `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
	// The name of the certificate.
	//
	// example:
	//
	// *.aliyundoc.com
	CertificateName *string `json:"CertificateName,omitempty" xml:"CertificateName,omitempty"`
	// The domain name bound to the certificate.
	//
	// example:
	//
	// *.aliyundoc.com
	CommonName *string `json:"CommonName,omitempty" xml:"CommonName,omitempty"`
	// The expiration time of the certificate. The value is a UNIX timestamp in milliseconds. The time is displayed in UTC.
	//
	// example:
	//
	// 1971273600000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// Specifies whether the certificate is currently used by the domain name. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// example:
	//
	// false
	IsUsing *bool `json:"IsUsing,omitempty" xml:"IsUsing,omitempty"`
	// The list of SAN extension attributes of the certificate.
	Sans []*string `json:"Sans,omitempty" xml:"Sans,omitempty" type:"Repeated"`
}

func (s DescribeCertificatesResponseBodyCertificates) String() string {
	return dara.Prettify(s)
}

func (s DescribeCertificatesResponseBodyCertificates) GoString() string {
	return s.String()
}

func (s *DescribeCertificatesResponseBodyCertificates) GetCertificateId() *int64 {
	return s.CertificateId
}

func (s *DescribeCertificatesResponseBodyCertificates) GetCertificateName() *string {
	return s.CertificateName
}

func (s *DescribeCertificatesResponseBodyCertificates) GetCommonName() *string {
	return s.CommonName
}

func (s *DescribeCertificatesResponseBodyCertificates) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeCertificatesResponseBodyCertificates) GetIsUsing() *bool {
	return s.IsUsing
}

func (s *DescribeCertificatesResponseBodyCertificates) GetSans() []*string {
	return s.Sans
}

func (s *DescribeCertificatesResponseBodyCertificates) SetCertificateId(v int64) *DescribeCertificatesResponseBodyCertificates {
	s.CertificateId = &v
	return s
}

func (s *DescribeCertificatesResponseBodyCertificates) SetCertificateName(v string) *DescribeCertificatesResponseBodyCertificates {
	s.CertificateName = &v
	return s
}

func (s *DescribeCertificatesResponseBodyCertificates) SetCommonName(v string) *DescribeCertificatesResponseBodyCertificates {
	s.CommonName = &v
	return s
}

func (s *DescribeCertificatesResponseBodyCertificates) SetEndTime(v int64) *DescribeCertificatesResponseBodyCertificates {
	s.EndTime = &v
	return s
}

func (s *DescribeCertificatesResponseBodyCertificates) SetIsUsing(v bool) *DescribeCertificatesResponseBodyCertificates {
	s.IsUsing = &v
	return s
}

func (s *DescribeCertificatesResponseBodyCertificates) SetSans(v []*string) *DescribeCertificatesResponseBodyCertificates {
	s.Sans = v
	return s
}

func (s *DescribeCertificatesResponseBodyCertificates) Validate() error {
	return dara.Validate(s)
}
