// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMcpsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomTag(v string) *ListMcpsRequest
	GetCustomTag() *string
	SetIncludeVirtualConfig(v bool) *ListMcpsRequest
	GetIncludeVirtualConfig() *bool
	SetMaxResults(v int32) *ListMcpsRequest
	GetMaxResults() *int32
	SetName(v string) *ListMcpsRequest
	GetName() *string
	SetNextToken(v string) *ListMcpsRequest
	GetNextToken() *string
	SetOfficialTag(v string) *ListMcpsRequest
	GetOfficialTag() *string
	SetSearchType(v string) *ListMcpsRequest
	GetSearchType() *string
	SetType(v string) *ListMcpsRequest
	GetType() *string
	SetUsageActive(v bool) *ListMcpsRequest
	GetUsageActive() *bool
}

type ListMcpsRequest struct {
	// Filters the results by custom tag. The value must exactly match the tag.
	//
	// example:
	//
	// Knowledge base
	CustomTag *string `json:"customTag,omitempty" xml:"customTag,omitempty"`
	// Specifies whether to return the full configuration of the virtual MCP. Default value: false. If this parameter is set to false, only the revision number, status, source, and number of tools are returned. To obtain the full configuration, call GetMcp or explicitly set this parameter to true.
	//
	// example:
	//
	// false
	IncludeVirtualConfig *bool `json:"includeVirtualConfig,omitempty" xml:"includeVirtualConfig,omitempty"`
	// The maximum number of entries to return per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The MCP service name or service ID. This parameter is used in conjunction with SearchType.
	//
	// example:
	//
	// my-mcp-server
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The pagination token for the next page.
	//
	// example:
	//
	// next-page-token
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Filters the results by official usage tag.
	//
	// example:
	//
	// KNOWLEDGE_BASE
	OfficialTag *string `json:"officialTag,omitempty" xml:"officialTag,omitempty"`
	// The name matching mode. This parameter takes effect only when Name is specified. Valid values: accurate (exact match) and blur (fuzzy match). Default value: blur.
	//
	// example:
	//
	// blur
	SearchType *string `json:"searchType,omitempty" xml:"searchType,omitempty"`
	// Filters the results by MCP type. If this parameter is not specified, all types are returned.
	//
	// example:
	//
	// VIRTUAL
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// Specifies whether the service is still subject to the official template usage constraints.
	UsageActive *bool `json:"usageActive,omitempty" xml:"usageActive,omitempty"`
}

func (s ListMcpsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsRequest) GoString() string {
	return s.String()
}

func (s *ListMcpsRequest) GetCustomTag() *string {
	return s.CustomTag
}

func (s *ListMcpsRequest) GetIncludeVirtualConfig() *bool {
	return s.IncludeVirtualConfig
}

func (s *ListMcpsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMcpsRequest) GetName() *string {
	return s.Name
}

func (s *ListMcpsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMcpsRequest) GetOfficialTag() *string {
	return s.OfficialTag
}

func (s *ListMcpsRequest) GetSearchType() *string {
	return s.SearchType
}

func (s *ListMcpsRequest) GetType() *string {
	return s.Type
}

func (s *ListMcpsRequest) GetUsageActive() *bool {
	return s.UsageActive
}

func (s *ListMcpsRequest) SetCustomTag(v string) *ListMcpsRequest {
	s.CustomTag = &v
	return s
}

func (s *ListMcpsRequest) SetIncludeVirtualConfig(v bool) *ListMcpsRequest {
	s.IncludeVirtualConfig = &v
	return s
}

func (s *ListMcpsRequest) SetMaxResults(v int32) *ListMcpsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListMcpsRequest) SetName(v string) *ListMcpsRequest {
	s.Name = &v
	return s
}

func (s *ListMcpsRequest) SetNextToken(v string) *ListMcpsRequest {
	s.NextToken = &v
	return s
}

func (s *ListMcpsRequest) SetOfficialTag(v string) *ListMcpsRequest {
	s.OfficialTag = &v
	return s
}

func (s *ListMcpsRequest) SetSearchType(v string) *ListMcpsRequest {
	s.SearchType = &v
	return s
}

func (s *ListMcpsRequest) SetType(v string) *ListMcpsRequest {
	s.Type = &v
	return s
}

func (s *ListMcpsRequest) SetUsageActive(v bool) *ListMcpsRequest {
	s.UsageActive = &v
	return s
}

func (s *ListMcpsRequest) Validate() error {
	return dara.Validate(s)
}
