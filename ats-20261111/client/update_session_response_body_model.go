// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *UpdateSessionResponseBodyData) *UpdateSessionResponseBody
	GetData() *UpdateSessionResponseBodyData
	SetRequestId(v string) *UpdateSessionResponseBody
	GetRequestId() *string
}

type UpdateSessionResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *UpdateSessionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateSessionResponseBody) GetData() *UpdateSessionResponseBodyData {
	return s.Data
}

func (s *UpdateSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateSessionResponseBody) SetData(v *UpdateSessionResponseBodyData) *UpdateSessionResponseBody {
	s.Data = v
	return s
}

func (s *UpdateSessionResponseBody) SetRequestId(v string) *UpdateSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateSessionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateSessionResponseBodyData struct {
	// 是否归档。
	//
	// This parameter is required.
	Archived *bool `json:"Archived,omitempty" xml:"Archived,omitempty"`
	// 会话归档时间。仅在已归档且有时间记录时返回。
	//
	// example:
	//
	// 2026-11-11T00:00:00Z
	ArchivedAt *string `json:"ArchivedAt,omitempty" xml:"ArchivedAt,omitempty"`
	// 创建时刻，示例使用 ISO 8601 格式。
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-11-11T00:00:00Z
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// 当前生命周期版本标签。归档或删除前原样回传，保留标签内的引号。
	//
	// This parameter is required.
	//
	// example:
	//
	// "lifecycle-1"
	LifecycleETag *string `json:"LifecycleETag,omitempty" xml:"LifecycleETag,omitempty"`
	// 修订版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// 会话 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// b2a5b118-684c-513f-80c0-5265081790a8
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// 标题。
	//
	// This parameter is required.
	//
	// example:
	//
	// 登录回归
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// 更新时刻，示例使用 ISO 8601 格式。
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-11-11T00:00:00Z
	UpdatedAt *string `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
}

func (s UpdateSessionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateSessionResponseBodyData) GetArchived() *bool {
	return s.Archived
}

func (s *UpdateSessionResponseBodyData) GetArchivedAt() *string {
	return s.ArchivedAt
}

func (s *UpdateSessionResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *UpdateSessionResponseBodyData) GetLifecycleETag() *string {
	return s.LifecycleETag
}

func (s *UpdateSessionResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *UpdateSessionResponseBodyData) GetSessionId() *string {
	return s.SessionId
}

func (s *UpdateSessionResponseBodyData) GetTitle() *string {
	return s.Title
}

func (s *UpdateSessionResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *UpdateSessionResponseBodyData) SetArchived(v bool) *UpdateSessionResponseBodyData {
	s.Archived = &v
	return s
}

func (s *UpdateSessionResponseBodyData) SetArchivedAt(v string) *UpdateSessionResponseBodyData {
	s.ArchivedAt = &v
	return s
}

func (s *UpdateSessionResponseBodyData) SetCreatedAt(v string) *UpdateSessionResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *UpdateSessionResponseBodyData) SetLifecycleETag(v string) *UpdateSessionResponseBodyData {
	s.LifecycleETag = &v
	return s
}

func (s *UpdateSessionResponseBodyData) SetRevision(v int64) *UpdateSessionResponseBodyData {
	s.Revision = &v
	return s
}

func (s *UpdateSessionResponseBodyData) SetSessionId(v string) *UpdateSessionResponseBodyData {
	s.SessionId = &v
	return s
}

func (s *UpdateSessionResponseBodyData) SetTitle(v string) *UpdateSessionResponseBodyData {
	s.Title = &v
	return s
}

func (s *UpdateSessionResponseBodyData) SetUpdatedAt(v string) *UpdateSessionResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *UpdateSessionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
