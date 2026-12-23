// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePdnsOperateLogsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetActionType(v string) *DescribePdnsOperateLogsRequest
	GetActionType() *string
	SetEndDate(v string) *DescribePdnsOperateLogsRequest
	GetEndDate() *string
	SetKeyword(v string) *DescribePdnsOperateLogsRequest
	GetKeyword() *string
	SetLang(v string) *DescribePdnsOperateLogsRequest
	GetLang() *string
	SetPageNumber(v int64) *DescribePdnsOperateLogsRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribePdnsOperateLogsRequest
	GetPageSize() *int64
	SetResourceType(v string) *DescribePdnsOperateLogsRequest
	GetResourceType() *string
	SetStartDate(v string) *DescribePdnsOperateLogsRequest
	GetStartDate() *string
}

type DescribePdnsOperateLogsRequest struct {
	// The operation type. Valid values: ADD, UPDATE, and DELETE.
	//
	// example:
	//
	// ADD
	ActionType *string `json:"ActionType,omitempty" xml:"ActionType,omitempty"`
	// The end date for the query. Format: YYYY-MM-DD.
	//
	// example:
	//
	// 2024-07-01
	EndDate *string `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// The keyword used to filter operations by content.
	//
	// example:
	//
	// test
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// Specifies the language for the request and response. Valid values: zh for Chinese and en for English. Default value: zh.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The page number. Pages start from 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page in a paging query.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The resource type. Valid values: HTTPDNS and UDP.
	//
	// example:
	//
	// HTTPDNS
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The start date for the query. Format: YYYY-MM-DD.
	//
	// example:
	//
	// 2024-06-14
	StartDate *string `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
}

func (s DescribePdnsOperateLogsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribePdnsOperateLogsRequest) GoString() string {
	return s.String()
}

func (s *DescribePdnsOperateLogsRequest) GetActionType() *string {
	return s.ActionType
}

func (s *DescribePdnsOperateLogsRequest) GetEndDate() *string {
	return s.EndDate
}

func (s *DescribePdnsOperateLogsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *DescribePdnsOperateLogsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribePdnsOperateLogsRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribePdnsOperateLogsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribePdnsOperateLogsRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *DescribePdnsOperateLogsRequest) GetStartDate() *string {
	return s.StartDate
}

func (s *DescribePdnsOperateLogsRequest) SetActionType(v string) *DescribePdnsOperateLogsRequest {
	s.ActionType = &v
	return s
}

func (s *DescribePdnsOperateLogsRequest) SetEndDate(v string) *DescribePdnsOperateLogsRequest {
	s.EndDate = &v
	return s
}

func (s *DescribePdnsOperateLogsRequest) SetKeyword(v string) *DescribePdnsOperateLogsRequest {
	s.Keyword = &v
	return s
}

func (s *DescribePdnsOperateLogsRequest) SetLang(v string) *DescribePdnsOperateLogsRequest {
	s.Lang = &v
	return s
}

func (s *DescribePdnsOperateLogsRequest) SetPageNumber(v int64) *DescribePdnsOperateLogsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribePdnsOperateLogsRequest) SetPageSize(v int64) *DescribePdnsOperateLogsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribePdnsOperateLogsRequest) SetResourceType(v string) *DescribePdnsOperateLogsRequest {
	s.ResourceType = &v
	return s
}

func (s *DescribePdnsOperateLogsRequest) SetStartDate(v string) *DescribePdnsOperateLogsRequest {
	s.StartDate = &v
	return s
}

func (s *DescribePdnsOperateLogsRequest) Validate() error {
	return dara.Validate(s)
}
