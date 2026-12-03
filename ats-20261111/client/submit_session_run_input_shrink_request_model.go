// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitSessionRunInputShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInputId(v string) *SubmitSessionRunInputShrinkRequest
	GetInputId() *string
	SetKnowledgeRefsShrink(v string) *SubmitSessionRunInputShrinkRequest
	GetKnowledgeRefsShrink() *string
	SetMessageShrink(v string) *SubmitSessionRunInputShrinkRequest
	GetMessageShrink() *string
	SetRunId(v string) *SubmitSessionRunInputShrinkRequest
	GetRunId() *string
	SetSessionId(v string) *SubmitSessionRunInputShrinkRequest
	GetSessionId() *string
	SetWorkspaceId(v string) *SubmitSessionRunInputShrinkRequest
	GetWorkspaceId() *string
}

type SubmitSessionRunInputShrinkRequest struct {
	// 每条新补充使用新的不透明字符串，1–160 字符，首尾无空白。同一次补充重试时沿用原值，支持 msg-UUID。含 U+0000–U+001F、U+007F 控制字符或会触发脱敏的凭证内容时返回 InvalidParameter。
	//
	// This parameter is required.
	//
	// example:
	//
	// msg-9f151528-79cc-48d6-9ea3-004fb2437235
	InputId *string `json:"InputId,omitempty" xml:"InputId,omitempty"`
	// 最多 10 项。每项传 KnowledgeBaseId，另从 FileId 或 DirectoryPath 中恰选一项。
	KnowledgeRefsShrink *string `json:"KnowledgeRefs,omitempty" xml:"KnowledgeRefs,omitempty"`
	// 本次补充消息，只传用户输入的 Text。
	//
	// This parameter is required.
	MessageShrink *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// 调用方为一轮生成并保存的 UUID。按该轮查询、取消或重试时复用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 51c15571-98e4-432f-879a-b9a6dd7af590
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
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

func (s SubmitSessionRunInputShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitSessionRunInputShrinkRequest) GoString() string {
	return s.String()
}

func (s *SubmitSessionRunInputShrinkRequest) GetInputId() *string {
	return s.InputId
}

func (s *SubmitSessionRunInputShrinkRequest) GetKnowledgeRefsShrink() *string {
	return s.KnowledgeRefsShrink
}

func (s *SubmitSessionRunInputShrinkRequest) GetMessageShrink() *string {
	return s.MessageShrink
}

func (s *SubmitSessionRunInputShrinkRequest) GetRunId() *string {
	return s.RunId
}

func (s *SubmitSessionRunInputShrinkRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *SubmitSessionRunInputShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *SubmitSessionRunInputShrinkRequest) SetInputId(v string) *SubmitSessionRunInputShrinkRequest {
	s.InputId = &v
	return s
}

func (s *SubmitSessionRunInputShrinkRequest) SetKnowledgeRefsShrink(v string) *SubmitSessionRunInputShrinkRequest {
	s.KnowledgeRefsShrink = &v
	return s
}

func (s *SubmitSessionRunInputShrinkRequest) SetMessageShrink(v string) *SubmitSessionRunInputShrinkRequest {
	s.MessageShrink = &v
	return s
}

func (s *SubmitSessionRunInputShrinkRequest) SetRunId(v string) *SubmitSessionRunInputShrinkRequest {
	s.RunId = &v
	return s
}

func (s *SubmitSessionRunInputShrinkRequest) SetSessionId(v string) *SubmitSessionRunInputShrinkRequest {
	s.SessionId = &v
	return s
}

func (s *SubmitSessionRunInputShrinkRequest) SetWorkspaceId(v string) *SubmitSessionRunInputShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *SubmitSessionRunInputShrinkRequest) Validate() error {
	return dara.Validate(s)
}
