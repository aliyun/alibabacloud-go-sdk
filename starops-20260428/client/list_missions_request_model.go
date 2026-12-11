// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMissionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDigitalEmployeeName(v string) *ListMissionsRequest
	GetDigitalEmployeeName() *string
	SetMaxResults(v int32) *ListMissionsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListMissionsRequest
	GetNextToken() *string
}

type ListMissionsRequest struct {
	// Filters the results by the exact name of the associated digital employee.
	//
	// example:
	//
	// ops-bot
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The maximum number of records to return per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor token. Pass the nextToken returned from the previous query to retrieve the next page of results.
	//
	// example:
	//
	// eyJpZCI6MTAwfQ
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListMissionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMissionsRequest) GoString() string {
	return s.String()
}

func (s *ListMissionsRequest) GetDigitalEmployeeName() *string {
	return s.DigitalEmployeeName
}

func (s *ListMissionsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMissionsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMissionsRequest) SetDigitalEmployeeName(v string) *ListMissionsRequest {
	s.DigitalEmployeeName = &v
	return s
}

func (s *ListMissionsRequest) SetMaxResults(v int32) *ListMissionsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListMissionsRequest) SetNextToken(v string) *ListMissionsRequest {
	s.NextToken = &v
	return s
}

func (s *ListMissionsRequest) Validate() error {
	return dara.Validate(s)
}
