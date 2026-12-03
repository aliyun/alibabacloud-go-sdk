// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArchived(v bool) *ListSessionsRequest
	GetArchived() *bool
	SetKeyword(v string) *ListSessionsRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListSessionsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListSessionsRequest
	GetNextToken() *string
	SetWorkspaceId(v string) *ListSessionsRequest
	GetWorkspaceId() *string
}

type ListSessionsRequest struct {
	// false 列出未归档会话。true 列出归档会话。后续页沿用原筛选条件。
	//
	// example:
	//
	// true
	Archived *bool `json:"Archived,omitempty" xml:"Archived,omitempty"`
	// 按用户提供的标题关键字筛选，最多 255 个字符。
	//
	// example:
	//
	// 登录
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// 调用方希望读取的单页条数，1–100，默认为 20。
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 上一页返回的不透明游标。首页省略，翻页时原样传回。
	//
	// example:
	//
	// eyJwYWdlIjoyfQ
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// 从授权工作空间配置或 ListWorkspaces 取得的 UUID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 10508330-906a-4b02-94e8-665fe94085a1
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListSessionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSessionsRequest) GoString() string {
	return s.String()
}

func (s *ListSessionsRequest) GetArchived() *bool {
	return s.Archived
}

func (s *ListSessionsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListSessionsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSessionsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSessionsRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListSessionsRequest) SetArchived(v bool) *ListSessionsRequest {
	s.Archived = &v
	return s
}

func (s *ListSessionsRequest) SetKeyword(v string) *ListSessionsRequest {
	s.Keyword = &v
	return s
}

func (s *ListSessionsRequest) SetMaxResults(v int32) *ListSessionsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListSessionsRequest) SetNextToken(v string) *ListSessionsRequest {
	s.NextToken = &v
	return s
}

func (s *ListSessionsRequest) SetWorkspaceId(v string) *ListSessionsRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListSessionsRequest) Validate() error {
	return dara.Validate(s)
}
