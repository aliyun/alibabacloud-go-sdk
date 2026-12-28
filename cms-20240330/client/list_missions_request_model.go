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
	// The name of the digital employee. If you specify a non-empty value, missions are filtered by exact match of the name. If you omit this parameter or specify an empty string, missions are not filtered by digital employee.
	//
	// example:
	//
	// custom-emp
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The maximum number of missions to return per page. Minimum value: 1. Maximum value: 100. Default value: 20.
	//
	// example:
	//
	// 1
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor. You can omit this parameter for the first query. To query the next page, pass the nextToken value from the previous response as is.
	//
	// example:
	//
	// pY4F9_xA2-Vw1Q6R3s0nBA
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
