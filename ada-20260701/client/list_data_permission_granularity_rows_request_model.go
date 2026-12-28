// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataPermissionGranularityRowsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomerUserId(v string) *ListDataPermissionGranularityRowsRequest
	GetCustomerUserId() *string
	SetGranularityId(v string) *ListDataPermissionGranularityRowsRequest
	GetGranularityId() *string
	SetKeyword(v string) *ListDataPermissionGranularityRowsRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListDataPermissionGranularityRowsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListDataPermissionGranularityRowsRequest
	GetNextToken() *string
}

type ListDataPermissionGranularityRowsRequest struct {
	// Optional. The business system user ID used to exactly filter authorization data.
	//
	// example:
	//
	// emp_001
	CustomerUserId *string `json:"CustomerUserId,omitempty" xml:"CustomerUserId,omitempty"`
	// Required. The ID of the destination permission granularity.
	//
	// This parameter is required.
	//
	// example:
	//
	// dpgran_01j8example001
	GranularityId *string `json:"GranularityId,omitempty" xml:"GranularityId,omitempty"`
	// Optional. The keyword used to perform a fuzzy search by business system user ID, permission dimension value, or remark.
	//
	// example:
	//
	// East China
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// The minimum value is 1, and the default value is 100. If the value exceeds 100, it is processed as 100. Explicitly passing 0 returns a parameter error.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// Do not pass this parameter for the first request. When paginating, pass the value returned from the previous page and keep the filter conditions consistent. An empty string indicates the last page.
	//
	// example:
	//
	// eyJvZmZzZXQiOjIwfQ
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListDataPermissionGranularityRowsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDataPermissionGranularityRowsRequest) GoString() string {
	return s.String()
}

func (s *ListDataPermissionGranularityRowsRequest) GetCustomerUserId() *string {
	return s.CustomerUserId
}

func (s *ListDataPermissionGranularityRowsRequest) GetGranularityId() *string {
	return s.GranularityId
}

func (s *ListDataPermissionGranularityRowsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListDataPermissionGranularityRowsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDataPermissionGranularityRowsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDataPermissionGranularityRowsRequest) SetCustomerUserId(v string) *ListDataPermissionGranularityRowsRequest {
	s.CustomerUserId = &v
	return s
}

func (s *ListDataPermissionGranularityRowsRequest) SetGranularityId(v string) *ListDataPermissionGranularityRowsRequest {
	s.GranularityId = &v
	return s
}

func (s *ListDataPermissionGranularityRowsRequest) SetKeyword(v string) *ListDataPermissionGranularityRowsRequest {
	s.Keyword = &v
	return s
}

func (s *ListDataPermissionGranularityRowsRequest) SetMaxResults(v int32) *ListDataPermissionGranularityRowsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListDataPermissionGranularityRowsRequest) SetNextToken(v string) *ListDataPermissionGranularityRowsRequest {
	s.NextToken = &v
	return s
}

func (s *ListDataPermissionGranularityRowsRequest) Validate() error {
	return dara.Validate(s)
}
