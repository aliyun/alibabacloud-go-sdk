// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListSessionsResponseBodyData) *ListSessionsResponseBody
	GetData() *ListSessionsResponseBodyData
	SetRequestId(v string) *ListSessionsResponseBody
	GetRequestId() *string
}

type ListSessionsResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *ListSessionsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListSessionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSessionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListSessionsResponseBody) GetData() *ListSessionsResponseBodyData {
	return s.Data
}

func (s *ListSessionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSessionsResponseBody) SetData(v *ListSessionsResponseBodyData) *ListSessionsResponseBody {
	s.Data = v
	return s
}

func (s *ListSessionsResponseBody) SetRequestId(v string) *ListSessionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSessionsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSessionsResponseBodyData struct {
	// 是否还有下一页。为 true 时使用返回的 NextToken 继续查询。
	//
	// This parameter is required.
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// 本页查询返回的记录列表。
	//
	// This parameter is required.
	Items []*ListSessionsResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// 单页最多返回的记录数。
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// HasMore 为 true 时返回。在同一会话或相同列表筛选条件下原样续页。
	//
	// example:
	//
	// eyJwYWdlIjoyfQ
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListSessionsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListSessionsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListSessionsResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListSessionsResponseBodyData) GetItems() []*ListSessionsResponseBodyDataItems {
	return s.Items
}

func (s *ListSessionsResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSessionsResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSessionsResponseBodyData) SetHasMore(v bool) *ListSessionsResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *ListSessionsResponseBodyData) SetItems(v []*ListSessionsResponseBodyDataItems) *ListSessionsResponseBodyData {
	s.Items = v
	return s
}

func (s *ListSessionsResponseBodyData) SetMaxResults(v int32) *ListSessionsResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListSessionsResponseBodyData) SetNextToken(v string) *ListSessionsResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListSessionsResponseBodyData) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSessionsResponseBodyDataItems struct {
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

func (s ListSessionsResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListSessionsResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListSessionsResponseBodyDataItems) GetArchived() *bool {
	return s.Archived
}

func (s *ListSessionsResponseBodyDataItems) GetArchivedAt() *string {
	return s.ArchivedAt
}

func (s *ListSessionsResponseBodyDataItems) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListSessionsResponseBodyDataItems) GetLifecycleETag() *string {
	return s.LifecycleETag
}

func (s *ListSessionsResponseBodyDataItems) GetRevision() *int64 {
	return s.Revision
}

func (s *ListSessionsResponseBodyDataItems) GetSessionId() *string {
	return s.SessionId
}

func (s *ListSessionsResponseBodyDataItems) GetTitle() *string {
	return s.Title
}

func (s *ListSessionsResponseBodyDataItems) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListSessionsResponseBodyDataItems) SetArchived(v bool) *ListSessionsResponseBodyDataItems {
	s.Archived = &v
	return s
}

func (s *ListSessionsResponseBodyDataItems) SetArchivedAt(v string) *ListSessionsResponseBodyDataItems {
	s.ArchivedAt = &v
	return s
}

func (s *ListSessionsResponseBodyDataItems) SetCreatedAt(v string) *ListSessionsResponseBodyDataItems {
	s.CreatedAt = &v
	return s
}

func (s *ListSessionsResponseBodyDataItems) SetLifecycleETag(v string) *ListSessionsResponseBodyDataItems {
	s.LifecycleETag = &v
	return s
}

func (s *ListSessionsResponseBodyDataItems) SetRevision(v int64) *ListSessionsResponseBodyDataItems {
	s.Revision = &v
	return s
}

func (s *ListSessionsResponseBodyDataItems) SetSessionId(v string) *ListSessionsResponseBodyDataItems {
	s.SessionId = &v
	return s
}

func (s *ListSessionsResponseBodyDataItems) SetTitle(v string) *ListSessionsResponseBodyDataItems {
	s.Title = &v
	return s
}

func (s *ListSessionsResponseBodyDataItems) SetUpdatedAt(v string) *ListSessionsResponseBodyDataItems {
	s.UpdatedAt = &v
	return s
}

func (s *ListSessionsResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
