// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLoopieAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCreatedAt(v string) *GetLoopieAgentResponseBody
	GetCreatedAt() *string
	SetDescription(v string) *GetLoopieAgentResponseBody
	GetDescription() *string
	SetName(v string) *GetLoopieAgentResponseBody
	GetName() *string
	SetRequestId(v string) *GetLoopieAgentResponseBody
	GetRequestId() *string
	SetUpdatedAt(v string) *GetLoopieAgentResponseBody
	GetUpdatedAt() *string
	SetUserId(v string) *GetLoopieAgentResponseBody
	GetUserId() *string
}

type GetLoopieAgentResponseBody struct {
	// The time when the agent was created. This field is omitted if the creation time is not recorded.
	//
	// example:
	//
	// 2026-12-01T08:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The current description of the agent.
	//
	// example:
	//
	// AgentLoop global assistant
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The business name of the Loopie assistant. This name is used when creating a session.
	//
	// example:
	//
	// agentloop_bot
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 7B6B5D4C-3F28-4AE2-9BCF-98B4A7A3C211
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The time when the agent was last updated. This field is omitted if the update time is not recorded.
	//
	// example:
	//
	// 2026-12-01T09:00:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The ID of the Alibaba Cloud account to which the agent belongs.
	//
	// example:
	//
	// 1234567890123456
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s GetLoopieAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetLoopieAgentResponseBody) GoString() string {
	return s.String()
}

func (s *GetLoopieAgentResponseBody) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetLoopieAgentResponseBody) GetDescription() *string {
	return s.Description
}

func (s *GetLoopieAgentResponseBody) GetName() *string {
	return s.Name
}

func (s *GetLoopieAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetLoopieAgentResponseBody) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetLoopieAgentResponseBody) GetUserId() *string {
	return s.UserId
}

func (s *GetLoopieAgentResponseBody) SetCreatedAt(v string) *GetLoopieAgentResponseBody {
	s.CreatedAt = &v
	return s
}

func (s *GetLoopieAgentResponseBody) SetDescription(v string) *GetLoopieAgentResponseBody {
	s.Description = &v
	return s
}

func (s *GetLoopieAgentResponseBody) SetName(v string) *GetLoopieAgentResponseBody {
	s.Name = &v
	return s
}

func (s *GetLoopieAgentResponseBody) SetRequestId(v string) *GetLoopieAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetLoopieAgentResponseBody) SetUpdatedAt(v string) *GetLoopieAgentResponseBody {
	s.UpdatedAt = &v
	return s
}

func (s *GetLoopieAgentResponseBody) SetUserId(v string) *GetLoopieAgentResponseBody {
	s.UserId = &v
	return s
}

func (s *GetLoopieAgentResponseBody) Validate() error {
	return dara.Validate(s)
}
