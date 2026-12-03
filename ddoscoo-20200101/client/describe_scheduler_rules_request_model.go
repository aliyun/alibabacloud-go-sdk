// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSchedulerRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *DescribeSchedulerRulesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeSchedulerRulesRequest
	GetPageSize() *int32
	SetResourceGroupId(v string) *DescribeSchedulerRulesRequest
	GetResourceGroupId() *string
	SetRuleName(v string) *DescribeSchedulerRulesRequest
	GetRuleName() *string
}

type DescribeSchedulerRulesRequest struct {
	// The page number to return for a paged query. For example, to query the first page of results, set the value to **1**.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the resource group to which the Anti-DDoS Pro or Anti-DDoS Premium instance belongs in Resource Management. By default, this parameter is empty, which indicates that the instance belongs to the default resource group.
	//
	// example:
	//
	// default
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The name of the rule.
	//
	// example:
	//
	// testrule
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
}

func (s DescribeSchedulerRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSchedulerRulesRequest) GoString() string {
	return s.String()
}

func (s *DescribeSchedulerRulesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeSchedulerRulesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeSchedulerRulesRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeSchedulerRulesRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *DescribeSchedulerRulesRequest) SetPageNumber(v int32) *DescribeSchedulerRulesRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeSchedulerRulesRequest) SetPageSize(v int32) *DescribeSchedulerRulesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeSchedulerRulesRequest) SetResourceGroupId(v string) *DescribeSchedulerRulesRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeSchedulerRulesRequest) SetRuleName(v string) *DescribeSchedulerRulesRequest {
	s.RuleName = &v
	return s
}

func (s *DescribeSchedulerRulesRequest) Validate() error {
	return dara.Validate(s)
}
