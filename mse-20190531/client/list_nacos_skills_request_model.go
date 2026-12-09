// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNacosSkillsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *ListNacosSkillsRequest
	GetInstanceId() *string
	SetMaxResults(v int32) *ListNacosSkillsRequest
	GetMaxResults() *int32
	SetNamespaceId(v string) *ListNacosSkillsRequest
	GetNamespaceId() *string
	SetNextToken(v string) *ListNacosSkillsRequest
	GetNextToken() *string
	SetOrderBy(v string) *ListNacosSkillsRequest
	GetOrderBy() *string
	SetOwner(v string) *ListNacosSkillsRequest
	GetOwner() *string
	SetPageNo(v int32) *ListNacosSkillsRequest
	GetPageNo() *int32
	SetPageSize(v int32) *ListNacosSkillsRequest
	GetPageSize() *int32
	SetScope(v string) *ListNacosSkillsRequest
	GetScope() *string
	SetSearch(v string) *ListNacosSkillsRequest
	GetSearch() *string
	SetSkillName(v string) *ListNacosSkillsRequest
	GetSkillName() *string
}

type ListNacosSkillsRequest struct {
	// The ID of the Nacos instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// mse-cn-0d9example
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// An optional pagination parameter that specifies the maximum number of records expected to be returned for a single request. The existing page-based pagination still uses PageNo and PageSize.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The ID of the namespace in the target Nacos instance. To specify the default namespace, explicitly pass public.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	NamespaceId *string `json:"NamespaceId,omitempty" xml:"NamespaceId,omitempty"`
	// An optional pagination parameter. Use the NextToken returned in the response to query subsequent data. You do not need to specify this parameter if you do not use cursor-based pagination.
	//
	// example:
	//
	// next-page-token
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The field used for sorting. Valid values: download_count. Default value: gmt_modified.
	//
	// example:
	//
	// download_count
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// Filters skills by owner.
	//
	// example:
	//
	// user123
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 50.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Filters skills by visibility. Valid values: PUBLIC and PRIVATE.
	//
	// example:
	//
	// PUBLIC
	Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
	// The search mode. Valid values: accurate (exact match) and blur (fuzzy match).
	//
	// example:
	//
	// blur
	Search *string `json:"Search,omitempty" xml:"Search,omitempty"`
	// The keyword used for filtering.
	//
	// example:
	//
	// customer
	SkillName *string `json:"SkillName,omitempty" xml:"SkillName,omitempty"`
}

func (s ListNacosSkillsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListNacosSkillsRequest) GoString() string {
	return s.String()
}

func (s *ListNacosSkillsRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListNacosSkillsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListNacosSkillsRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *ListNacosSkillsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListNacosSkillsRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListNacosSkillsRequest) GetOwner() *string {
	return s.Owner
}

func (s *ListNacosSkillsRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *ListNacosSkillsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListNacosSkillsRequest) GetScope() *string {
	return s.Scope
}

func (s *ListNacosSkillsRequest) GetSearch() *string {
	return s.Search
}

func (s *ListNacosSkillsRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *ListNacosSkillsRequest) SetInstanceId(v string) *ListNacosSkillsRequest {
	s.InstanceId = &v
	return s
}

func (s *ListNacosSkillsRequest) SetMaxResults(v int32) *ListNacosSkillsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListNacosSkillsRequest) SetNamespaceId(v string) *ListNacosSkillsRequest {
	s.NamespaceId = &v
	return s
}

func (s *ListNacosSkillsRequest) SetNextToken(v string) *ListNacosSkillsRequest {
	s.NextToken = &v
	return s
}

func (s *ListNacosSkillsRequest) SetOrderBy(v string) *ListNacosSkillsRequest {
	s.OrderBy = &v
	return s
}

func (s *ListNacosSkillsRequest) SetOwner(v string) *ListNacosSkillsRequest {
	s.Owner = &v
	return s
}

func (s *ListNacosSkillsRequest) SetPageNo(v int32) *ListNacosSkillsRequest {
	s.PageNo = &v
	return s
}

func (s *ListNacosSkillsRequest) SetPageSize(v int32) *ListNacosSkillsRequest {
	s.PageSize = &v
	return s
}

func (s *ListNacosSkillsRequest) SetScope(v string) *ListNacosSkillsRequest {
	s.Scope = &v
	return s
}

func (s *ListNacosSkillsRequest) SetSearch(v string) *ListNacosSkillsRequest {
	s.Search = &v
	return s
}

func (s *ListNacosSkillsRequest) SetSkillName(v string) *ListNacosSkillsRequest {
	s.SkillName = &v
	return s
}

func (s *ListNacosSkillsRequest) Validate() error {
	return dara.Validate(s)
}
