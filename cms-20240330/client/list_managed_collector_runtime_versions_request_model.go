// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListManagedCollectorRuntimeVersionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListManagedCollectorRuntimeVersionsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListManagedCollectorRuntimeVersionsRequest
	GetNextToken() *string
}

type ListManagedCollectorRuntimeVersionsRequest struct {
	// The maximum number of versions to return on the current page. Default value: 20. If you set this parameter to 0, the default value is used. If you set this parameter to a value greater than 100, a maximum of 100 versions are returned.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token returned from the previous page. Do not specify this parameter for the first query.
	//
	// example:
	//
	// MDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDowLjE2NS4w
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListManagedCollectorRuntimeVersionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorRuntimeVersionsRequest) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorRuntimeVersionsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListManagedCollectorRuntimeVersionsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListManagedCollectorRuntimeVersionsRequest) SetMaxResults(v int32) *ListManagedCollectorRuntimeVersionsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListManagedCollectorRuntimeVersionsRequest) SetNextToken(v string) *ListManagedCollectorRuntimeVersionsRequest {
	s.NextToken = &v
	return s
}

func (s *ListManagedCollectorRuntimeVersionsRequest) Validate() error {
	return dara.Validate(s)
}
