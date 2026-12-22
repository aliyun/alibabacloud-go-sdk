// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLogServiceStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomainNames(v []*string) *DescribeLogServiceStatusRequest
	GetDomainNames() []*string
	SetInstanceId(v string) *DescribeLogServiceStatusRequest
	GetInstanceId() *string
	SetPageNumber(v int32) *DescribeLogServiceStatusRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeLogServiceStatusRequest
	GetPageSize() *int32
	SetRegion(v string) *DescribeLogServiceStatusRequest
	GetRegion() *string
	SetRegionId(v string) *DescribeLogServiceStatusRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeLogServiceStatusRequest
	GetResourceGroupId() *string
}

type DescribeLogServiceStatusRequest struct {
	// The list of domain names to query. You can query up to 10 domain names at a time. If you do not specify this parameter, all domain names are queried.
	//
	// > You can call the [DescribeDomainNames](https://help.aliyun.com/document_detail/86373.html) operation to query all domain names that are added to the WAF instance for protection.
	DomainNames []*string `json:"DomainNames,omitempty" xml:"DomainNames,omitempty" type:"Repeated"`
	// The ID of the WAF instance.
	//
	// > You can call the DescribeInstanceInfo operation to query the ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-zz11sr5****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The page number. Default value: **1**.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page for paging in a paged query. Default value: **10**.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region ID of Simple Log Service. Valid values:
	//
	// - **cn**: the Chinese mainland (default)
	//
	// - **cn-hongkong**: outside the Chinese mainland
	//
	// example:
	//
	// cn
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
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
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeLogServiceStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeLogServiceStatusRequest) GoString() string {
	return s.String()
}

func (s *DescribeLogServiceStatusRequest) GetDomainNames() []*string {
	return s.DomainNames
}

func (s *DescribeLogServiceStatusRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeLogServiceStatusRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeLogServiceStatusRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeLogServiceStatusRequest) GetRegion() *string {
	return s.Region
}

func (s *DescribeLogServiceStatusRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeLogServiceStatusRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeLogServiceStatusRequest) SetDomainNames(v []*string) *DescribeLogServiceStatusRequest {
	s.DomainNames = v
	return s
}

func (s *DescribeLogServiceStatusRequest) SetInstanceId(v string) *DescribeLogServiceStatusRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeLogServiceStatusRequest) SetPageNumber(v int32) *DescribeLogServiceStatusRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeLogServiceStatusRequest) SetPageSize(v int32) *DescribeLogServiceStatusRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeLogServiceStatusRequest) SetRegion(v string) *DescribeLogServiceStatusRequest {
	s.Region = &v
	return s
}

func (s *DescribeLogServiceStatusRequest) SetRegionId(v string) *DescribeLogServiceStatusRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeLogServiceStatusRequest) SetResourceGroupId(v string) *DescribeLogServiceStatusRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeLogServiceStatusRequest) Validate() error {
	return dara.Validate(s)
}
