// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSatelliteMachinesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListSatelliteMachinesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListSatelliteMachinesRequest
	GetNextToken() *string
}

type ListSatelliteMachinesRequest struct {
	// The maximum number of entries to return on a single page. Valid values: 1 to 500. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Leave this parameter empty for the first request. To retrieve the next page, set this parameter to the nextToken value returned in the previous response.
	//
	// example:
	//
	// example-next-token
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListSatelliteMachinesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteMachinesRequest) GoString() string {
	return s.String()
}

func (s *ListSatelliteMachinesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSatelliteMachinesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSatelliteMachinesRequest) SetMaxResults(v int32) *ListSatelliteMachinesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListSatelliteMachinesRequest) SetNextToken(v string) *ListSatelliteMachinesRequest {
	s.NextToken = &v
	return s
}

func (s *ListSatelliteMachinesRequest) Validate() error {
	return dara.Validate(s)
}
