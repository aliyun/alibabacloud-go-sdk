// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSystemAggregationRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAggregationIds(v []*int32) *ListSystemAggregationRulesRequest
	GetAggregationIds() []*int32
	SetCurrentPage(v int32) *ListSystemAggregationRulesRequest
	GetCurrentPage() *int32
	SetLang(v string) *ListSystemAggregationRulesRequest
	GetLang() *string
	SetPageSize(v int32) *ListSystemAggregationRulesRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListSystemAggregationRulesRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleName(v string) *ListSystemAggregationRulesRequest
	GetRuleName() *string
	SetRuleTypes(v []*int32) *ListSystemAggregationRulesRequest
	GetRuleTypes() []*int32
	SetSystemType(v int32) *ListSystemAggregationRulesRequest
	GetSystemType() *int32
}

type ListSystemAggregationRulesRequest struct {
	// The IDs of the rule clusters.
	AggregationIds []*int32 `json:"AggregationIds,omitempty" xml:"AggregationIds,omitempty" type:"Repeated"`
	// The page number of the current page returned during paging in a paged query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries returned per page during paging in a paged query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder. This is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The rule name.
	//
	// example:
	//
	// Rule****
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The list of rule types.
	RuleTypes []*int32 `json:"RuleTypes,omitempty" xml:"RuleTypes,omitempty" type:"Repeated"`
	// The operating system type. Valid values:
	//
	// - **2**: Windows
	//
	// - **1**: Linux
	//
	// - **0**: All
	//
	// example:
	//
	// 0
	SystemType *int32 `json:"SystemType,omitempty" xml:"SystemType,omitempty"`
}

func (s ListSystemAggregationRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSystemAggregationRulesRequest) GoString() string {
	return s.String()
}

func (s *ListSystemAggregationRulesRequest) GetAggregationIds() []*int32 {
	return s.AggregationIds
}

func (s *ListSystemAggregationRulesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListSystemAggregationRulesRequest) GetLang() *string {
	return s.Lang
}

func (s *ListSystemAggregationRulesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSystemAggregationRulesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListSystemAggregationRulesRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *ListSystemAggregationRulesRequest) GetRuleTypes() []*int32 {
	return s.RuleTypes
}

func (s *ListSystemAggregationRulesRequest) GetSystemType() *int32 {
	return s.SystemType
}

func (s *ListSystemAggregationRulesRequest) SetAggregationIds(v []*int32) *ListSystemAggregationRulesRequest {
	s.AggregationIds = v
	return s
}

func (s *ListSystemAggregationRulesRequest) SetCurrentPage(v int32) *ListSystemAggregationRulesRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListSystemAggregationRulesRequest) SetLang(v string) *ListSystemAggregationRulesRequest {
	s.Lang = &v
	return s
}

func (s *ListSystemAggregationRulesRequest) SetPageSize(v int32) *ListSystemAggregationRulesRequest {
	s.PageSize = &v
	return s
}

func (s *ListSystemAggregationRulesRequest) SetResourceDirectoryAccountId(v int64) *ListSystemAggregationRulesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListSystemAggregationRulesRequest) SetRuleName(v string) *ListSystemAggregationRulesRequest {
	s.RuleName = &v
	return s
}

func (s *ListSystemAggregationRulesRequest) SetRuleTypes(v []*int32) *ListSystemAggregationRulesRequest {
	s.RuleTypes = v
	return s
}

func (s *ListSystemAggregationRulesRequest) SetSystemType(v int32) *ListSystemAggregationRulesRequest {
	s.SystemType = &v
	return s
}

func (s *ListSystemAggregationRulesRequest) Validate() error {
	return dara.Validate(s)
}
