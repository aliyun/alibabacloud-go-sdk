// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CreateSessionResponseBodyData) *CreateSessionResponseBody
	GetData() *CreateSessionResponseBodyData
	SetRequestId(v string) *CreateSessionResponseBody
	GetRequestId() *string
}

type CreateSessionResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *CreateSessionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSessionResponseBody) GetData() *CreateSessionResponseBodyData {
	return s.Data
}

func (s *CreateSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateSessionResponseBody) SetData(v *CreateSessionResponseBodyData) *CreateSessionResponseBody {
	s.Data = v
	return s
}

func (s *CreateSessionResponseBody) SetRequestId(v string) *CreateSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateSessionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateSessionResponseBodyData struct {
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
	// 会话的新任务使用的模型档位。无法确定时省略。
	//
	// example:
	//
	// fast
	ModelTier *string `json:"ModelTier,omitempty" xml:"ModelTier,omitempty"`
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
	// 会话的新任务使用的思考选项。无法确定时省略。
	//
	// example:
	//
	// default
	ThinkingOption *string `json:"ThinkingOption,omitempty" xml:"ThinkingOption,omitempty"`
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

func (s CreateSessionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateSessionResponseBodyData) GetArchived() *bool {
	return s.Archived
}

func (s *CreateSessionResponseBodyData) GetArchivedAt() *string {
	return s.ArchivedAt
}

func (s *CreateSessionResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *CreateSessionResponseBodyData) GetLifecycleETag() *string {
	return s.LifecycleETag
}

func (s *CreateSessionResponseBodyData) GetModelTier() *string {
	return s.ModelTier
}

func (s *CreateSessionResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *CreateSessionResponseBodyData) GetSessionId() *string {
	return s.SessionId
}

func (s *CreateSessionResponseBodyData) GetThinkingOption() *string {
	return s.ThinkingOption
}

func (s *CreateSessionResponseBodyData) GetTitle() *string {
	return s.Title
}

func (s *CreateSessionResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *CreateSessionResponseBodyData) SetArchived(v bool) *CreateSessionResponseBodyData {
	s.Archived = &v
	return s
}

func (s *CreateSessionResponseBodyData) SetArchivedAt(v string) *CreateSessionResponseBodyData {
	s.ArchivedAt = &v
	return s
}

func (s *CreateSessionResponseBodyData) SetCreatedAt(v string) *CreateSessionResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *CreateSessionResponseBodyData) SetLifecycleETag(v string) *CreateSessionResponseBodyData {
	s.LifecycleETag = &v
	return s
}

func (s *CreateSessionResponseBodyData) SetModelTier(v string) *CreateSessionResponseBodyData {
	s.ModelTier = &v
	return s
}

func (s *CreateSessionResponseBodyData) SetRevision(v int64) *CreateSessionResponseBodyData {
	s.Revision = &v
	return s
}

func (s *CreateSessionResponseBodyData) SetSessionId(v string) *CreateSessionResponseBodyData {
	s.SessionId = &v
	return s
}

func (s *CreateSessionResponseBodyData) SetThinkingOption(v string) *CreateSessionResponseBodyData {
	s.ThinkingOption = &v
	return s
}

func (s *CreateSessionResponseBodyData) SetTitle(v string) *CreateSessionResponseBodyData {
	s.Title = &v
	return s
}

func (s *CreateSessionResponseBodyData) SetUpdatedAt(v string) *CreateSessionResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *CreateSessionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
