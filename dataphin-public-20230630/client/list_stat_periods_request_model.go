// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListStatPeriodsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *ListStatPeriodsRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListStatPeriodsRequest
	GetOpUserId() *string
	SetQuery(v *ListStatPeriodsRequestQuery) *ListStatPeriodsRequest
	GetQuery() *ListStatPeriodsRequestQuery
}

type ListStatPeriodsRequest struct {
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Optional. The pagination and filtering conditions in JSON format. If omitted, the first page is queried with 20 entries per page. Example: {"Keyword":"Last 1 day","Page":1,"PageSize":20}.
	Query *ListStatPeriodsRequestQuery `json:"Query,omitempty" xml:"Query,omitempty" type:"Struct"`
}

func (s ListStatPeriodsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListStatPeriodsRequest) GoString() string {
	return s.String()
}

func (s *ListStatPeriodsRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListStatPeriodsRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListStatPeriodsRequest) GetQuery() *ListStatPeriodsRequestQuery {
	return s.Query
}

func (s *ListStatPeriodsRequest) SetOpTenantId(v int64) *ListStatPeriodsRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListStatPeriodsRequest) SetOpUserId(v string) *ListStatPeriodsRequest {
	s.OpUserId = &v
	return s
}

func (s *ListStatPeriodsRequest) SetQuery(v *ListStatPeriodsRequestQuery) *ListStatPeriodsRequest {
	s.Query = v
	return s
}

func (s *ListStatPeriodsRequest) Validate() error {
	if s.Query != nil {
		if err := s.Query.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListStatPeriodsRequestQuery struct {
	// Optional. Enter a part of the English or Chinese name for fuzzy match. If omitted or only blank spaces are passed, no name filtering is applied.
	//
	// example:
	//
	// 1d
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// Optional. The page number, starting from 1. Default value: 1. Increment Page by 1 for each subsequent page while keeping other filtering conditions unchanged.
	//
	// example:
	//
	// 1
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// Optional. The number of entries per page. Default value: 20. Both Page and PageSize must be positive integers, and their product must not exceed 2147483647.
	//
	// example:
	//
	// 100
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListStatPeriodsRequestQuery) String() string {
	return dara.Prettify(s)
}

func (s ListStatPeriodsRequestQuery) GoString() string {
	return s.String()
}

func (s *ListStatPeriodsRequestQuery) GetKeyword() *string {
	return s.Keyword
}

func (s *ListStatPeriodsRequestQuery) GetPage() *int32 {
	return s.Page
}

func (s *ListStatPeriodsRequestQuery) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListStatPeriodsRequestQuery) SetKeyword(v string) *ListStatPeriodsRequestQuery {
	s.Keyword = &v
	return s
}

func (s *ListStatPeriodsRequestQuery) SetPage(v int32) *ListStatPeriodsRequestQuery {
	s.Page = &v
	return s
}

func (s *ListStatPeriodsRequestQuery) SetPageSize(v int32) *ListStatPeriodsRequestQuery {
	s.PageSize = &v
	return s
}

func (s *ListStatPeriodsRequestQuery) Validate() error {
	return dara.Validate(s)
}
