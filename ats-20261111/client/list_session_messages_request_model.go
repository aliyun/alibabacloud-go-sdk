// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionMessagesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListSessionMessagesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListSessionMessagesRequest
	GetNextToken() *string
	SetSessionId(v string) *ListSessionMessagesRequest
	GetSessionId() *string
	SetWorkspaceId(v string) *ListSessionMessagesRequest
	GetWorkspaceId() *string
}

type ListSessionMessagesRequest struct {
	// 调用方希望读取的单页条数，1–100，默认为 20。
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 首页省略。传当前会话的 GetSession 或 ListSessionMessages 返回的 NextToken 读取更早一页。
	//
	// example:
	//
	// eyJwYWdlIjoyfQ
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// CreateSession 返回的 Data.SessionId。
	//
	// This parameter is required.
	//
	// example:
	//
	// 65b027f1-b896-4ca8-aabb-0c97be3592df
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// 从授权工作空间配置或 ListWorkspaces 取得的 UUID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 10508330-906a-4b02-94e8-665fe94085a1
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListSessionMessagesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSessionMessagesRequest) GoString() string {
	return s.String()
}

func (s *ListSessionMessagesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSessionMessagesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSessionMessagesRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *ListSessionMessagesRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListSessionMessagesRequest) SetMaxResults(v int32) *ListSessionMessagesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListSessionMessagesRequest) SetNextToken(v string) *ListSessionMessagesRequest {
	s.NextToken = &v
	return s
}

func (s *ListSessionMessagesRequest) SetSessionId(v string) *ListSessionMessagesRequest {
	s.SessionId = &v
	return s
}

func (s *ListSessionMessagesRequest) SetWorkspaceId(v string) *ListSessionMessagesRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListSessionMessagesRequest) Validate() error {
	return dara.Validate(s)
}
