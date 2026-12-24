// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventMetaCacheValuesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFieldType(v string) *ListEventMetaCacheValuesRequest
	GetFieldType() *string
	SetKey(v string) *ListEventMetaCacheValuesRequest
	GetKey() *string
	SetKeyword(v string) *ListEventMetaCacheValuesRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListEventMetaCacheValuesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListEventMetaCacheValuesRequest
	GetNextToken() *string
	SetWorkspace(v string) *ListEventMetaCacheValuesRequest
	GetWorkspace() *string
}

type ListEventMetaCacheValuesRequest struct {
	// The metadata field type to query. Valid values: `label`, `annotation`, and `resource.tag`. Default value: `label`.
	//
	// example:
	//
	// label
	FieldType *string `json:"fieldType,omitempty" xml:"fieldType,omitempty"`
	// The metadata key name for which to query the value list.
	//
	// example:
	//
	// _cms_rule_id
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The keyword used for fuzzy matching of metadata values.
	//
	// example:
	//
	// rule-abc
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The maximum number of entries to return for a single request. Valid values: 1 to 200. Default value: 100.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor. Do not specify this parameter for the first request. To query subsequent pages, specify the nextToken value returned in the previous response.
	//
	// example:
	//
	// eyJ0eXBlIjoiZ3JvdXBieSIsImN1cnNvciI6InJ1bGUteHl6LTQ1NiJ9
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The workspace ID. If this parameter is not specified, the query is performed across workspaces.
	//
	// example:
	//
	// default-cms-cn-hangzhou-278432
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListEventMetaCacheValuesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListEventMetaCacheValuesRequest) GoString() string {
	return s.String()
}

func (s *ListEventMetaCacheValuesRequest) GetFieldType() *string {
	return s.FieldType
}

func (s *ListEventMetaCacheValuesRequest) GetKey() *string {
	return s.Key
}

func (s *ListEventMetaCacheValuesRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListEventMetaCacheValuesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEventMetaCacheValuesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEventMetaCacheValuesRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListEventMetaCacheValuesRequest) SetFieldType(v string) *ListEventMetaCacheValuesRequest {
	s.FieldType = &v
	return s
}

func (s *ListEventMetaCacheValuesRequest) SetKey(v string) *ListEventMetaCacheValuesRequest {
	s.Key = &v
	return s
}

func (s *ListEventMetaCacheValuesRequest) SetKeyword(v string) *ListEventMetaCacheValuesRequest {
	s.Keyword = &v
	return s
}

func (s *ListEventMetaCacheValuesRequest) SetMaxResults(v int32) *ListEventMetaCacheValuesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListEventMetaCacheValuesRequest) SetNextToken(v string) *ListEventMetaCacheValuesRequest {
	s.NextToken = &v
	return s
}

func (s *ListEventMetaCacheValuesRequest) SetWorkspace(v string) *ListEventMetaCacheValuesRequest {
	s.Workspace = &v
	return s
}

func (s *ListEventMetaCacheValuesRequest) Validate() error {
	return dara.Validate(s)
}
