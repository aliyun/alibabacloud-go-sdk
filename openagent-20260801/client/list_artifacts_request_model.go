// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListArtifactsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileTypes(v string) *ListArtifactsRequest
	GetFileTypes() *string
	SetKeyword(v string) *ListArtifactsRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListArtifactsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListArtifactsRequest
	GetNextToken() *string
}

type ListArtifactsRequest struct {
	// Filters artifact files by type. Separate multiple types with commas to form a union. Valid values: image (images), document (documents), spreadsheet (spreadsheets), ppt (presentations), html (web pages), code (code), and other (others). If this parameter is not specified or is empty, no filtering by type is applied.
	//
	// example:
	//
	// document,spreadsheet
	FileTypes *string `json:"fileTypes,omitempty" xml:"fileTypes,omitempty"`
	// Filters by a literal substring of the actual file name. Does not match paths or source names. Maximum length: 1024 characters. If this parameter is not specified or is an empty string, no filtering by file name is applied.
	//
	// example:
	//
	// report
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The maximum number of entries to return on a single page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor. Maximum length: 2048 characters. Do not specify this parameter for the first query. For subsequent queries, keep the filter conditions unchanged and pass the non-empty nextToken value returned in the previous response.
	//
	// example:
	//
	// eyJ2IjoyLCJpZCI6MTIzNDV9
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListArtifactsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListArtifactsRequest) GoString() string {
	return s.String()
}

func (s *ListArtifactsRequest) GetFileTypes() *string {
	return s.FileTypes
}

func (s *ListArtifactsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListArtifactsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListArtifactsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListArtifactsRequest) SetFileTypes(v string) *ListArtifactsRequest {
	s.FileTypes = &v
	return s
}

func (s *ListArtifactsRequest) SetKeyword(v string) *ListArtifactsRequest {
	s.Keyword = &v
	return s
}

func (s *ListArtifactsRequest) SetMaxResults(v int32) *ListArtifactsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListArtifactsRequest) SetNextToken(v string) *ListArtifactsRequest {
	s.NextToken = &v
	return s
}

func (s *ListArtifactsRequest) Validate() error {
	return dara.Validate(s)
}
