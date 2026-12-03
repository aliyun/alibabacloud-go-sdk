// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartSessionRunShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMessageShrink(v string) *StartSessionRunShrinkRequest
	GetMessageShrink() *string
	SetResourcesShrink(v string) *StartSessionRunShrinkRequest
	GetResourcesShrink() *string
	SetResumeShrink(v string) *StartSessionRunShrinkRequest
	GetResumeShrink() *string
	SetRunId(v string) *StartSessionRunShrinkRequest
	GetRunId() *string
	SetSessionId(v string) *StartSessionRunShrinkRequest
	GetSessionId() *string
	SetWorkspaceId(v string) *StartSessionRunShrinkRequest
	GetWorkspaceId() *string
}

type StartSessionRunShrinkRequest struct {
	// 与 Resume 恰选一项，携带用户本轮的新问题。
	MessageShrink *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// 本轮使用的工作空间资源引用，可省略。已解析的文档或图片使用 KnowledgeRefs。
	ResourcesShrink *string `json:"Resources,omitempty" xml:"Resources,omitempty"`
	// 与 Message 恰选一项，依据 GetSession 或 STATE_SNAPSHOT 的 PendingInterrupt 回复，使用新的 RunId。
	ResumeShrink *string `json:"Resume,omitempty" xml:"Resume,omitempty"`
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

func (s StartSessionRunShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunShrinkRequest) GoString() string {
	return s.String()
}

func (s *StartSessionRunShrinkRequest) GetMessageShrink() *string {
	return s.MessageShrink
}

func (s *StartSessionRunShrinkRequest) GetResourcesShrink() *string {
	return s.ResourcesShrink
}

func (s *StartSessionRunShrinkRequest) GetResumeShrink() *string {
	return s.ResumeShrink
}

func (s *StartSessionRunShrinkRequest) GetRunId() *string {
	return s.RunId
}

func (s *StartSessionRunShrinkRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *StartSessionRunShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *StartSessionRunShrinkRequest) SetMessageShrink(v string) *StartSessionRunShrinkRequest {
	s.MessageShrink = &v
	return s
}

func (s *StartSessionRunShrinkRequest) SetResourcesShrink(v string) *StartSessionRunShrinkRequest {
	s.ResourcesShrink = &v
	return s
}

func (s *StartSessionRunShrinkRequest) SetResumeShrink(v string) *StartSessionRunShrinkRequest {
	s.ResumeShrink = &v
	return s
}

func (s *StartSessionRunShrinkRequest) SetRunId(v string) *StartSessionRunShrinkRequest {
	s.RunId = &v
	return s
}

func (s *StartSessionRunShrinkRequest) SetSessionId(v string) *StartSessionRunShrinkRequest {
	s.SessionId = &v
	return s
}

func (s *StartSessionRunShrinkRequest) SetWorkspaceId(v string) *StartSessionRunShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *StartSessionRunShrinkRequest) Validate() error {
	return dara.Validate(s)
}
