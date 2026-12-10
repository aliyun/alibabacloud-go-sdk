// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTransformersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDirection(v string) *ListTransformersRequest
	GetDirection() *string
	SetEnable(v bool) *ListTransformersRequest
	GetEnable() *bool
	SetMaxResults(v int32) *ListTransformersRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListTransformersRequest
	GetNextToken() *string
	SetOrderBy(v string) *ListTransformersRequest
	GetOrderBy() *string
	SetTransformerId(v string) *ListTransformersRequest
	GetTransformerId() *string
	SetTransformerName(v string) *ListTransformersRequest
	GetTransformerName() *string
	SetWorkspace(v string) *ListTransformersRequest
	GetWorkspace() *string
}

type ListTransformersRequest struct {
	// The sort order of the returned versions. Valid values:
	//
	// asc: Ascending order.
	//
	// desc: Descending order.
	//
	// example:
	//
	// asc
	Direction *string `json:"direction,omitempty" xml:"direction,omitempty"`
	// Specifies whether the event transformer is enabled.
	//
	// example:
	//
	// false
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The maximum number of results per page.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// xxxxxxxxxx
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The field by which to sort the results.
	//
	// example:
	//
	// id
	OrderBy *string `json:"orderBy,omitempty" xml:"orderBy,omitempty"`
	// The ID of the event transformer.
	//
	// example:
	//
	// 1123123123123
	TransformerId *string `json:"transformerId,omitempty" xml:"transformerId,omitempty"`
	// The name of the event transformer.
	//
	// example:
	//
	// Test event transformer
	TransformerName *string `json:"transformerName,omitempty" xml:"transformerName,omitempty"`
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListTransformersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTransformersRequest) GoString() string {
	return s.String()
}

func (s *ListTransformersRequest) GetDirection() *string {
	return s.Direction
}

func (s *ListTransformersRequest) GetEnable() *bool {
	return s.Enable
}

func (s *ListTransformersRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTransformersRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTransformersRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListTransformersRequest) GetTransformerId() *string {
	return s.TransformerId
}

func (s *ListTransformersRequest) GetTransformerName() *string {
	return s.TransformerName
}

func (s *ListTransformersRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListTransformersRequest) SetDirection(v string) *ListTransformersRequest {
	s.Direction = &v
	return s
}

func (s *ListTransformersRequest) SetEnable(v bool) *ListTransformersRequest {
	s.Enable = &v
	return s
}

func (s *ListTransformersRequest) SetMaxResults(v int32) *ListTransformersRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTransformersRequest) SetNextToken(v string) *ListTransformersRequest {
	s.NextToken = &v
	return s
}

func (s *ListTransformersRequest) SetOrderBy(v string) *ListTransformersRequest {
	s.OrderBy = &v
	return s
}

func (s *ListTransformersRequest) SetTransformerId(v string) *ListTransformersRequest {
	s.TransformerId = &v
	return s
}

func (s *ListTransformersRequest) SetTransformerName(v string) *ListTransformersRequest {
	s.TransformerName = &v
	return s
}

func (s *ListTransformersRequest) SetWorkspace(v string) *ListTransformersRequest {
	s.Workspace = &v
	return s
}

func (s *ListTransformersRequest) Validate() error {
	return dara.Validate(s)
}
