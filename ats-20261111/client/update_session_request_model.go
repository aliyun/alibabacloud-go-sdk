// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSessionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArchived(v bool) *UpdateSessionRequest
	GetArchived() *bool
	SetExpectedLifecycleETag(v string) *UpdateSessionRequest
	GetExpectedLifecycleETag() *string
	SetSessionId(v string) *UpdateSessionRequest
	GetSessionId() *string
	SetTitle(v string) *UpdateSessionRequest
	GetTitle() *string
	SetWorkspaceId(v string) *UpdateSessionRequest
	GetWorkspaceId() *string
}

type UpdateSessionRequest struct {
	// true 归档，false 取消归档。与 Title 恰选一项，须携带 ExpectedLifecycleETag。
	//
	// example:
	//
	// true
	Archived *bool `json:"Archived,omitempty" xml:"Archived,omitempty"`
	// GetSession、ListSessions 或最近一次写入返回的 LifecycleETag（含双引号）。传 Archived 时必填，仅改 Title 时省略。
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
	// 新标题，1–40 个可读字符，与 Archived 恰选一项。
	//
	// example:
	//
	// 登录回归
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// 从授权工作空间配置或 ListWorkspaces 取得的 UUID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 10508330-906a-4b02-94e8-665fe94085a1
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s UpdateSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionRequest) GoString() string {
	return s.String()
}

func (s *UpdateSessionRequest) GetArchived() *bool {
	return s.Archived
}

func (s *UpdateSessionRequest) GetExpectedLifecycleETag() *string {
	return s.ExpectedLifecycleETag
}

func (s *UpdateSessionRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *UpdateSessionRequest) GetTitle() *string {
	return s.Title
}

func (s *UpdateSessionRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpdateSessionRequest) SetArchived(v bool) *UpdateSessionRequest {
	s.Archived = &v
	return s
}

func (s *UpdateSessionRequest) SetExpectedLifecycleETag(v string) *UpdateSessionRequest {
	s.ExpectedLifecycleETag = &v
	return s
}

func (s *UpdateSessionRequest) SetSessionId(v string) *UpdateSessionRequest {
	s.SessionId = &v
	return s
}

func (s *UpdateSessionRequest) SetTitle(v string) *UpdateSessionRequest {
	s.Title = &v
	return s
}

func (s *UpdateSessionRequest) SetWorkspaceId(v string) *UpdateSessionRequest {
	s.WorkspaceId = &v
	return s
}

func (s *UpdateSessionRequest) Validate() error {
	return dara.Validate(s)
}
