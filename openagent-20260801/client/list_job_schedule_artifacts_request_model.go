// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListJobScheduleArtifactsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileTypes(v string) *ListJobScheduleArtifactsRequest
	GetFileTypes() *string
	SetKeyword(v string) *ListJobScheduleArtifactsRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListJobScheduleArtifactsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListJobScheduleArtifactsRequest
	GetNextToken() *string
}

type ListJobScheduleArtifactsRequest struct {
	// Filters artifacts by file type. Separate multiple types with commas to form a union. Valid values: image (images), document (documents), spreadsheet (spreadsheets), ppt (presentations), html (web pages), code (code files), and other (others). If this parameter is not specified or is empty, no filtering by type is applied.
	//
	// example:
	//
	// document,spreadsheet
	FileTypes *string `json:"fileTypes,omitempty" xml:"fileTypes,omitempty"`
	// Filters artifacts by a literal substring of the actual file name. The path and source name are not matched. The maximum length is 1,024 characters. If this parameter is not specified or is an empty string, no filtering by file name is applied.
	//
	// example:
	//
	// report
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The maximum number of records to return per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor. The maximum length is 2,048 characters. Do not specify this parameter for the first query. For subsequent queries, keep the filter conditions unchanged and pass the non-empty nextToken returned in the previous response as is.
	//
	// example:
	//
	// eyJ2IjoyLCJpZCI6MTIzNDV9
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListJobScheduleArtifactsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListJobScheduleArtifactsRequest) GoString() string {
	return s.String()
}

func (s *ListJobScheduleArtifactsRequest) GetFileTypes() *string {
	return s.FileTypes
}

func (s *ListJobScheduleArtifactsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListJobScheduleArtifactsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListJobScheduleArtifactsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListJobScheduleArtifactsRequest) SetFileTypes(v string) *ListJobScheduleArtifactsRequest {
	s.FileTypes = &v
	return s
}

func (s *ListJobScheduleArtifactsRequest) SetKeyword(v string) *ListJobScheduleArtifactsRequest {
	s.Keyword = &v
	return s
}

func (s *ListJobScheduleArtifactsRequest) SetMaxResults(v int32) *ListJobScheduleArtifactsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListJobScheduleArtifactsRequest) SetNextToken(v string) *ListJobScheduleArtifactsRequest {
	s.NextToken = &v
	return s
}

func (s *ListJobScheduleArtifactsRequest) Validate() error {
	return dara.Validate(s)
}
