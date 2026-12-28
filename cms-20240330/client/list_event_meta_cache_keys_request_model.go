// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventMetaCacheKeysRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFieldType(v string) *ListEventMetaCacheKeysRequest
	GetFieldType() *string
	SetKeyword(v string) *ListEventMetaCacheKeysRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListEventMetaCacheKeysRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListEventMetaCacheKeysRequest
	GetNextToken() *string
	SetWorkspace(v string) *ListEventMetaCacheKeysRequest
	GetWorkspace() *string
}

type ListEventMetaCacheKeysRequest struct {
	// The type of the event metadata field to query. Valid values: `label` (label, default), `annotation` (annotation), and `resource.tag` (resource tag).
	//
	// example:
	//
	// label
	FieldType *string `json:"fieldType,omitempty" xml:"fieldType,omitempty"`
	// The keyword used for fuzzy matching of key names. If omitted, key names that meet other filter conditions are returned.
	//
	// example:
	//
	// _cms_rule
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The maximum number of key names to return per page. Valid values: 1 to 200. Default value: 100. If a value greater than 200 is specified, it is treated as 200.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor. Omit this parameter for the first query. To query the next page, keep the filter conditions consistent and pass the nextToken value from the previous response exactly as it was returned.
	//
	// example:
	//
	// eyJ0eXBlIjoiZ3JvdXBieSIsImN1cnNvciI6Il9jbXNfcnVsZV9uYW1lIn0
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The ID of the workspace to query. If omitted, the query spans across workspaces within the current query scope.
	//
	// example:
	//
	// default-cms-cn-hangzhou-278432
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListEventMetaCacheKeysRequest) String() string {
	return dara.Prettify(s)
}

func (s ListEventMetaCacheKeysRequest) GoString() string {
	return s.String()
}

func (s *ListEventMetaCacheKeysRequest) GetFieldType() *string {
	return s.FieldType
}

func (s *ListEventMetaCacheKeysRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListEventMetaCacheKeysRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEventMetaCacheKeysRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEventMetaCacheKeysRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListEventMetaCacheKeysRequest) SetFieldType(v string) *ListEventMetaCacheKeysRequest {
	s.FieldType = &v
	return s
}

func (s *ListEventMetaCacheKeysRequest) SetKeyword(v string) *ListEventMetaCacheKeysRequest {
	s.Keyword = &v
	return s
}

func (s *ListEventMetaCacheKeysRequest) SetMaxResults(v int32) *ListEventMetaCacheKeysRequest {
	s.MaxResults = &v
	return s
}

func (s *ListEventMetaCacheKeysRequest) SetNextToken(v string) *ListEventMetaCacheKeysRequest {
	s.NextToken = &v
	return s
}

func (s *ListEventMetaCacheKeysRequest) SetWorkspace(v string) *ListEventMetaCacheKeysRequest {
	s.Workspace = &v
	return s
}

func (s *ListEventMetaCacheKeysRequest) Validate() error {
	return dara.Validate(s)
}
