// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSystemClientRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAggregationIds(v []*int32) *ListSystemClientRulesRequest
	GetAggregationIds() []*int32
	SetCurrentPage(v int32) *ListSystemClientRulesRequest
	GetCurrentPage() *int32
	SetIsContainer(v int32) *ListSystemClientRulesRequest
	GetIsContainer() *int32
	SetLang(v string) *ListSystemClientRulesRequest
	GetLang() *string
	SetPageSize(v int32) *ListSystemClientRulesRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListSystemClientRulesRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleName(v string) *ListSystemClientRulesRequest
	GetRuleName() *string
	SetRuleTypes(v []*int32) *ListSystemClientRulesRequest
	GetRuleTypes() []*int32
	SetSystemType(v int32) *ListSystemClientRulesRequest
	GetSystemType() *int32
}

type ListSystemClientRulesRequest struct {
	// The rule aggregation ID.
	AggregationIds []*int32 `json:"AggregationIds,omitempty" xml:"AggregationIds,omitempty" type:"Repeated"`
	// The page number of the current page for paging in a paged query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies whether to query only container images. Valid values:
	//
	// - **0**: No
	//
	// - **1**: Yes
	//
	// example:
	//
	// 1
	IsContainer *int32 `json:"IsContainer,omitempty" xml:"IsContainer,omitempty"`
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
	// The maximum number of entries to return on each page for paging in a paged query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The name of the system rule.
	//
	// example:
	//
	// Rule****
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The type of the system rule.
	RuleTypes []*int32 `json:"RuleTypes,omitempty" xml:"RuleTypes,omitempty" type:"Repeated"`
	// The type of the operating system. Valid values:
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

func (s ListSystemClientRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSystemClientRulesRequest) GoString() string {
	return s.String()
}

func (s *ListSystemClientRulesRequest) GetAggregationIds() []*int32 {
	return s.AggregationIds
}

func (s *ListSystemClientRulesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListSystemClientRulesRequest) GetIsContainer() *int32 {
	return s.IsContainer
}

func (s *ListSystemClientRulesRequest) GetLang() *string {
	return s.Lang
}

func (s *ListSystemClientRulesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSystemClientRulesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListSystemClientRulesRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *ListSystemClientRulesRequest) GetRuleTypes() []*int32 {
	return s.RuleTypes
}

func (s *ListSystemClientRulesRequest) GetSystemType() *int32 {
	return s.SystemType
}

func (s *ListSystemClientRulesRequest) SetAggregationIds(v []*int32) *ListSystemClientRulesRequest {
	s.AggregationIds = v
	return s
}

func (s *ListSystemClientRulesRequest) SetCurrentPage(v int32) *ListSystemClientRulesRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListSystemClientRulesRequest) SetIsContainer(v int32) *ListSystemClientRulesRequest {
	s.IsContainer = &v
	return s
}

func (s *ListSystemClientRulesRequest) SetLang(v string) *ListSystemClientRulesRequest {
	s.Lang = &v
	return s
}

func (s *ListSystemClientRulesRequest) SetPageSize(v int32) *ListSystemClientRulesRequest {
	s.PageSize = &v
	return s
}

func (s *ListSystemClientRulesRequest) SetResourceDirectoryAccountId(v int64) *ListSystemClientRulesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListSystemClientRulesRequest) SetRuleName(v string) *ListSystemClientRulesRequest {
	s.RuleName = &v
	return s
}

func (s *ListSystemClientRulesRequest) SetRuleTypes(v []*int32) *ListSystemClientRulesRequest {
	s.RuleTypes = v
	return s
}

func (s *ListSystemClientRulesRequest) SetSystemType(v int32) *ListSystemClientRulesRequest {
	s.SystemType = &v
	return s
}

func (s *ListSystemClientRulesRequest) Validate() error {
	return dara.Validate(s)
}
