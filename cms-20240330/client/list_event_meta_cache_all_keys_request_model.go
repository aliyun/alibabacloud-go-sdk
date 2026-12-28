// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventMetaCacheAllKeysRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKeyword(v string) *ListEventMetaCacheAllKeysRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListEventMetaCacheAllKeysRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListEventMetaCacheAllKeysRequest
	GetNextToken() *string
	SetWorkspace(v string) *ListEventMetaCacheAllKeysRequest
	GetWorkspace() *string
}

type ListEventMetaCacheAllKeysRequest struct {
	// The keyword used to filter cache keys by name. You can specify a partial key name.
	//
	// example:
	//
	// _cms_rule
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The maximum number of cache keys to return for each type. Default value: 100. If you specify a value greater than 200, the value is treated as 200.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. This operation ignores the specified token. You can omit this parameter when you call the operation.
	//
	// example:
	//
	// 10
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The workspace identity. If specified, cache keys are filtered exactly by this identity. If omitted, a conditional query is performed based on other conditions.
	//
	// example:
	//
	// default-cms-cn-hangzhou-278432
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListEventMetaCacheAllKeysRequest) String() string {
	return dara.Prettify(s)
}

func (s ListEventMetaCacheAllKeysRequest) GoString() string {
	return s.String()
}

func (s *ListEventMetaCacheAllKeysRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListEventMetaCacheAllKeysRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEventMetaCacheAllKeysRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEventMetaCacheAllKeysRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListEventMetaCacheAllKeysRequest) SetKeyword(v string) *ListEventMetaCacheAllKeysRequest {
	s.Keyword = &v
	return s
}

func (s *ListEventMetaCacheAllKeysRequest) SetMaxResults(v int32) *ListEventMetaCacheAllKeysRequest {
	s.MaxResults = &v
	return s
}

func (s *ListEventMetaCacheAllKeysRequest) SetNextToken(v string) *ListEventMetaCacheAllKeysRequest {
	s.NextToken = &v
	return s
}

func (s *ListEventMetaCacheAllKeysRequest) SetWorkspace(v string) *ListEventMetaCacheAllKeysRequest {
	s.Workspace = &v
	return s
}

func (s *ListEventMetaCacheAllKeysRequest) Validate() error {
	return dara.Validate(s)
}
