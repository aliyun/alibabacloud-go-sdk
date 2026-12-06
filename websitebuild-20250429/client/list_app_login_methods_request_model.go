// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAppLoginMethodsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *ListAppLoginMethodsRequest
	GetBizId() *string
	SetMaxResults(v int32) *ListAppLoginMethodsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAppLoginMethodsRequest
	GetNextToken() *string
}

type ListAppLoginMethodsRequest struct {
	// Required. The Wanxiaozhi business instance ID. The ID must be 1 to 128 characters in length and can contain letters, digits, underscores, periods, colons, and hyphens.
	//
	// This parameter is required.
	//
	// example:
	//
	// WS20261206090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The reserved pagination field. This operation returns all valid logon methods for the instance at once. Omit this parameter when you call this operation.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The reserved pagination cursor field. This operation does not require pagination. Omit this parameter when you call this operation.
	//
	// example:
	//
	// page-cursor-example-001
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListAppLoginMethodsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAppLoginMethodsRequest) GoString() string {
	return s.String()
}

func (s *ListAppLoginMethodsRequest) GetBizId() *string {
	return s.BizId
}

func (s *ListAppLoginMethodsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAppLoginMethodsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAppLoginMethodsRequest) SetBizId(v string) *ListAppLoginMethodsRequest {
	s.BizId = &v
	return s
}

func (s *ListAppLoginMethodsRequest) SetMaxResults(v int32) *ListAppLoginMethodsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAppLoginMethodsRequest) SetNextToken(v string) *ListAppLoginMethodsRequest {
	s.NextToken = &v
	return s
}

func (s *ListAppLoginMethodsRequest) Validate() error {
	return dara.Validate(s)
}
