// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelAgentChatRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentType(v string) *CancelAgentChatRequest
	GetAgentType() *string
	SetConversationId(v string) *CancelAgentChatRequest
	GetConversationId() *string
	SetExpectedTurnId(v string) *CancelAgentChatRequest
	GetExpectedTurnId() *string
}

type CancelAgentChatRequest struct {
	// The agent type. Valid values: MaxAgent (default, MaxCompute intelligent assistant) and DataAgent (data analytics agent).
	//
	// example:
	//
	// DataAgent
	AgentType *string `json:"agentType,omitempty" xml:"agentType,omitempty"`
	// The ID of the conversation to stop.
	//
	// example:
	//
	// 123456789012****#cn-shanghai#1ee04bea-0488-46b6-b85b-827e3cd37e55
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// The ID of the turn to cancel, which can be up to 128 characters in length. If you specify this parameter, only the run corresponding to this turn is canceled. This prevents accidental cancellation of newly initiated turns in the same conversation. If you do not specify this parameter, the current active run is canceled.
	//
	// example:
	//
	// 9f8e7d6c5b4a39281706f5e4d3c2b1a0
	ExpectedTurnId *string `json:"expectedTurnId,omitempty" xml:"expectedTurnId,omitempty"`
}

func (s CancelAgentChatRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelAgentChatRequest) GoString() string {
	return s.String()
}

func (s *CancelAgentChatRequest) GetAgentType() *string {
	return s.AgentType
}

func (s *CancelAgentChatRequest) GetConversationId() *string {
	return s.ConversationId
}

func (s *CancelAgentChatRequest) GetExpectedTurnId() *string {
	return s.ExpectedTurnId
}

func (s *CancelAgentChatRequest) SetAgentType(v string) *CancelAgentChatRequest {
	s.AgentType = &v
	return s
}

func (s *CancelAgentChatRequest) SetConversationId(v string) *CancelAgentChatRequest {
	s.ConversationId = &v
	return s
}

func (s *CancelAgentChatRequest) SetExpectedTurnId(v string) *CancelAgentChatRequest {
	s.ExpectedTurnId = &v
	return s
}

func (s *CancelAgentChatRequest) Validate() error {
	return dara.Validate(s)
}
