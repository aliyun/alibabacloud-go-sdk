// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspaceFilesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v string) *ListWorkspaceFilesRequest
	GetMaxResults() *string
	SetNextToken(v string) *ListWorkspaceFilesRequest
	GetNextToken() *string
	SetPrefix(v string) *ListWorkspaceFilesRequest
	GetPrefix() *string
	SetType(v string) *ListWorkspaceFilesRequest
	GetType() *string
}

type ListWorkspaceFilesRequest struct {
	// The maximum number of entries to return on a single page. Valid values: a positive integer. Default value: 20. Maximum value: 100.
	//
	// example:
	//
	// 20
	MaxResults *string `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor. Do not specify this parameter for the first query. For subsequent queries, pass the nextToken value returned in the response of the previous page.
	//
	// example:
	//
	// eyJjdXJzb3IiOiJleGFtcGxlIn0=
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Filters files by the relative path prefix in the workspace. If you do not specify this parameter, files in all paths are returned.
	//
	// example:
	//
	// output/
	Prefix *string `json:"prefix,omitempty" xml:"prefix,omitempty"`
	// Filters files by category. Valid values: source (uploaded input files) and artifact (generated artifact files). If you do not specify this parameter, all files are returned.
	//
	// example:
	//
	// artifact
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListWorkspaceFilesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceFilesRequest) GoString() string {
	return s.String()
}

func (s *ListWorkspaceFilesRequest) GetMaxResults() *string {
	return s.MaxResults
}

func (s *ListWorkspaceFilesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListWorkspaceFilesRequest) GetPrefix() *string {
	return s.Prefix
}

func (s *ListWorkspaceFilesRequest) GetType() *string {
	return s.Type
}

func (s *ListWorkspaceFilesRequest) SetMaxResults(v string) *ListWorkspaceFilesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListWorkspaceFilesRequest) SetNextToken(v string) *ListWorkspaceFilesRequest {
	s.NextToken = &v
	return s
}

func (s *ListWorkspaceFilesRequest) SetPrefix(v string) *ListWorkspaceFilesRequest {
	s.Prefix = &v
	return s
}

func (s *ListWorkspaceFilesRequest) SetType(v string) *ListWorkspaceFilesRequest {
	s.Type = &v
	return s
}

func (s *ListWorkspaceFilesRequest) Validate() error {
	return dara.Validate(s)
}
