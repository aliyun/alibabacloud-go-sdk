// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCertificateByCertificateIdRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCertificateId(v int64) *CreateCertificateByCertificateIdRequest
	GetCertificateId() *int64
	SetDomain(v string) *CreateCertificateByCertificateIdRequest
	GetDomain() *string
	SetInstanceId(v string) *CreateCertificateByCertificateIdRequest
	GetInstanceId() *string
	SetRegionId(v string) *CreateCertificateByCertificateIdRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateCertificateByCertificateIdRequest
	GetResourceGroupId() *string
}

type CreateCertificateByCertificateIdRequest struct {
	// The ID of the certificate that you want to add.
	//
	// > You can call [DescribeCertificates](https://help.aliyun.com/document_detail/160783.html) to query the IDs of all SSL certificates associated with the domain name.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3384669
	CertificateId *int64 `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
	// The domain name to which you want to add the SSL certificate.
	//
	// > You can call [DescribeDomainList](https://help.aliyun.com/document_detail/255880.html) to query all domain names that are added to Web Application Firewall (WAF).
	//
	// This parameter is required.
	//
	// example:
	//
	// www.aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) to query the ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-zz11sr5****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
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
	// The ID of the resource group to which the WAF instance belongs in Resource Management. If you do not specify this parameter, the WAF instance belongs to the default resource group.
	//
	// For more information about resource groups, see [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s CreateCertificateByCertificateIdRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCertificateByCertificateIdRequest) GoString() string {
	return s.String()
}

func (s *CreateCertificateByCertificateIdRequest) GetCertificateId() *int64 {
	return s.CertificateId
}

func (s *CreateCertificateByCertificateIdRequest) GetDomain() *string {
	return s.Domain
}

func (s *CreateCertificateByCertificateIdRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateCertificateByCertificateIdRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateCertificateByCertificateIdRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateCertificateByCertificateIdRequest) SetCertificateId(v int64) *CreateCertificateByCertificateIdRequest {
	s.CertificateId = &v
	return s
}

func (s *CreateCertificateByCertificateIdRequest) SetDomain(v string) *CreateCertificateByCertificateIdRequest {
	s.Domain = &v
	return s
}

func (s *CreateCertificateByCertificateIdRequest) SetInstanceId(v string) *CreateCertificateByCertificateIdRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateCertificateByCertificateIdRequest) SetRegionId(v string) *CreateCertificateByCertificateIdRequest {
	s.RegionId = &v
	return s
}

func (s *CreateCertificateByCertificateIdRequest) SetResourceGroupId(v string) *CreateCertificateByCertificateIdRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateCertificateByCertificateIdRequest) Validate() error {
	return dara.Validate(s)
}
