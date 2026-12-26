// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBaseRuleChangeLogRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v string) *DescribeBaseRuleChangeLogRequest
	GetCategory() *string
	SetInstanceId(v string) *DescribeBaseRuleChangeLogRequest
	GetInstanceId() *string
	SetLang(v string) *DescribeBaseRuleChangeLogRequest
	GetLang() *string
	SetPageNumber(v int32) *DescribeBaseRuleChangeLogRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeBaseRuleChangeLogRequest
	GetPageSize() *int32
	SetRegionId(v string) *DescribeBaseRuleChangeLogRequest
	GetRegionId() *string
	SetResourceManagerResourceGroupId(v string) *DescribeBaseRuleChangeLogRequest
	GetResourceManagerResourceGroupId() *string
}

type DescribeBaseRuleChangeLogRequest struct {
	// The system rule category. Valid values:
	//
	// - **request*	- (default): inbound rules
	//
	// - **full_transaction**: bidirectional rules
	//
	// example:
	//
	// request
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-mp9153****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The language of the rule name. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The number of the page to return for paging. Default value: **1**, which indicates the first page.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page for paging.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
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
	// The ID of the Alibaba Cloud resource group.
	//
	// example:
	//
	// rg-acfm***q
	ResourceManagerResourceGroupId *string `json:"ResourceManagerResourceGroupId,omitempty" xml:"ResourceManagerResourceGroupId,omitempty"`
}

func (s DescribeBaseRuleChangeLogRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeBaseRuleChangeLogRequest) GoString() string {
	return s.String()
}

func (s *DescribeBaseRuleChangeLogRequest) GetCategory() *string {
	return s.Category
}

func (s *DescribeBaseRuleChangeLogRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeBaseRuleChangeLogRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeBaseRuleChangeLogRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeBaseRuleChangeLogRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeBaseRuleChangeLogRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeBaseRuleChangeLogRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *DescribeBaseRuleChangeLogRequest) SetCategory(v string) *DescribeBaseRuleChangeLogRequest {
	s.Category = &v
	return s
}

func (s *DescribeBaseRuleChangeLogRequest) SetInstanceId(v string) *DescribeBaseRuleChangeLogRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeBaseRuleChangeLogRequest) SetLang(v string) *DescribeBaseRuleChangeLogRequest {
	s.Lang = &v
	return s
}

func (s *DescribeBaseRuleChangeLogRequest) SetPageNumber(v int32) *DescribeBaseRuleChangeLogRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeBaseRuleChangeLogRequest) SetPageSize(v int32) *DescribeBaseRuleChangeLogRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeBaseRuleChangeLogRequest) SetRegionId(v string) *DescribeBaseRuleChangeLogRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeBaseRuleChangeLogRequest) SetResourceManagerResourceGroupId(v string) *DescribeBaseRuleChangeLogRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *DescribeBaseRuleChangeLogRequest) Validate() error {
	return dara.Validate(s)
}
