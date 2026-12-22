// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainNamesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *DescribeDomainNamesRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeDomainNamesRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeDomainNamesRequest
	GetResourceGroupId() *string
}

type DescribeDomainNamesRequest struct {
	// Instance ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query instance ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_elasticity-cn-0xldbqt****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region where the WAF instance resides. Valid values:
	//
	// - **cn-hangzhou**: the Chinese mainland
	//
	// - **ap-southeast-1**: outside the Chinese mainland
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group to which the domain name belongs in Resource Management. If this parameter is left empty, the domain name belongs to the default resource group.
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeDomainNamesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainNamesRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainNamesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeDomainNamesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeDomainNamesRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeDomainNamesRequest) SetInstanceId(v string) *DescribeDomainNamesRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeDomainNamesRequest) SetRegionId(v string) *DescribeDomainNamesRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeDomainNamesRequest) SetResourceGroupId(v string) *DescribeDomainNamesRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeDomainNamesRequest) Validate() error {
	return dara.Validate(s)
}
