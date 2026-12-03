// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKeyword(v string) *ListTestObjectsRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListTestObjectsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListTestObjectsRequest
	GetNextToken() *string
	SetObjectType(v string) *ListTestObjectsRequest
	GetObjectType() *string
	SetRefType(v string) *ListTestObjectsRequest
	GetRefType() *string
	SetWorkspaceId(v string) *ListTestObjectsRequest
	GetWorkspaceId() *string
}

type ListTestObjectsRequest struct {
	// 关键词。
	//
	// example:
	//
	// 登录
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// 单页最多返回的记录数。
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 分页令牌。继续查询时沿用上一页返回的值，并保持筛选条件一致。
	//
	// example:
	//
	// eyJwYWdlIjoyfQ
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// 测试对象所属类型，用于区分 Web 应用、服务、智能体或技能。
	//
	// example:
	//
	// web_app
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// 测试对象引用类型。current_object 表示当前对象，agent_snapshot 表示指定版本的智能体快照。
	//
	// example:
	//
	// current_object
	RefType *string `json:"RefType,omitempty" xml:"RefType,omitempty"`
	// 工作空间 ID。使用目标工作空间的标识，可从 ListWorkspaces 的返回结果获取。
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListTestObjectsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectsRequest) GoString() string {
	return s.String()
}

func (s *ListTestObjectsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListTestObjectsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTestObjectsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTestObjectsRequest) GetObjectType() *string {
	return s.ObjectType
}

func (s *ListTestObjectsRequest) GetRefType() *string {
	return s.RefType
}

func (s *ListTestObjectsRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListTestObjectsRequest) SetKeyword(v string) *ListTestObjectsRequest {
	s.Keyword = &v
	return s
}

func (s *ListTestObjectsRequest) SetMaxResults(v int32) *ListTestObjectsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTestObjectsRequest) SetNextToken(v string) *ListTestObjectsRequest {
	s.NextToken = &v
	return s
}

func (s *ListTestObjectsRequest) SetObjectType(v string) *ListTestObjectsRequest {
	s.ObjectType = &v
	return s
}

func (s *ListTestObjectsRequest) SetRefType(v string) *ListTestObjectsRequest {
	s.RefType = &v
	return s
}

func (s *ListTestObjectsRequest) SetWorkspaceId(v string) *ListTestObjectsRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListTestObjectsRequest) Validate() error {
	return dara.Validate(s)
}
