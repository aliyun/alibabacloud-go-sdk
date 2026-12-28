// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSasContainerWebDefenseRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCriteria(v string) *ListSasContainerWebDefenseRuleRequest
	GetCriteria() *string
	SetCurrentPage(v int32) *ListSasContainerWebDefenseRuleRequest
	GetCurrentPage() *int32
	SetLogicalExp(v string) *ListSasContainerWebDefenseRuleRequest
	GetLogicalExp() *string
	SetPageSize(v int32) *ListSasContainerWebDefenseRuleRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListSasContainerWebDefenseRuleRequest
	GetResourceDirectoryAccountId() *int64
}

type ListSasContainerWebDefenseRuleRequest struct {
	// Sets the conditions for searching assets. This parameter is in JSON format and contains the following fields:
	//
	// - **name**: The search item.
	//
	// - **value**: The value of the search item.
	//
	// - **logicalExp**: The logical relationship that applies to multiple search item values. Valid values:
	//
	//     - **OR**: The logical relationship between multiple search item values is OR.
	//
	//     - **AND**: The logical relationship between multiple search item values is AND.
	//
	// example:
	//
	// [{\"name\":\"ruleName\",\"value\":\"test-1818\",\"logicalExp\":\"AND\"}]
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// Sets the page number of the current page to display during a paged query. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Sets the logical relationship that applies to multiple search conditions. Valid values:
	//
	// - **OR**: The logical relationship between multiple search conditions is OR.
	//
	// - **AND**: The logical relationship between multiple search conditions is AND.
	//
	// example:
	//
	// OR
	LogicalExp *string `json:"LogicalExp,omitempty" xml:"LogicalExp,omitempty"`
	// Sets the number of assets to display on each page during a paged query. Default value: **20**, which indicates that 20 assets are displayed on each page.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts of the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListSasContainerWebDefenseRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSasContainerWebDefenseRuleRequest) GoString() string {
	return s.String()
}

func (s *ListSasContainerWebDefenseRuleRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *ListSasContainerWebDefenseRuleRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListSasContainerWebDefenseRuleRequest) GetLogicalExp() *string {
	return s.LogicalExp
}

func (s *ListSasContainerWebDefenseRuleRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSasContainerWebDefenseRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListSasContainerWebDefenseRuleRequest) SetCriteria(v string) *ListSasContainerWebDefenseRuleRequest {
	s.Criteria = &v
	return s
}

func (s *ListSasContainerWebDefenseRuleRequest) SetCurrentPage(v int32) *ListSasContainerWebDefenseRuleRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListSasContainerWebDefenseRuleRequest) SetLogicalExp(v string) *ListSasContainerWebDefenseRuleRequest {
	s.LogicalExp = &v
	return s
}

func (s *ListSasContainerWebDefenseRuleRequest) SetPageSize(v int32) *ListSasContainerWebDefenseRuleRequest {
	s.PageSize = &v
	return s
}

func (s *ListSasContainerWebDefenseRuleRequest) SetResourceDirectoryAccountId(v int64) *ListSasContainerWebDefenseRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListSasContainerWebDefenseRuleRequest) Validate() error {
	return dara.Validate(s)
}
