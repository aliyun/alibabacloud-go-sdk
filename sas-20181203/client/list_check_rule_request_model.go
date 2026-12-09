// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCheckRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckId(v int64) *ListCheckRuleRequest
	GetCheckId() *int64
	SetCheckName(v string) *ListCheckRuleRequest
	GetCheckName() *string
	SetCurrentPage(v int32) *ListCheckRuleRequest
	GetCurrentPage() *int32
	SetEffectStatus(v string) *ListCheckRuleRequest
	GetEffectStatus() *string
	SetLang(v string) *ListCheckRuleRequest
	GetLang() *string
	SetPageSize(v int32) *ListCheckRuleRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListCheckRuleRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleType(v string) *ListCheckRuleRequest
	GetRuleType() *string
	SetScopeType(v string) *ListCheckRuleRequest
	GetScopeType() *string
	SetTaskSources(v []*string) *ListCheckRuleRequest
	GetTaskSources() []*string
}

type ListCheckRuleRequest struct {
	// The ID of the check item.
	//
	// > You can call the [ListCheckResult](~~ListCheckResult~~) operation to obtain the check item ID.
	//
	// example:
	//
	// 58
	CheckId *int64 `json:"CheckId,omitempty" xml:"CheckId,omitempty"`
	// The name of the check item.
	//
	// example:
	//
	// checkName
	CheckName *string `json:"CheckName,omitempty" xml:"CheckName,omitempty"`
	// The page number of the current page returned for a paging query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The effective status of the whitelist.
	//
	// example:
	//
	// EFFECTIVE
	EffectStatus *string `json:"EffectStatus,omitempty" xml:"EffectStatus,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - zh: Chinese.
	//
	// - en: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The number of check items to return on each page for a paging query. Default value: **20**.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The rule type. Default value: **WHITE**. Valid values:
	//
	// - **WHITE**: Whitelist.
	//
	// example:
	//
	// WHITE
	RuleType *string `json:"RuleType,omitempty" xml:"RuleType,omitempty"`
	// The effective scope of the rule. Valid values:
	//
	// - **INSTNACE**: Instance.
	//
	// - **ITEM**: Check item.
	//
	// example:
	//
	// INSTANCE
	ScopeType *string `json:"ScopeType,omitempty" xml:"ScopeType,omitempty"`
	// The list of task sources.
	TaskSources []*string `json:"TaskSources,omitempty" xml:"TaskSources,omitempty" type:"Repeated"`
}

func (s ListCheckRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCheckRuleRequest) GoString() string {
	return s.String()
}

func (s *ListCheckRuleRequest) GetCheckId() *int64 {
	return s.CheckId
}

func (s *ListCheckRuleRequest) GetCheckName() *string {
	return s.CheckName
}

func (s *ListCheckRuleRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListCheckRuleRequest) GetEffectStatus() *string {
	return s.EffectStatus
}

func (s *ListCheckRuleRequest) GetLang() *string {
	return s.Lang
}

func (s *ListCheckRuleRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCheckRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListCheckRuleRequest) GetRuleType() *string {
	return s.RuleType
}

func (s *ListCheckRuleRequest) GetScopeType() *string {
	return s.ScopeType
}

func (s *ListCheckRuleRequest) GetTaskSources() []*string {
	return s.TaskSources
}

func (s *ListCheckRuleRequest) SetCheckId(v int64) *ListCheckRuleRequest {
	s.CheckId = &v
	return s
}

func (s *ListCheckRuleRequest) SetCheckName(v string) *ListCheckRuleRequest {
	s.CheckName = &v
	return s
}

func (s *ListCheckRuleRequest) SetCurrentPage(v int32) *ListCheckRuleRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListCheckRuleRequest) SetEffectStatus(v string) *ListCheckRuleRequest {
	s.EffectStatus = &v
	return s
}

func (s *ListCheckRuleRequest) SetLang(v string) *ListCheckRuleRequest {
	s.Lang = &v
	return s
}

func (s *ListCheckRuleRequest) SetPageSize(v int32) *ListCheckRuleRequest {
	s.PageSize = &v
	return s
}

func (s *ListCheckRuleRequest) SetResourceDirectoryAccountId(v int64) *ListCheckRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListCheckRuleRequest) SetRuleType(v string) *ListCheckRuleRequest {
	s.RuleType = &v
	return s
}

func (s *ListCheckRuleRequest) SetScopeType(v string) *ListCheckRuleRequest {
	s.ScopeType = &v
	return s
}

func (s *ListCheckRuleRequest) SetTaskSources(v []*string) *ListCheckRuleRequest {
	s.TaskSources = v
	return s
}

func (s *ListCheckRuleRequest) Validate() error {
	return dara.Validate(s)
}
