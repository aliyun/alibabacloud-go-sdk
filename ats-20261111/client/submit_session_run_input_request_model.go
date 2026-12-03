// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitSessionRunInputRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInputId(v string) *SubmitSessionRunInputRequest
	GetInputId() *string
	SetKnowledgeRefs(v []*SubmitSessionRunInputRequestKnowledgeRefs) *SubmitSessionRunInputRequest
	GetKnowledgeRefs() []*SubmitSessionRunInputRequestKnowledgeRefs
	SetMessage(v *SubmitSessionRunInputRequestMessage) *SubmitSessionRunInputRequest
	GetMessage() *SubmitSessionRunInputRequestMessage
	SetRunId(v string) *SubmitSessionRunInputRequest
	GetRunId() *string
	SetSessionId(v string) *SubmitSessionRunInputRequest
	GetSessionId() *string
	SetWorkspaceId(v string) *SubmitSessionRunInputRequest
	GetWorkspaceId() *string
}

type SubmitSessionRunInputRequest struct {
	// 每条新补充使用新的不透明字符串，1–160 字符，首尾无空白。同一次补充重试时沿用原值，支持 msg-UUID。含 U+0000–U+001F、U+007F 控制字符或会触发脱敏的凭证内容时返回 InvalidParameter。
	//
	// This parameter is required.
	//
	// example:
	//
	// msg-9f151528-79cc-48d6-9ea3-004fb2437235
	InputId *string `json:"InputId,omitempty" xml:"InputId,omitempty"`
	// 最多 10 项。每项传 KnowledgeBaseId，另从 FileId 或 DirectoryPath 中恰选一项。
	KnowledgeRefs []*SubmitSessionRunInputRequestKnowledgeRefs `json:"KnowledgeRefs,omitempty" xml:"KnowledgeRefs,omitempty" type:"Repeated"`
	// 本次补充消息，只传用户输入的 Text。
	//
	// This parameter is required.
	Message *SubmitSessionRunInputRequestMessage `json:"Message,omitempty" xml:"Message,omitempty" type:"Struct"`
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

func (s SubmitSessionRunInputRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitSessionRunInputRequest) GoString() string {
	return s.String()
}

func (s *SubmitSessionRunInputRequest) GetInputId() *string {
	return s.InputId
}

func (s *SubmitSessionRunInputRequest) GetKnowledgeRefs() []*SubmitSessionRunInputRequestKnowledgeRefs {
	return s.KnowledgeRefs
}

func (s *SubmitSessionRunInputRequest) GetMessage() *SubmitSessionRunInputRequestMessage {
	return s.Message
}

func (s *SubmitSessionRunInputRequest) GetRunId() *string {
	return s.RunId
}

func (s *SubmitSessionRunInputRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *SubmitSessionRunInputRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *SubmitSessionRunInputRequest) SetInputId(v string) *SubmitSessionRunInputRequest {
	s.InputId = &v
	return s
}

func (s *SubmitSessionRunInputRequest) SetKnowledgeRefs(v []*SubmitSessionRunInputRequestKnowledgeRefs) *SubmitSessionRunInputRequest {
	s.KnowledgeRefs = v
	return s
}

func (s *SubmitSessionRunInputRequest) SetMessage(v *SubmitSessionRunInputRequestMessage) *SubmitSessionRunInputRequest {
	s.Message = v
	return s
}

func (s *SubmitSessionRunInputRequest) SetRunId(v string) *SubmitSessionRunInputRequest {
	s.RunId = &v
	return s
}

func (s *SubmitSessionRunInputRequest) SetSessionId(v string) *SubmitSessionRunInputRequest {
	s.SessionId = &v
	return s
}

func (s *SubmitSessionRunInputRequest) SetWorkspaceId(v string) *SubmitSessionRunInputRequest {
	s.WorkspaceId = &v
	return s
}

func (s *SubmitSessionRunInputRequest) Validate() error {
	if s.KnowledgeRefs != nil {
		for _, item := range s.KnowledgeRefs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Message != nil {
		if err := s.Message.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitSessionRunInputRequestKnowledgeRefs struct {
	// 相对于知识库根目录的路径。
	//
	// example:
	//
	// regression/login
	DirectoryPath *string `json:"DirectoryPath,omitempty" xml:"DirectoryPath,omitempty"`
	// 文件 ID。
	//
	// example:
	//
	// e558484f-2726-5c7c-8d7f-917dec4c80eb
	FileId *string `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// 知识库 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// bb8ffd40-5fad-5833-872b-13cd89778b3e
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
}

func (s SubmitSessionRunInputRequestKnowledgeRefs) String() string {
	return dara.Prettify(s)
}

func (s SubmitSessionRunInputRequestKnowledgeRefs) GoString() string {
	return s.String()
}

func (s *SubmitSessionRunInputRequestKnowledgeRefs) GetDirectoryPath() *string {
	return s.DirectoryPath
}

func (s *SubmitSessionRunInputRequestKnowledgeRefs) GetFileId() *string {
	return s.FileId
}

func (s *SubmitSessionRunInputRequestKnowledgeRefs) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *SubmitSessionRunInputRequestKnowledgeRefs) SetDirectoryPath(v string) *SubmitSessionRunInputRequestKnowledgeRefs {
	s.DirectoryPath = &v
	return s
}

func (s *SubmitSessionRunInputRequestKnowledgeRefs) SetFileId(v string) *SubmitSessionRunInputRequestKnowledgeRefs {
	s.FileId = &v
	return s
}

func (s *SubmitSessionRunInputRequestKnowledgeRefs) SetKnowledgeBaseId(v string) *SubmitSessionRunInputRequestKnowledgeRefs {
	s.KnowledgeBaseId = &v
	return s
}

func (s *SubmitSessionRunInputRequestKnowledgeRefs) Validate() error {
	return dara.Validate(s)
}

type SubmitSessionRunInputRequestMessage struct {
	// 用户的非空白补充内容，最多 200000 个字符，并受当前部署输入上限约束。
	//
	// This parameter is required.
	//
	// example:
	//
	// 验证登录是否成功
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
}

func (s SubmitSessionRunInputRequestMessage) String() string {
	return dara.Prettify(s)
}

func (s SubmitSessionRunInputRequestMessage) GoString() string {
	return s.String()
}

func (s *SubmitSessionRunInputRequestMessage) GetText() *string {
	return s.Text
}

func (s *SubmitSessionRunInputRequestMessage) SetText(v string) *SubmitSessionRunInputRequestMessage {
	s.Text = &v
	return s
}

func (s *SubmitSessionRunInputRequestMessage) Validate() error {
	return dara.Validate(s)
}
