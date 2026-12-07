// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentFileEntriesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDirectory(v string) *ListAgentFileEntriesRequest
	GetDirectory() *string
	SetKeyword(v string) *ListAgentFileEntriesRequest
	GetKeyword() *string
	SetKind(v string) *ListAgentFileEntriesRequest
	GetKind() *string
	SetMaxResults(v int32) *ListAgentFileEntriesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAgentFileEntriesRequest
	GetNextToken() *string
	SetServiceEndpointId(v string) *ListAgentFileEntriesRequest
	GetServiceEndpointId() *string
	SetSkip(v int32) *ListAgentFileEntriesRequest
	GetSkip() *int32
}

type ListAgentFileEntriesRequest struct {
	// The path of the parent directory in the selected file space. The root directory is /, and subdirectories end with /. If omitted, items are listed from the root directory.
	//
	// example:
	//
	// /data/
	Directory *string `json:"directory,omitempty" xml:"directory,omitempty"`
	// Filters the current directory by item name. If omitted, all direct children are listed.
	//
	// example:
	//
	// notes
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The item type. Valid values:
	//
	// - FILE: File.
	//
	// - DIRECTORY: Directory.
	//
	// If omitted, both files and directories are listed.
	//
	// example:
	//
	// FILE
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The maximum number of items to return in a single request. If omitted or set to 0, the value defaults to 20. If the value exceeds 100, it is capped at 100. Negative values are invalid.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Omit this parameter for the first request. For subsequent requests, pass the token exactly as returned. The directory, keyword, and type must remain consistent.
	//
	// example:
	//
	// page-token-02
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If specified, the file space of the endpoint is selected. The pagination token applies only to the original space.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
	// The number of matched items to skip. Default value: 0. If a token is specified, items are skipped starting from the position of the token.
	//
	// example:
	//
	// 20
	Skip *int32 `json:"skip,omitempty" xml:"skip,omitempty"`
}

func (s ListAgentFileEntriesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAgentFileEntriesRequest) GoString() string {
	return s.String()
}

func (s *ListAgentFileEntriesRequest) GetDirectory() *string {
	return s.Directory
}

func (s *ListAgentFileEntriesRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListAgentFileEntriesRequest) GetKind() *string {
	return s.Kind
}

func (s *ListAgentFileEntriesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAgentFileEntriesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAgentFileEntriesRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *ListAgentFileEntriesRequest) GetSkip() *int32 {
	return s.Skip
}

func (s *ListAgentFileEntriesRequest) SetDirectory(v string) *ListAgentFileEntriesRequest {
	s.Directory = &v
	return s
}

func (s *ListAgentFileEntriesRequest) SetKeyword(v string) *ListAgentFileEntriesRequest {
	s.Keyword = &v
	return s
}

func (s *ListAgentFileEntriesRequest) SetKind(v string) *ListAgentFileEntriesRequest {
	s.Kind = &v
	return s
}

func (s *ListAgentFileEntriesRequest) SetMaxResults(v int32) *ListAgentFileEntriesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAgentFileEntriesRequest) SetNextToken(v string) *ListAgentFileEntriesRequest {
	s.NextToken = &v
	return s
}

func (s *ListAgentFileEntriesRequest) SetServiceEndpointId(v string) *ListAgentFileEntriesRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *ListAgentFileEntriesRequest) SetSkip(v int32) *ListAgentFileEntriesRequest {
	s.Skip = &v
	return s
}

func (s *ListAgentFileEntriesRequest) Validate() error {
	return dara.Validate(s)
}
