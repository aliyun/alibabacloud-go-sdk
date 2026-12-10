// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateSessionRequest
	GetClientToken() *string
	SetModelTier(v string) *CreateSessionRequest
	GetModelTier() *string
	SetThinkingOption(v string) *CreateSessionRequest
	GetThinkingOption() *string
	SetTitle(v string) *CreateSessionRequest
	GetTitle() *string
	SetWorkspaceId(v string) *CreateSessionRequest
	GetWorkspaceId() *string
}

type CreateSessionRequest struct {
	// 调用方为每次新建生成的幂等标识，1–128 个字符，禁止 U+0000–U+001F 和 U+007F。同一次创建重试须沿用。
	//
	// This parameter is required.
	//
	// example:
	//
	// create-login-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// 会话的新任务使用的模型档位。省略时采用当前部署的默认档位。
	//
	// example:
	//
	// fast
	ModelTier *string `json:"ModelTier,omitempty" xml:"ModelTier,omitempty"`
	// 模型档位下的思考选项。省略时采用该档默认值，可用组合由当前部署决定。
	//
	// example:
	//
	// high
	ThinkingOption *string `json:"ThinkingOption,omitempty" xml:"ThinkingOption,omitempty"`
	// 用户输入的非空白会话标题。创建时省略则采用默认标题。
	//
	// example:
	//
	// 登录测试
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

func (s CreateSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionRequest) GoString() string {
	return s.String()
}

func (s *CreateSessionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateSessionRequest) GetModelTier() *string {
	return s.ModelTier
}

func (s *CreateSessionRequest) GetThinkingOption() *string {
	return s.ThinkingOption
}

func (s *CreateSessionRequest) GetTitle() *string {
	return s.Title
}

func (s *CreateSessionRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateSessionRequest) SetClientToken(v string) *CreateSessionRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateSessionRequest) SetModelTier(v string) *CreateSessionRequest {
	s.ModelTier = &v
	return s
}

func (s *CreateSessionRequest) SetThinkingOption(v string) *CreateSessionRequest {
	s.ThinkingOption = &v
	return s
}

func (s *CreateSessionRequest) SetTitle(v string) *CreateSessionRequest {
	s.Title = &v
	return s
}

func (s *CreateSessionRequest) SetWorkspaceId(v string) *CreateSessionRequest {
	s.WorkspaceId = &v
	return s
}

func (s *CreateSessionRequest) Validate() error {
	return dara.Validate(s)
}
