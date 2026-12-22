// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCertMatchStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCertificate(v string) *DescribeCertMatchStatusRequest
	GetCertificate() *string
	SetDomain(v string) *DescribeCertMatchStatusRequest
	GetDomain() *string
	SetInstanceId(v string) *DescribeCertMatchStatusRequest
	GetInstanceId() *string
	SetPrivateKey(v string) *DescribeCertMatchStatusRequest
	GetPrivateKey() *string
	SetRegionId(v string) *DescribeCertMatchStatusRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeCertMatchStatusRequest
	GetResourceGroupId() *string
}

type DescribeCertMatchStatusRequest struct {
	// The content of the certificate file.
	//
	// This parameter is required.
	//
	// example:
	//
	// -----BEGIN CERTIFICATE----- 62EcYPWd2Oy1vs6MTXcJSfN9*****9fmxWr2BFN2XbahgnsSXM48ixZJ4krc+1M+j2kcubVpsE2cgHdj4v8H6jUz9Ji4mr7vMNS6dXv8PUkl/qoDeNGCNdyTS5NIL5ir+g92cL8IGOkjgvhlqt9vc65Cgb4mL+n5+DV9uOyTZTW/MojmlgfUekC2xiXa54nxJf17Y1TADGSbyJbsC0Q9nIrHsPl8YKkvRWvIAqYxXZ7wRwWWmv4TMxFhWRiNY7yZIo2ZUhl02SIDNggIEeg== -----END CERTIFICATE-----
	Certificate *string `json:"Certificate,omitempty" xml:"Certificate,omitempty"`
	// The domain name that is added to WAF.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query the current WAF instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_elasticity-cn-0xldbqt****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The content of the private key file.
	//
	// This parameter is required.
	//
	// example:
	//
	// -----BEGIN RSA PRIVATE KEY----- DADTPZoOHd9WtZ3UKHJTRgNQ****Qn2bqdKHop+B/dn/4VZL7Jt8zSDGM9sTMThLyvsmLQKBgQCr+ujntC1kN6pGBj2Fw2l/EA/W3rYEce2tyhjgmG7rZ+A/jVE9fld5sQra6ZdwBcQJaiygoIYoaMF2EjRwc0qwHaluq0C15f6ujSoHh2e+D5zdmkTg/3NKNjqNv6xA2gYpinVDzFdZ9Zujxvuh9o4Vqf0YF8bv5UK5G04RtKadOw== -----END RSA PRIVATE KEY-----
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
	// The ID of the resource group to which the WAF instance belongs in Resource Management.
	//
	// If you do not specify this parameter, the default resource group is used.
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeCertMatchStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCertMatchStatusRequest) GoString() string {
	return s.String()
}

func (s *DescribeCertMatchStatusRequest) GetCertificate() *string {
	return s.Certificate
}

func (s *DescribeCertMatchStatusRequest) GetDomain() *string {
	return s.Domain
}

func (s *DescribeCertMatchStatusRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeCertMatchStatusRequest) GetPrivateKey() *string {
	return s.PrivateKey
}

func (s *DescribeCertMatchStatusRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeCertMatchStatusRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeCertMatchStatusRequest) SetCertificate(v string) *DescribeCertMatchStatusRequest {
	s.Certificate = &v
	return s
}

func (s *DescribeCertMatchStatusRequest) SetDomain(v string) *DescribeCertMatchStatusRequest {
	s.Domain = &v
	return s
}

func (s *DescribeCertMatchStatusRequest) SetInstanceId(v string) *DescribeCertMatchStatusRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeCertMatchStatusRequest) SetPrivateKey(v string) *DescribeCertMatchStatusRequest {
	s.PrivateKey = &v
	return s
}

func (s *DescribeCertMatchStatusRequest) SetRegionId(v string) *DescribeCertMatchStatusRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeCertMatchStatusRequest) SetResourceGroupId(v string) *DescribeCertMatchStatusRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeCertMatchStatusRequest) Validate() error {
	return dara.Validate(s)
}
