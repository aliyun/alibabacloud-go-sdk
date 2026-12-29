// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLoopieAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateLoopieAgentRequest
	GetDescription() *string
	SetName(v string) *CreateLoopieAgentRequest
	GetName() *string
}

type CreateLoopieAgentRequest struct {
	// The description of the agent. The existing description is not updated when you repeatedly create the agent.
	//
	// example:
	//
	// AgentLoop global assistant
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The business name of the Loopie assistant. This parameter is required. Set this parameter to agentloop_bot.
	//
	// example:
	//
	// agentloop_bot
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s CreateLoopieAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLoopieAgentRequest) GoString() string {
	return s.String()
}

func (s *CreateLoopieAgentRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateLoopieAgentRequest) GetName() *string {
	return s.Name
}

func (s *CreateLoopieAgentRequest) SetDescription(v string) *CreateLoopieAgentRequest {
	s.Description = &v
	return s
}

func (s *CreateLoopieAgentRequest) SetName(v string) *CreateLoopieAgentRequest {
	s.Name = &v
	return s
}

func (s *CreateLoopieAgentRequest) Validate() error {
	return dara.Validate(s)
}
