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
	// The prefix of the original file name used for filtering. The maximum length is 255 characters. If this parameter is omitted or an empty string is provided, no filtering is applied.
	//
	// example:
	//
	// guide
	FileNamePrefix *string `json:"fileNamePrefix,omitempty" xml:"fileNamePrefix,omitempty"`
	// The maximum number of assets to return per page. The maximum value is 100. If this parameter is omitted or set to 0, the default value 20 is used.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The opaque nextToken returned in the previous response. It is a composite cursor based on the upload time and assetId, and is bound to the resource scope and filter conditions. Do not pass this parameter for the first request. If you change the resource or filter conditions, start from the first page. Do not parse or modify the token. If a legacy or cross-scope token is used, an InvalidParameter error is returned. In this case, clear the token and query again. Overwriting an upload changes its sorting position, and pagination does not guarantee cross-page snapshots.
	//
	// example:
	//
	// opaque-next-token
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The current processing status used to filter assets. If this parameter is omitted, no filtering is applied. Deleted assets are not included in the list. If the status is set to DELETED, an empty list is returned.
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
