// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListKnowledgeFilesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDirectoryPath(v string) *ListKnowledgeFilesRequest
	GetDirectoryPath() *string
	SetKeyword(v string) *ListKnowledgeFilesRequest
	GetKeyword() *string
	SetKnowledgeBaseId(v string) *ListKnowledgeFilesRequest
	GetKnowledgeBaseId() *string
	SetMaxResults(v int32) *ListKnowledgeFilesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListKnowledgeFilesRequest
	GetNextToken() *string
	SetWorkspaceId(v string) *ListKnowledgeFilesRequest
	GetWorkspaceId() *string
}

type ListKnowledgeFilesRequest struct {
	// 目录路径
	//
	// example:
	//
	// regression/login
	DirectoryPath *string `json:"DirectoryPath,omitempty" xml:"DirectoryPath,omitempty"`
	// 关键词
	//
	// example:
	//
	// 登录
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// 领域返回的不透明标识
	//
	// This parameter is required.
	//
	// example:
	//
	// bb8ffd40-5fad-5833-872b-13cd89778b3e
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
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

func (s ListKnowledgeFilesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeFilesRequest) GoString() string {
	return s.String()
}

func (s *ListKnowledgeFilesRequest) GetDirectoryPath() *string {
	return s.DirectoryPath
}

func (s *ListKnowledgeFilesRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListKnowledgeFilesRequest) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *ListKnowledgeFilesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListKnowledgeFilesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListKnowledgeFilesRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListKnowledgeFilesRequest) SetDirectoryPath(v string) *ListKnowledgeFilesRequest {
	s.DirectoryPath = &v
	return s
}

func (s *ListKnowledgeFilesRequest) SetKeyword(v string) *ListKnowledgeFilesRequest {
	s.Keyword = &v
	return s
}

func (s *ListKnowledgeFilesRequest) SetKnowledgeBaseId(v string) *ListKnowledgeFilesRequest {
	s.KnowledgeBaseId = &v
	return s
}

func (s *ListKnowledgeFilesRequest) SetMaxResults(v int32) *ListKnowledgeFilesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListKnowledgeFilesRequest) SetNextToken(v string) *ListKnowledgeFilesRequest {
	s.NextToken = &v
	return s
}

func (s *ListKnowledgeFilesRequest) SetWorkspaceId(v string) *ListKnowledgeFilesRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListKnowledgeFilesRequest) Validate() error {
	return dara.Validate(s)
}
