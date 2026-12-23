// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLoopieAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCreatedAt(v string) *CreateLoopieAgentResponseBody
	GetCreatedAt() *string
	SetDescription(v string) *CreateLoopieAgentResponseBody
	GetDescription() *string
	SetName(v string) *CreateLoopieAgentResponseBody
	GetName() *string
	SetRequestId(v string) *CreateLoopieAgentResponseBody
	GetRequestId() *string
	SetUpdatedAt(v string) *CreateLoopieAgentResponseBody
	GetUpdatedAt() *string
	SetUserId(v string) *CreateLoopieAgentResponseBody
	GetUserId() *string
}

type CreateLoopieAgentResponseBody struct {
	// example:
	//
	// 2026-12-01T08:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// example:
	//
	// AgentLoop 全局助手
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// example:
	//
	// agentloop_bot
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// example:
	//
	// 7B6B5D4C-3F28-4AE2-9BCF-98B4A7A3C211
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// example:
	//
	// 2026-12-01T09:00:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// example:
	//
	// 1234567890123456
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s CreateLoopieAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateLoopieAgentResponseBody) GoString() string {
	return s.String()
}

func (s *CreateLoopieAgentResponseBody) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *CreateLoopieAgentResponseBody) GetDescription() *string {
	return s.Description
}

func (s *CreateLoopieAgentResponseBody) GetName() *string {
	return s.Name
}

func (s *CreateLoopieAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateLoopieAgentResponseBody) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *CreateLoopieAgentResponseBody) GetUserId() *string {
	return s.UserId
}

func (s *CreateLoopieAgentResponseBody) SetCreatedAt(v string) *CreateLoopieAgentResponseBody {
	s.CreatedAt = &v
	return s
}

func (s *CreateLoopieAgentResponseBody) SetDescription(v string) *CreateLoopieAgentResponseBody {
	s.Description = &v
	return s
}

func (s *CreateLoopieAgentResponseBody) SetName(v string) *CreateLoopieAgentResponseBody {
	s.Name = &v
	return s
}

func (s *CreateLoopieAgentResponseBody) SetRequestId(v string) *CreateLoopieAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateLoopieAgentResponseBody) SetUpdatedAt(v string) *CreateLoopieAgentResponseBody {
	s.UpdatedAt = &v
	return s
}

func (s *CreateLoopieAgentResponseBody) SetUserId(v string) *CreateLoopieAgentResponseBody {
	s.UserId = &v
	return s
}

func (s *CreateLoopieAgentResponseBody) Validate() error {
	return dara.Validate(s)
}
