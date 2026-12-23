// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLoopieThreadDataRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int64) *GetLoopieThreadDataRequest
	GetMaxResults() *int64
	SetNextToken(v string) *GetLoopieThreadDataRequest
	GetNextToken() *string
}

type GetLoopieThreadDataRequest struct {
	// The maximum number of records to return per page.
	//
	// example:
	//
	// 20
	MaxResults *int64 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Omit this parameter in the first query. For subsequent queries, set this parameter to the nextToken value returned in the previous response for the same session.
	//
	// example:
	//
	// token-example-001
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s GetLoopieThreadDataRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLoopieThreadDataRequest) GoString() string {
	return s.String()
}

func (s *GetLoopieThreadDataRequest) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *GetLoopieThreadDataRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *GetLoopieThreadDataRequest) SetMaxResults(v int64) *GetLoopieThreadDataRequest {
	s.MaxResults = &v
	return s
}

func (s *GetLoopieThreadDataRequest) SetNextToken(v string) *GetLoopieThreadDataRequest {
	s.NextToken = &v
	return s
}

func (s *GetLoopieThreadDataRequest) Validate() error {
	return dara.Validate(s)
}
