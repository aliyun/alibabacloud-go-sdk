// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTagValuesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v string) *ListTagValuesRequest
	GetCategory() *string
	SetKey(v string) *ListTagValuesRequest
	GetKey() *string
	SetMaxResults(v int32) *ListTagValuesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListTagValuesRequest
	GetNextToken() *string
	SetResourceType(v string) *ListTagValuesRequest
	GetResourceType() *string
}

type ListTagValuesRequest struct {
	// The tag category used for filtering. Valid values:
	//
	// - all: All tags.
	//
	// - custom: Custom tags.
	//
	// - system: System tags.
	//
	// Default value: all.
	//
	// example:
	//
	// custom
	Category *string `json:"category,omitempty" xml:"category,omitempty"`
	// The tag key for which to list values.
	//
	// This parameter is required.
	//
	// example:
	//
	// env
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The maximum number of tag values to return per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. This parameter is optional for the first query. To query the next page, pass the nextToken value from the previous response as is, and keep the resourceType, key, and category parameters unchanged.
	//
	// example:
	//
	// cGFnaW5hdGlvbi10b2tlbi1mb3JtYXQtZXhhbXBsZS1vbmx5
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The resource type for which to query tag values, such as Workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// Workspace
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
}

func (s ListTagValuesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTagValuesRequest) GoString() string {
	return s.String()
}

func (s *ListTagValuesRequest) GetCategory() *string {
	return s.Category
}

func (s *ListTagValuesRequest) GetKey() *string {
	return s.Key
}

func (s *ListTagValuesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTagValuesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTagValuesRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *ListTagValuesRequest) SetCategory(v string) *ListTagValuesRequest {
	s.Category = &v
	return s
}

func (s *ListTagValuesRequest) SetKey(v string) *ListTagValuesRequest {
	s.Key = &v
	return s
}

func (s *ListTagValuesRequest) SetMaxResults(v int32) *ListTagValuesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTagValuesRequest) SetNextToken(v string) *ListTagValuesRequest {
	s.NextToken = &v
	return s
}

func (s *ListTagValuesRequest) SetResourceType(v string) *ListTagValuesRequest {
	s.ResourceType = &v
	return s
}

func (s *ListTagValuesRequest) Validate() error {
	return dara.Validate(s)
}
