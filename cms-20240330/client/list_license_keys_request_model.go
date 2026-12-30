// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLicenseKeysRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListLicenseKeysRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListLicenseKeysRequest
	GetNextToken() *string
}

type ListLicenseKeysRequest struct {
	// The maximum number of results to return per page.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The token for the next page.
	//
	// example:
	//
	// fe39a2c1b00f4a0eb7ba4f81d983165d27809294417b4b488f4f099220d31f60
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListLicenseKeysRequest) String() string {
	return dara.Prettify(s)
}

func (s ListLicenseKeysRequest) GoString() string {
	return s.String()
}

func (s *ListLicenseKeysRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListLicenseKeysRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListLicenseKeysRequest) SetMaxResults(v int32) *ListLicenseKeysRequest {
	s.MaxResults = &v
	return s
}

func (s *ListLicenseKeysRequest) SetNextToken(v string) *ListLicenseKeysRequest {
	s.NextToken = &v
	return s
}

func (s *ListLicenseKeysRequest) Validate() error {
	return dara.Validate(s)
}
