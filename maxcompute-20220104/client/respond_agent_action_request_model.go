// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRespondAgentActionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetActionId(v string) *RespondAgentActionRequest
	GetActionId() *string
	SetActionKind(v string) *RespondAgentActionRequest
	GetActionKind() *string
	SetAgentType(v string) *RespondAgentActionRequest
	GetAgentType() *string
	SetConversationId(v string) *RespondAgentActionRequest
	GetConversationId() *string
	SetDecision(v string) *RespondAgentActionRequest
	GetDecision() *string
	SetFreeText(v string) *RespondAgentActionRequest
	GetFreeText() *string
	SetOptionIds(v []*string) *RespondAgentActionRequest
	GetOptionIds() []*string
	SetResponseText(v string) *RespondAgentActionRequest
	GetResponseText() *string
}

type RespondAgentActionRequest struct {
	// The ID of the action to respond to. This value is obtained from the action_id field of the action event in the ChatSse event stream.
	//
	// This parameter is required.
	//
	// example:
	//
	// exec:01J5ZKQ8M7N2P4R6T8V0W2X4Y6
	ActionId *string `json:"actionId,omitempty" xml:"actionId,omitempty"`
	// The action type. Valid values: exec (command execution approval), plugin (plugin operation approval), and question (clarification question). If this parameter is not specified, the type is inferred from the prefix of the actionId.
	//
	// example:
	//
	// exec
	ActionKind *string `json:"actionKind,omitempty" xml:"actionKind,omitempty"`
	// The agent type. Valid values: MaxAgent (default, MaxCompute intelligent assistant) and DataAgent (data analytics agent).
	//
	// example:
	//
	// DataAgent
	AgentType *string `json:"agentType,omitempty" xml:"agentType,omitempty"`
	// The conversation ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456789012****#cn-shanghai#1ee04bea-0488-46b6-b85b-827e3cd37e55
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// The approval decision. This parameter is required for approval actions. Valid values: allow-once (allows the action this time) and deny (rejects the action). The value allow-always is not accepted. This field is ignored for question actions. Use optionIds and freeText to answer questions instead.
	//
	// This parameter is required.
	//
	// example:
	//
	// allow-once
	Decision *string `json:"decision,omitempty" xml:"decision,omitempty"`
	// The free-text answer for question actions. The maximum length is 2,048 characters. This parameter is accepted only when the question allows free-text answers.
	//
	// example:
	//
	// Analyze the data for the last 30 days
	FreeText *string `json:"freeText,omitempty" xml:"freeText,omitempty"`
	// The list of option IDs for question actions. A maximum of six options are allowed. For single-choice questions, a maximum of one option is allowed. You can specify zero options, but you must provide a non-empty freeText value in this case.
	OptionIds []*string `json:"optionIds,omitempty" xml:"optionIds,omitempty" type:"Repeated"`
	// A reserved field. The server does not consume this field.
	//
	// example:
	//
	// Supplementary description
	ResponseText *string `json:"responseText,omitempty" xml:"responseText,omitempty"`
}

func (s RespondAgentActionRequest) String() string {
	return dara.Prettify(s)
}

func (s RespondAgentActionRequest) GoString() string {
	return s.String()
}

func (s *RespondAgentActionRequest) GetActionId() *string {
	return s.ActionId
}

func (s *RespondAgentActionRequest) GetActionKind() *string {
	return s.ActionKind
}

func (s *RespondAgentActionRequest) GetAgentType() *string {
	return s.AgentType
}

func (s *RespondAgentActionRequest) GetConversationId() *string {
	return s.ConversationId
}

func (s *RespondAgentActionRequest) GetDecision() *string {
	return s.Decision
}

func (s *RespondAgentActionRequest) GetFreeText() *string {
	return s.FreeText
}

func (s *RespondAgentActionRequest) GetOptionIds() []*string {
	return s.OptionIds
}

func (s *RespondAgentActionRequest) GetResponseText() *string {
	return s.ResponseText
}

func (s *RespondAgentActionRequest) SetActionId(v string) *RespondAgentActionRequest {
	s.ActionId = &v
	return s
}

func (s *RespondAgentActionRequest) SetActionKind(v string) *RespondAgentActionRequest {
	s.ActionKind = &v
	return s
}

func (s *RespondAgentActionRequest) SetAgentType(v string) *RespondAgentActionRequest {
	s.AgentType = &v
	return s
}

func (s *RespondAgentActionRequest) SetConversationId(v string) *RespondAgentActionRequest {
	s.ConversationId = &v
	return s
}

func (s *RespondAgentActionRequest) SetDecision(v string) *RespondAgentActionRequest {
	s.Decision = &v
	return s
}

func (s *RespondAgentActionRequest) SetFreeText(v string) *RespondAgentActionRequest {
	s.FreeText = &v
	return s
}

func (s *RespondAgentActionRequest) SetOptionIds(v []*string) *RespondAgentActionRequest {
	s.OptionIds = v
	return s
}

func (s *RespondAgentActionRequest) SetResponseText(v string) *RespondAgentActionRequest {
	s.ResponseText = &v
	return s
}

func (s *RespondAgentActionRequest) Validate() error {
	return dara.Validate(s)
}
