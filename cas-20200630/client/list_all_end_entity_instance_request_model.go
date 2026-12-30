// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAllEndEntityInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListAllEndEntityInstanceRequest
	GetCurrentPage() *int32
	SetMaxResults(v int32) *ListAllEndEntityInstanceRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAllEndEntityInstanceRequest
	GetNextToken() *string
	SetParentId(v int64) *ListAllEndEntityInstanceRequest
	GetParentId() *int64
	SetRecursiveChildren(v int32) *ListAllEndEntityInstanceRequest
	GetRecursiveChildren() *int32
	SetShowSize(v int32) *ListAllEndEntityInstanceRequest
	GetShowSize() *int32
}

type ListAllEndEntityInstanceRequest struct {
	// The page number of the instance list.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The maximum number of entries to return in this request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token used to start the next query. If NextToken is empty, no more results are available.
	//
	// example:
	//
	// 1d2db86sca4384811e0b5e8707e68181f
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the parent instance.
	//
	// This parameter is actually required. If it is not provided, the API returns MissingParameter.ParentId (400).
	//
	// The resource type and acquisition method (console list) corresponding to this integer ID.
	//
	// example:
	//
	// 37633
	ParentId *int64 `json:"ParentId,omitempty" xml:"ParentId,omitempty"`
	// Specifies whether to include billing type information in the response. Valid values:
	//
	// - **0**: Do not include.
	//
	// - **1**: Include.
	//
	// example:
	//
	// 9
	RecursiveChildren *int32 `json:"RecursiveChildren,omitempty" xml:"RecursiveChildren,omitempty"`
	// The maximum number of entries to return on each page during a paged query.
	//
	// example:
	//
	// 20
	ShowSize *int32 `json:"ShowSize,omitempty" xml:"ShowSize,omitempty"`
}

func (s ListAllEndEntityInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAllEndEntityInstanceRequest) GoString() string {
	return s.String()
}

func (s *ListAllEndEntityInstanceRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListAllEndEntityInstanceRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAllEndEntityInstanceRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAllEndEntityInstanceRequest) GetParentId() *int64 {
	return s.ParentId
}

func (s *ListAllEndEntityInstanceRequest) GetRecursiveChildren() *int32 {
	return s.RecursiveChildren
}

func (s *ListAllEndEntityInstanceRequest) GetShowSize() *int32 {
	return s.ShowSize
}

func (s *ListAllEndEntityInstanceRequest) SetCurrentPage(v int32) *ListAllEndEntityInstanceRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListAllEndEntityInstanceRequest) SetMaxResults(v int32) *ListAllEndEntityInstanceRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAllEndEntityInstanceRequest) SetNextToken(v string) *ListAllEndEntityInstanceRequest {
	s.NextToken = &v
	return s
}

func (s *ListAllEndEntityInstanceRequest) SetParentId(v int64) *ListAllEndEntityInstanceRequest {
	s.ParentId = &v
	return s
}

func (s *ListAllEndEntityInstanceRequest) SetRecursiveChildren(v int32) *ListAllEndEntityInstanceRequest {
	s.RecursiveChildren = &v
	return s
}

func (s *ListAllEndEntityInstanceRequest) SetShowSize(v int32) *ListAllEndEntityInstanceRequest {
	s.ShowSize = &v
	return s
}

func (s *ListAllEndEntityInstanceRequest) Validate() error {
	return dara.Validate(s)
}
