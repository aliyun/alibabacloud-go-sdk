// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSatellitesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListSatellitesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListSatellitesRequest
	GetNextToken() *string
}

type ListSatellitesRequest struct {
	// The maximum number of entries to return on a single page. Valid values: 1 to 500. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Leave this parameter empty for the first request. To retrieve the next page, specify the nextToken value returned in the previous response.
	//
	// example:
	//
	// example-next-token
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListSatellitesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSatellitesRequest) GoString() string {
	return s.String()
}

func (s *ListSatellitesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSatellitesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSatellitesRequest) SetMaxResults(v int32) *ListSatellitesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListSatellitesRequest) SetNextToken(v string) *ListSatellitesRequest {
	s.NextToken = &v
	return s
}

func (s *ListSatellitesRequest) Validate() error {
	return dara.Validate(s)
}
