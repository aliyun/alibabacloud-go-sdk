// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionMessagesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListSessionMessagesResponseBodyData) *ListSessionMessagesResponseBody
	GetData() *ListSessionMessagesResponseBodyData
	SetRequestId(v string) *ListSessionMessagesResponseBody
	GetRequestId() *string
}

type ListSessionMessagesResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *ListSessionMessagesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListSessionMessagesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSessionMessagesResponseBody) GoString() string {
	return s.String()
}

func (s *ListSessionMessagesResponseBody) GetData() *ListSessionMessagesResponseBodyData {
	return s.Data
}

func (s *ListSessionMessagesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSessionMessagesResponseBody) SetData(v *ListSessionMessagesResponseBodyData) *ListSessionMessagesResponseBody {
	s.Data = v
	return s
}

func (s *ListSessionMessagesResponseBody) SetRequestId(v string) *ListSessionMessagesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSessionMessagesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSessionMessagesResponseBodyData struct {
	// 是否还有下一页。为 true 时使用返回的 NextToken 继续查询。
	//
	// This parameter is required.
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// 本页查询返回的记录列表。
	//
	// This parameter is required.
	Items []*ListSessionMessagesResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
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

func (s ListSessionMessagesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListSessionMessagesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListSessionMessagesResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListSessionMessagesResponseBodyData) GetItems() []*ListSessionMessagesResponseBodyDataItems {
	return s.Items
}

func (s *ListSessionMessagesResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSessionMessagesResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSessionMessagesResponseBodyData) SetHasMore(v bool) *ListSessionMessagesResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *ListSessionMessagesResponseBodyData) SetItems(v []*ListSessionMessagesResponseBodyDataItems) *ListSessionMessagesResponseBodyData {
	s.Items = v
	return s
}

func (s *ListSessionMessagesResponseBodyData) SetMaxResults(v int32) *ListSessionMessagesResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListSessionMessagesResponseBodyData) SetNextToken(v string) *ListSessionMessagesResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListSessionMessagesResponseBodyData) Validate() error {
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

type ListSessionMessagesResponseBodyDataItems struct {
	// 创建时刻，示例使用 ISO 8601 格式。
	//
	// example:
	//
	// 2026-11-11T00:00:00Z
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// 不透明字符串。适用于用户及服务端分配的助手消息标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// 7a048d11-7db9-51e0-ae5d-2014369051d6
	MessageId *string `json:"MessageId,omitempty" xml:"MessageId,omitempty"`
	// 角色。
	//
	// This parameter is required.
	//
	// example:
	//
	// user
	Role *string `json:"Role,omitempty" xml:"Role,omitempty"`
	// 运行 ID。
	//
	// example:
	//
	// 1cf936e7-dad9-5e91-97aa-b50a6c958174
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
	// 仅补充输入消息携带，状态变化时按 InputId 更新对应消息。
	RuntimeInput *ListSessionMessagesResponseBodyDataItemsRuntimeInput `json:"RuntimeInput,omitempty" xml:"RuntimeInput,omitempty" type:"Struct"`
	// 文本。
	//
	// example:
	//
	// 验证登录是否成功
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
}

func (s ListSessionMessagesResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListSessionMessagesResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListSessionMessagesResponseBodyDataItems) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListSessionMessagesResponseBodyDataItems) GetMessageId() *string {
	return s.MessageId
}

func (s *ListSessionMessagesResponseBodyDataItems) GetRole() *string {
	return s.Role
}

func (s *ListSessionMessagesResponseBodyDataItems) GetRunId() *string {
	return s.RunId
}

func (s *ListSessionMessagesResponseBodyDataItems) GetRuntimeInput() *ListSessionMessagesResponseBodyDataItemsRuntimeInput {
	return s.RuntimeInput
}

func (s *ListSessionMessagesResponseBodyDataItems) GetText() *string {
	return s.Text
}

func (s *ListSessionMessagesResponseBodyDataItems) SetCreatedAt(v string) *ListSessionMessagesResponseBodyDataItems {
	s.CreatedAt = &v
	return s
}

func (s *ListSessionMessagesResponseBodyDataItems) SetMessageId(v string) *ListSessionMessagesResponseBodyDataItems {
	s.MessageId = &v
	return s
}

func (s *ListSessionMessagesResponseBodyDataItems) SetRole(v string) *ListSessionMessagesResponseBodyDataItems {
	s.Role = &v
	return s
}

func (s *ListSessionMessagesResponseBodyDataItems) SetRunId(v string) *ListSessionMessagesResponseBodyDataItems {
	s.RunId = &v
	return s
}

func (s *ListSessionMessagesResponseBodyDataItems) SetRuntimeInput(v *ListSessionMessagesResponseBodyDataItemsRuntimeInput) *ListSessionMessagesResponseBodyDataItems {
	s.RuntimeInput = v
	return s
}

func (s *ListSessionMessagesResponseBodyDataItems) SetText(v string) *ListSessionMessagesResponseBodyDataItems {
	s.Text = &v
	return s
}

func (s *ListSessionMessagesResponseBodyDataItems) Validate() error {
	if s.RuntimeInput != nil {
		if err := s.RuntimeInput.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSessionMessagesResponseBodyDataItemsRuntimeInput struct {
	// 调用方提交的补充输入标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// 3be6bfba-66b0-524a-8e02-c5a88f5b71dc
	InputId *string `json:"InputId,omitempty" xml:"InputId,omitempty"`
	// 该输入在目标轮内的受理顺序，从 1 开始。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Ordinal *int64 `json:"Ordinal,omitempty" xml:"Ordinal,omitempty"`
	// 服务端提供的处理说明，有值时返回。
	//
	// example:
	//
	// 继续执行
	Reply *string `json:"Reply,omitempty" xml:"Reply,omitempty"`
	// 这条补充输入的处理状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// accepted
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListSessionMessagesResponseBodyDataItemsRuntimeInput) String() string {
	return dara.Prettify(s)
}

func (s ListSessionMessagesResponseBodyDataItemsRuntimeInput) GoString() string {
	return s.String()
}

func (s *ListSessionMessagesResponseBodyDataItemsRuntimeInput) GetInputId() *string {
	return s.InputId
}

func (s *ListSessionMessagesResponseBodyDataItemsRuntimeInput) GetOrdinal() *int64 {
	return s.Ordinal
}

func (s *ListSessionMessagesResponseBodyDataItemsRuntimeInput) GetReply() *string {
	return s.Reply
}

func (s *ListSessionMessagesResponseBodyDataItemsRuntimeInput) GetStatus() *string {
	return s.Status
}

func (s *ListSessionMessagesResponseBodyDataItemsRuntimeInput) SetInputId(v string) *ListSessionMessagesResponseBodyDataItemsRuntimeInput {
	s.InputId = &v
	return s
}

func (s *ListSessionMessagesResponseBodyDataItemsRuntimeInput) SetOrdinal(v int64) *ListSessionMessagesResponseBodyDataItemsRuntimeInput {
	s.Ordinal = &v
	return s
}

func (s *ListSessionMessagesResponseBodyDataItemsRuntimeInput) SetReply(v string) *ListSessionMessagesResponseBodyDataItemsRuntimeInput {
	s.Reply = &v
	return s
}

func (s *ListSessionMessagesResponseBodyDataItemsRuntimeInput) SetStatus(v string) *ListSessionMessagesResponseBodyDataItemsRuntimeInput {
	s.Status = &v
	return s
}

func (s *ListSessionMessagesResponseBodyDataItemsRuntimeInput) Validate() error {
	return dara.Validate(s)
}
