// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainAdvanceConfigsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomainList(v string) *DescribeDomainAdvanceConfigsRequest
	GetDomainList() *string
	SetInstanceId(v string) *DescribeDomainAdvanceConfigsRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeDomainAdvanceConfigsRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeDomainAdvanceConfigsRequest
	GetResourceGroupId() *string
}

type DescribeDomainAdvanceConfigsRequest struct {
	// The domain names whose configuration details you want to query. You can specify multiple domain names at a time. Separate multiple domain names with commas (,).
	//
	// > You can call the [DescribeDomainList](https://help.aliyun.com/document_detail/255880.html) operation to query all domain names that are added to WAF for protection.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.aliyundoc.com
	DomainList *string `json:"DomainList,omitempty" xml:"DomainList,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query the ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-2r427ng****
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
	// The ID of the resource group to which the website domain name belongs in Resource Management.
	//
	// If you do not specify this parameter, the default resource group is used.
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeDomainAdvanceConfigsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainAdvanceConfigsRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainAdvanceConfigsRequest) GetDomainList() *string {
	return s.DomainList
}

func (s *DescribeDomainAdvanceConfigsRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeDomainAdvanceConfigsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeDomainAdvanceConfigsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeDomainAdvanceConfigsRequest) SetDomainList(v string) *DescribeDomainAdvanceConfigsRequest {
	s.DomainList = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsRequest) SetInstanceId(v string) *DescribeDomainAdvanceConfigsRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsRequest) SetRegionId(v string) *DescribeDomainAdvanceConfigsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsRequest) SetResourceGroupId(v string) *DescribeDomainAdvanceConfigsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeDomainAdvanceConfigsRequest) Validate() error {
	return dara.Validate(s)
}
