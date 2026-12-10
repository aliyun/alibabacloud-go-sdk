// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListApplicationAssignmentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *ListApplicationAssignmentsRequest
	GetAppId() *string
	SetMaxResults(v int32) *ListApplicationAssignmentsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListApplicationAssignmentsRequest
	GetNextToken() *string
}

type ListApplicationAssignmentsRequest struct {
	// The application ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 472457090344041****
	AppId *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	// The maximum number of entries per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token used to retrieve the next page of results. You do not need to specify this parameter for the first call.
	//
	// example:
	//
	// caeba0bbb2be03f84eb48b699f0a****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListApplicationAssignmentsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationAssignmentsRequest) GoString() string {
	return s.String()
}

func (s *ListApplicationAssignmentsRequest) GetAppId() *string {
	return s.AppId
}

func (s *ListApplicationAssignmentsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListApplicationAssignmentsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListApplicationAssignmentsRequest) SetAppId(v string) *ListApplicationAssignmentsRequest {
	s.AppId = &v
	return s
}

func (s *ListApplicationAssignmentsRequest) SetMaxResults(v int32) *ListApplicationAssignmentsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListApplicationAssignmentsRequest) SetNextToken(v string) *ListApplicationAssignmentsRequest {
	s.NextToken = &v
	return s
}

func (s *ListApplicationAssignmentsRequest) Validate() error {
	return dara.Validate(s)
}
