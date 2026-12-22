// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRuleGroupsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeRuleGroupsRequest
	GetCurrentPage() *int32
	SetInstanceId(v string) *DescribeRuleGroupsRequest
	GetInstanceId() *string
	SetLang(v string) *DescribeRuleGroupsRequest
	GetLang() *string
	SetPageSize(v int32) *DescribeRuleGroupsRequest
	GetPageSize() *int32
	SetPolicyId(v int64) *DescribeRuleGroupsRequest
	GetPolicyId() *int64
	SetRegion(v string) *DescribeRuleGroupsRequest
	GetRegion() *string
	SetRegionId(v string) *DescribeRuleGroupsRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeRuleGroupsRequest
	GetResourceGroupId() *string
	SetSourceIp(v string) *DescribeRuleGroupsRequest
	GetSourceIp() *string
	SetType(v int32) *DescribeRuleGroupsRequest
	GetType() *int32
	SetWafLang(v string) *DescribeRuleGroupsRequest
	GetWafLang() *string
}

type DescribeRuleGroupsRequest struct {
	// The page number. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The ID of the Web Application Firewall (WAF) instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query the ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_cdnsdf3****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The language of the response message. Valid values:
	//
	// - **zh*	- (default): Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The number of entries to return on each page. Default value: **10**.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the rule group. Only a single ID is supported.
	//
	// example:
	//
	// 1011
	PolicyId *int64 `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The region ID. Valid values:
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
	// - **cn-hangzhou**: the Chinese mainland
	//
	// - **ap-southeast-1**: outside the Chinese mainland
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
	// rg-aek2**
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter. The system automatically obtains the value.
	//
	// example:
	//
	// 60.208.*.*
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The type of the rule group. Valid values:
	//
	// - Empty: default value
	//
	// - **10**: system rule group
	//
	// - **1**: custom rule group
	//
	// example:
	//
	// 10
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
	// The language of the response message. Valid values:
	//
	// - **ZH*	- (default): Chinese
	//
	// - **EN**: English
	//
	// example:
	//
	// ZH
	WafLang *string `json:"WafLang,omitempty" xml:"WafLang,omitempty"`
}

func (s DescribeRuleGroupsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRuleGroupsRequest) GoString() string {
	return s.String()
}

func (s *DescribeRuleGroupsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeRuleGroupsRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeRuleGroupsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeRuleGroupsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeRuleGroupsRequest) GetPolicyId() *int64 {
	return s.PolicyId
}

func (s *DescribeRuleGroupsRequest) GetRegion() *string {
	return s.Region
}

func (s *DescribeRuleGroupsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeRuleGroupsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeRuleGroupsRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeRuleGroupsRequest) GetType() *int32 {
	return s.Type
}

func (s *DescribeRuleGroupsRequest) GetWafLang() *string {
	return s.WafLang
}

func (s *DescribeRuleGroupsRequest) SetCurrentPage(v int32) *DescribeRuleGroupsRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeRuleGroupsRequest) SetInstanceId(v string) *DescribeRuleGroupsRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeRuleGroupsRequest) SetLang(v string) *DescribeRuleGroupsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeRuleGroupsRequest) SetPageSize(v int32) *DescribeRuleGroupsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeRuleGroupsRequest) SetPolicyId(v int64) *DescribeRuleGroupsRequest {
	s.PolicyId = &v
	return s
}

func (s *DescribeRuleGroupsRequest) SetRegion(v string) *DescribeRuleGroupsRequest {
	s.Region = &v
	return s
}

func (s *DescribeRuleGroupsRequest) SetRegionId(v string) *DescribeRuleGroupsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeRuleGroupsRequest) SetResourceGroupId(v string) *DescribeRuleGroupsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeRuleGroupsRequest) SetSourceIp(v string) *DescribeRuleGroupsRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeRuleGroupsRequest) SetType(v int32) *DescribeRuleGroupsRequest {
	s.Type = &v
	return s
}

func (s *DescribeRuleGroupsRequest) SetWafLang(v string) *DescribeRuleGroupsRequest {
	s.WafLang = &v
	return s
}

func (s *DescribeRuleGroupsRequest) Validate() error {
	return dara.Validate(s)
}
