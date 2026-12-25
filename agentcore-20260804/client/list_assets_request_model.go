// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileNamePrefix(v string) *ListAssetsRequest
	GetFileNamePrefix() *string
	SetMaxResults(v int32) *ListAssetsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAssetsRequest
	GetNextToken() *string
	SetStatus(v string) *ListAssetsRequest
	GetStatus() *string
}

type ListAssetsRequest struct {
	// Filters assets by the original file name prefix. The prefix can be up to 255 characters in length. If this parameter is omitted or left empty, no filtering is applied.
	//
	// example:
	//
	// guide
	FileNamePrefix *string `json:"fileNamePrefix,omitempty" xml:"fileNamePrefix,omitempty"`
	// The maximum number of assets to return per page. Maximum value: 100. If this parameter is omitted or set to 0, the default value 20 is used.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The opaque pagination token returned in the previous response. This is a composite cursor based on the upload time and asset ID, and is bound to the resource scope and filter conditions. Do not pass this parameter for the first request. If you change the resource or filter conditions, start from the first page. Do not parse or modify the token. If a legacy or cross-scope token is used, an InvalidParameter error is returned. In this case, clear the token and query again. Overwriting an upload changes the sorting position, and pagination does not guarantee cross-page snapshots.
	//
	// example:
	//
	// opaque-next-token
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Filters assets by their current processing status. If this parameter is omitted, no filtering is applied. Deleted assets are not included in the list. If this parameter is set to DELETED, an empty list is returned.
	//
	// example:
	//
	// COMPLETED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListAssetsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAssetsRequest) GoString() string {
	return s.String()
}

func (s *ListAssetsRequest) GetFileNamePrefix() *string {
	return s.FileNamePrefix
}

func (s *ListAssetsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAssetsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAssetsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListAssetsRequest) SetFileNamePrefix(v string) *ListAssetsRequest {
	s.FileNamePrefix = &v
	return s
}

func (s *ListAssetsRequest) SetMaxResults(v int32) *ListAssetsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAssetsRequest) SetNextToken(v string) *ListAssetsRequest {
	s.NextToken = &v
	return s
}

func (s *ListAssetsRequest) SetStatus(v string) *ListAssetsRequest {
	s.Status = &v
	return s
}

func (s *ListAssetsRequest) Validate() error {
	return dara.Validate(s)
}
