// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoTagRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListAutoTagRulesRequest
	GetCurrentPage() *int32
	SetPageSize(v int32) *ListAutoTagRulesRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListAutoTagRulesRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleName(v string) *ListAutoTagRulesRequest
	GetRuleName() *string
}

type ListAutoTagRulesRequest struct {
	// The page number of the page to return. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The maximum number of entries to return per page during paging in a paged query. Default value: 20. If you leave this parameter empty, 20 entries are returned by default. Specify a value for this parameter.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The name of the rule.
	//
	// example:
	//
	// text-001
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
}

func (s ListAutoTagRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAutoTagRulesRequest) GoString() string {
	return s.String()
}

func (s *ListAutoTagRulesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListAutoTagRulesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAutoTagRulesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListAutoTagRulesRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *ListAutoTagRulesRequest) SetCurrentPage(v int32) *ListAutoTagRulesRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListAutoTagRulesRequest) SetPageSize(v int32) *ListAutoTagRulesRequest {
	s.PageSize = &v
	return s
}

func (s *ListAutoTagRulesRequest) SetResourceDirectoryAccountId(v int64) *ListAutoTagRulesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListAutoTagRulesRequest) SetRuleName(v string) *ListAutoTagRulesRequest {
	s.RuleName = &v
	return s
}

func (s *ListAutoTagRulesRequest) Validate() error {
	return dara.Validate(s)
}
