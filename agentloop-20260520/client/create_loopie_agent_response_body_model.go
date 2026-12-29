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
	// The time when the agent was created. This field may be omitted in the creation response. You can call GetLoopieAgent to query it.
	//
	// example:
	//
	// 2026-12-01T08:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The description submitted in the current request. After a repeated creation, you can call GetLoopieAgent to query the saved description.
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
	// The time when the agent was last updated. This field may be omitted in the creation response. You can call GetLoopieAgent to query it.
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
