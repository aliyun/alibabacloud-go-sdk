// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListKnowledgeBasesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKeyword(v string) *ListKnowledgeBasesRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListKnowledgeBasesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListKnowledgeBasesRequest
	GetNextToken() *string
	SetWorkspaceId(v string) *ListKnowledgeBasesRequest
	GetWorkspaceId() *string
}

type ListKnowledgeBasesRequest struct {
	// 关键词
	//
	// example:
	//
	// 登录
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// 每页条数
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 服务端生成的分页游标
	//
	// example:
	//
	// eyJwYWdlIjoyfQ
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// UUID 标识
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListKnowledgeBasesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesRequest) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListKnowledgeBasesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListKnowledgeBasesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListKnowledgeBasesRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListKnowledgeBasesRequest) SetKeyword(v string) *ListKnowledgeBasesRequest {
	s.Keyword = &v
	return s
}

func (s *ListKnowledgeBasesRequest) SetMaxResults(v int32) *ListKnowledgeBasesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListKnowledgeBasesRequest) SetNextToken(v string) *ListKnowledgeBasesRequest {
	s.NextToken = &v
	return s
}

func (s *ListKnowledgeBasesRequest) SetWorkspaceId(v string) *ListKnowledgeBasesRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListKnowledgeBasesRequest) Validate() error {
	return dara.Validate(s)
}
