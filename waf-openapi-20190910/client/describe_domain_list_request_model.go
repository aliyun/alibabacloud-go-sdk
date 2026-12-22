// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomainName(v string) *DescribeDomainListRequest
	GetDomainName() *string
	SetDomainNames(v []*string) *DescribeDomainListRequest
	GetDomainNames() []*string
	SetInstanceId(v string) *DescribeDomainListRequest
	GetInstanceId() *string
	SetIsSub(v int32) *DescribeDomainListRequest
	GetIsSub() *int32
	SetPageNumber(v int32) *DescribeDomainListRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeDomainListRequest
	GetPageSize() *int32
	SetRegionId(v string) *DescribeDomainListRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeDomainListRequest
	GetResourceGroupId() *string
}

type DescribeDomainListRequest struct {
	// The domain name to query.
	//
	// You can specify this parameter to check whether a domain name is added to WAF protection by using prefix matching.
	//
	// example:
	//
	// example.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The domain names to query.
	//
	// You can specify this parameter to check whether multiple domain names are added to WAF protection by using fuzzy match.
	//
	// example:
	//
	// example.com
	DomainNames []*string `json:"DomainNames,omitempty" xml:"DomainNames,omitempty" type:"Repeated"`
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
	// The type of domain names to query. Valid values:
	//
	// - **0*	- (default): Queries all domain names, including exact domain names and wildcard domain names.
	//
	// - **1**: Queries only exact domain names.
	//
	// example:
	//
	// 0
	IsSub *int32 `json:"IsSub,omitempty" xml:"IsSub,omitempty"`
	// The number of the page to return for a paged query when paging is used. Default value: **1**, which indicates the first page.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page for a paged query when paging is used. Default value: **10**, which indicates 10 entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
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
	// The ID of the resource group to which the WAF instance belongs in Resource Management. By default, this parameter is empty, which indicates the default resource group.
	//
	// For more information about resource groups, see [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeDomainListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainListRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainListRequest) GetDomainName() *string {
	return s.DomainName
}

func (s *DescribeDomainListRequest) GetDomainNames() []*string {
	return s.DomainNames
}

func (s *DescribeDomainListRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeDomainListRequest) GetIsSub() *int32 {
	return s.IsSub
}

func (s *DescribeDomainListRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeDomainListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeDomainListRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeDomainListRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeDomainListRequest) SetDomainName(v string) *DescribeDomainListRequest {
	s.DomainName = &v
	return s
}

func (s *DescribeDomainListRequest) SetDomainNames(v []*string) *DescribeDomainListRequest {
	s.DomainNames = v
	return s
}

func (s *DescribeDomainListRequest) SetInstanceId(v string) *DescribeDomainListRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeDomainListRequest) SetIsSub(v int32) *DescribeDomainListRequest {
	s.IsSub = &v
	return s
}

func (s *DescribeDomainListRequest) SetPageNumber(v int32) *DescribeDomainListRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeDomainListRequest) SetPageSize(v int32) *DescribeDomainListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeDomainListRequest) SetRegionId(v string) *DescribeDomainListRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeDomainListRequest) SetResourceGroupId(v string) *DescribeDomainListRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeDomainListRequest) Validate() error {
	return dara.Validate(s)
}
