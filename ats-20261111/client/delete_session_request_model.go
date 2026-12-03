// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSessionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExpectedLifecycleETag(v string) *DeleteSessionRequest
	GetExpectedLifecycleETag() *string
	SetSessionId(v string) *DeleteSessionRequest
	GetSessionId() *string
	SetWorkspaceId(v string) *DeleteSessionRequest
	GetWorkspaceId() *string
}

type DeleteSessionRequest struct {
	// GetSession、ListSessions 或最近一次写入返回的 LifecycleETag（含双引号）。删除时必填。
	//
	// This parameter is required.
	//
	// example:
	//
	// "lifecycle-1"
	ExpectedLifecycleETag *string `json:"ExpectedLifecycleETag,omitempty" xml:"ExpectedLifecycleETag,omitempty"`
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

func (s DeleteSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSessionRequest) GoString() string {
	return s.String()
}

func (s *DeleteSessionRequest) GetExpectedLifecycleETag() *string {
	return s.ExpectedLifecycleETag
}

func (s *DeleteSessionRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *DeleteSessionRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *DeleteSessionRequest) SetExpectedLifecycleETag(v string) *DeleteSessionRequest {
	s.ExpectedLifecycleETag = &v
	return s
}

func (s *DeleteSessionRequest) SetSessionId(v string) *DeleteSessionRequest {
	s.SessionId = &v
	return s
}

func (s *DeleteSessionRequest) SetWorkspaceId(v string) *DeleteSessionRequest {
	s.WorkspaceId = &v
	return s
}

func (s *DeleteSessionRequest) Validate() error {
	return dara.Validate(s)
}
