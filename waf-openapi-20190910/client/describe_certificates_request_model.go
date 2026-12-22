// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCertificatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomain(v string) *DescribeCertificatesRequest
	GetDomain() *string
	SetInstanceId(v string) *DescribeCertificatesRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeCertificatesRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeCertificatesRequest
	GetResourceGroupId() *string
}

type DescribeCertificatesRequest struct {
	// The domain name for which you want to query the associated SSL certificates.
	//
	// If you do not specify this parameter, the SSL certificates associated with all domain names are queried.
	//
	// example:
	//
	// www.aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to obtain the ID of the WAF instance.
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
	// The ID of the resource group to which the WAF instance belongs in Resource Management.
	//
	// If you do not specify this parameter, the default resource group is used.
	//
	// example:
	//
	// rg-aekzz2e****pp7i
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeCertificatesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCertificatesRequest) GoString() string {
	return s.String()
}

func (s *DescribeCertificatesRequest) GetDomain() *string {
	return s.Domain
}

func (s *DescribeCertificatesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeCertificatesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeCertificatesRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeCertificatesRequest) SetDomain(v string) *DescribeCertificatesRequest {
	s.Domain = &v
	return s
}

func (s *DescribeCertificatesRequest) SetInstanceId(v string) *DescribeCertificatesRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeCertificatesRequest) SetRegionId(v string) *DescribeCertificatesRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeCertificatesRequest) SetResourceGroupId(v string) *DescribeCertificatesRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeCertificatesRequest) Validate() error {
	return dara.Validate(s)
}
