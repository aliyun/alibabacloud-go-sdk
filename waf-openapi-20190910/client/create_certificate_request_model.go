// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCertificateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCertificate(v string) *CreateCertificateRequest
	GetCertificate() *string
	SetCertificateName(v string) *CreateCertificateRequest
	GetCertificateName() *string
	SetDomain(v string) *CreateCertificateRequest
	GetDomain() *string
	SetInstanceId(v string) *CreateCertificateRequest
	GetInstanceId() *string
	SetPrivateKey(v string) *CreateCertificateRequest
	GetPrivateKey() *string
	SetRegionId(v string) *CreateCertificateRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateCertificateRequest
	GetResourceGroupId() *string
}

type CreateCertificateRequest struct {
	// The content of the certificate file.
	//
	// example:
	//
	// -----BEGIN CERTIFICATE----- 62EcYPWd2Oy1vs6MTXcJSfN9Z7rZ9fmxWr2BFN2XbahgnsSXM48ixZJ4krc+1M+j2kcubVpsE2cgHdj4v8H6jUz9Ji4mr7vMNS6dXv8PUkl/qoDeNGCNdyTS5NIL5ir+g92cL8IGOkjgvhlqt9vc65Cgb4mL+n5+DV9uOyTZTW/MojmlgfUekC2xiXa54nxJf17Y1TADGSbyJbsC0Q9nIrHsPl8YKkvRWvIAqYxXZ7wRwWWmv4TMxFhWRiNY7yZIo2ZUhl02SIDNggIEeg== -----END CERTIFICATE-----
	Certificate *string `json:"Certificate,omitempty" xml:"Certificate,omitempty"`
	// The name of the certificate.
	//
	// This parameter is required.
	//
	// example:
	//
	// CertName
	CertificateName *string `json:"CertificateName,omitempty" xml:"CertificateName,omitempty"`
	// The domain name that is added to WAF.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// Instance ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query instance ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_elasticity-cn-0xldbqt****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The content of the private key file that corresponds to the certificate.
	//
	// This parameter is required.
	//
	// example:
	//
	// -----BEGIN RSA PRIVATE KEY----- DADTPZoOHd9WtZ3UKHJTRgNQmioPQn2bqdKHop+B/dn/4VZL7Jt8zSDGM9sTMThLyvsmLQKBgQCr+ujntC1kN6pGBj2Fw2l/EA/W3rYEce2tyhjgmG7rZ+A/jVE9fld5sQra6ZdwBcQJaiygoIYoaMF2EjRwc0qwHaluq0C15f6ujSoHh2e+D5zdmkTg/3NKNjqNv6xA2gYpinVDzFdZ9Zujxvuh9o4Vqf0YF8bv5UK5G04RtKadOw== -----END RSA PRIVATE KEY-----
	PrivateKey *string `json:"PrivateKey,omitempty" xml:"PrivateKey,omitempty"`
	// The region where the WAF instance resides. Valid values:
	//
	// - **cn-hangzhou**: the Chinese mainland.
	//
	// - **ap-southeast-1**: outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group to which the WAF instance belongs in Resource Management. Default value: empty, which indicates the default resource group.
	//
	// For more information about resource groups, see [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s CreateCertificateRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCertificateRequest) GoString() string {
	return s.String()
}

func (s *CreateCertificateRequest) GetCertificate() *string {
	return s.Certificate
}

func (s *CreateCertificateRequest) GetCertificateName() *string {
	return s.CertificateName
}

func (s *CreateCertificateRequest) GetDomain() *string {
	return s.Domain
}

func (s *CreateCertificateRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateCertificateRequest) GetPrivateKey() *string {
	return s.PrivateKey
}

func (s *CreateCertificateRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateCertificateRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateCertificateRequest) SetCertificate(v string) *CreateCertificateRequest {
	s.Certificate = &v
	return s
}

func (s *CreateCertificateRequest) SetCertificateName(v string) *CreateCertificateRequest {
	s.CertificateName = &v
	return s
}

func (s *CreateCertificateRequest) SetDomain(v string) *CreateCertificateRequest {
	s.Domain = &v
	return s
}

func (s *CreateCertificateRequest) SetInstanceId(v string) *CreateCertificateRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateCertificateRequest) SetPrivateKey(v string) *CreateCertificateRequest {
	s.PrivateKey = &v
	return s
}

func (s *CreateCertificateRequest) SetRegionId(v string) *CreateCertificateRequest {
	s.RegionId = &v
	return s
}

func (s *CreateCertificateRequest) SetResourceGroupId(v string) *CreateCertificateRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateCertificateRequest) Validate() error {
	return dara.Validate(s)
}
