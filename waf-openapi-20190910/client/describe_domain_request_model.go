// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomain(v string) *DescribeDomainRequest
	GetDomain() *string
	SetInstanceId(v string) *DescribeDomainRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeDomainRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeDomainRequest
	GetResourceGroupId() *string
}

type DescribeDomainRequest struct {
	// The domain name to query.
	//
	// > You can call the [DescribeDomainNames](https://help.aliyun.com/document_detail/86373.html) operation to query all domain names added to WAF.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query the ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-7pp26f1****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region to which the WAF instance belongs. Valid values:
	//
	// - **cn-hangzhou**: the Chinese mainland.
	//
	// - **ap-southeast-1**: outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeDomainRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainRequest) GetDomain() *string {
	return s.Domain
}

func (s *DescribeDomainRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeDomainRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeDomainRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeDomainRequest) SetDomain(v string) *DescribeDomainRequest {
	s.Domain = &v
	return s
}

func (s *DescribeDomainRequest) SetInstanceId(v string) *DescribeDomainRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeDomainRequest) SetRegionId(v string) *DescribeDomainRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeDomainRequest) SetResourceGroupId(v string) *DescribeDomainRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeDomainRequest) Validate() error {
	return dara.Validate(s)
}
