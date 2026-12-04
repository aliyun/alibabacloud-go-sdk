// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAscOrder(v bool) *GetStorageSuggestionRequest
	GetAscOrder() *bool
	SetOrderColumn(v string) *GetStorageSuggestionRequest
	GetOrderColumn() *string
	SetPageNumber(v int64) *GetStorageSuggestionRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *GetStorageSuggestionRequest
	GetPageSize() *int64
	SetProjectPrefix(v string) *GetStorageSuggestionRequest
	GetProjectPrefix() *string
	SetRegion(v string) *GetStorageSuggestionRequest
	GetRegion() *string
	SetTenantId(v string) *GetStorageSuggestionRequest
	GetTenantId() *string
}

type GetStorageSuggestionRequest struct {
	// Specifies whether to sort the results in ascending order based on the specified field. Default value: false, which indicates descending order.
	AscOrder *bool `json:"ascOrder,omitempty" xml:"ascOrder,omitempty"`
	// The sort field. Valid values: price, suggestedPrice, and savedPrice. Default value: savedPrice.
	//
	// example:
	//
	// savedPrice
	OrderColumn *string `json:"orderColumn,omitempty" xml:"orderColumn,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of records to return per page. Default value: 10. Maximum value: 100.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The project name prefix. If omitted, all projects are queried.
	//
	// example:
	//
	// example
	ProjectPrefix *string `json:"projectPrefix,omitempty" xml:"projectPrefix,omitempty"`
	// The MaxCompute region ID. If omitted, the region in the request context is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The MaxCompute tenant ID. If omitted, the tenant in the request context is used.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetStorageSuggestionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionRequest) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionRequest) GetAscOrder() *bool {
	return s.AscOrder
}

func (s *GetStorageSuggestionRequest) GetOrderColumn() *string {
	return s.OrderColumn
}

func (s *GetStorageSuggestionRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *GetStorageSuggestionRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *GetStorageSuggestionRequest) GetProjectPrefix() *string {
	return s.ProjectPrefix
}

func (s *GetStorageSuggestionRequest) GetRegion() *string {
	return s.Region
}

func (s *GetStorageSuggestionRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetStorageSuggestionRequest) SetAscOrder(v bool) *GetStorageSuggestionRequest {
	s.AscOrder = &v
	return s
}

func (s *GetStorageSuggestionRequest) SetOrderColumn(v string) *GetStorageSuggestionRequest {
	s.OrderColumn = &v
	return s
}

func (s *GetStorageSuggestionRequest) SetPageNumber(v int64) *GetStorageSuggestionRequest {
	s.PageNumber = &v
	return s
}

func (s *GetStorageSuggestionRequest) SetPageSize(v int64) *GetStorageSuggestionRequest {
	s.PageSize = &v
	return s
}

func (s *GetStorageSuggestionRequest) SetProjectPrefix(v string) *GetStorageSuggestionRequest {
	s.ProjectPrefix = &v
	return s
}

func (s *GetStorageSuggestionRequest) SetRegion(v string) *GetStorageSuggestionRequest {
	s.Region = &v
	return s
}

func (s *GetStorageSuggestionRequest) SetTenantId(v string) *GetStorageSuggestionRequest {
	s.TenantId = &v
	return s
}

func (s *GetStorageSuggestionRequest) Validate() error {
	return dara.Validate(s)
}
