// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMemoryRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CreateMemoryRuleRequestBody) *CreateMemoryRuleRequest
	GetBody() *CreateMemoryRuleRequestBody
}

type CreateMemoryRuleRequest struct {
	// The request body for this operation.
	//
	// This parameter is required.
	Body *CreateMemoryRuleRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s CreateMemoryRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryRuleRequest) GoString() string {
	return s.String()
}

func (s *CreateMemoryRuleRequest) GetBody() *CreateMemoryRuleRequestBody {
	return s.Body
}

func (s *CreateMemoryRuleRequest) SetBody(v *CreateMemoryRuleRequestBody) *CreateMemoryRuleRequest {
	s.Body = v
	return s
}

func (s *CreateMemoryRuleRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateMemoryRuleRequestBody struct {
	// The description of the memory rule. The description can be up to 1,024 characters in length.
	//
	// example:
	//
	// Extract long-term preferences explicitly expressed by the user
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Specifies whether the rule is enabled. If this parameter is omitted during creation, the default value is true.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name of the memory rule. The name must be 1 to 128 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Long-term preferences
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The memory extraction strategy, which includes the strategy type and custom extraction requirements.
	//
	// This parameter is required.
	Strategy *CreateMemoryRuleRequestBodyStrategy `json:"strategy,omitempty" xml:"strategy,omitempty" type:"Struct"`
	// If this parameter is omitted or an empty object {} is passed, the system default strategy is used. For a non-empty object, missing conditions are filled with default values (6 messages, 5,000 tokens, and 20 seconds). Extraction is triggered when any condition is met.
	//
	// if can be null:
	// false
	Trigger *CreateMemoryRuleRequestBodyTrigger `json:"trigger,omitempty" xml:"trigger,omitempty" type:"Struct"`
}

func (s CreateMemoryRuleRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryRuleRequestBody) GoString() string {
	return s.String()
}

func (s *CreateMemoryRuleRequestBody) GetDescription() *string {
	return s.Description
}

func (s *CreateMemoryRuleRequestBody) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateMemoryRuleRequestBody) GetName() *string {
	return s.Name
}

func (s *CreateMemoryRuleRequestBody) GetStrategy() *CreateMemoryRuleRequestBodyStrategy {
	return s.Strategy
}

func (s *CreateMemoryRuleRequestBody) GetTrigger() *CreateMemoryRuleRequestBodyTrigger {
	return s.Trigger
}

func (s *CreateMemoryRuleRequestBody) SetDescription(v string) *CreateMemoryRuleRequestBody {
	s.Description = &v
	return s
}

func (s *CreateMemoryRuleRequestBody) SetEnabled(v bool) *CreateMemoryRuleRequestBody {
	s.Enabled = &v
	return s
}

func (s *CreateMemoryRuleRequestBody) SetName(v string) *CreateMemoryRuleRequestBody {
	s.Name = &v
	return s
}

func (s *CreateMemoryRuleRequestBody) SetStrategy(v *CreateMemoryRuleRequestBodyStrategy) *CreateMemoryRuleRequestBody {
	s.Strategy = v
	return s
}

func (s *CreateMemoryRuleRequestBody) SetTrigger(v *CreateMemoryRuleRequestBodyTrigger) *CreateMemoryRuleRequestBody {
	s.Trigger = v
	return s
}

func (s *CreateMemoryRuleRequestBody) Validate() error {
	if s.Strategy != nil {
		if err := s.Strategy.Validate(); err != nil {
			return err
		}
	}
	if s.Trigger != nil {
		if err := s.Trigger.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateMemoryRuleRequestBodyStrategy struct {
	// The custom extraction requirements used to restrict the content to be retained. If a conflict occurs with the extraction instructions of the memory store, the settings of this rule prevail. The auto type does not support non-empty instructions.
	//
	// example:
	//
	// Retain only long-term preferences explicitly expressed by the user
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty"`
	// The type of the memory extraction strategy. Valid values: auto (automatic extraction, which currently generates semantic memories), semantic (semantic memory), skill (skill memory), user_profile (user preference), and session_summary (session summary).
	//
	// This parameter is required.
	//
	// example:
	//
	// auto
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateMemoryRuleRequestBodyStrategy) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryRuleRequestBodyStrategy) GoString() string {
	return s.String()
}

func (s *CreateMemoryRuleRequestBodyStrategy) GetInstruction() *string {
	return s.Instruction
}

func (s *CreateMemoryRuleRequestBodyStrategy) GetType() *string {
	return s.Type
}

func (s *CreateMemoryRuleRequestBodyStrategy) SetInstruction(v string) *CreateMemoryRuleRequestBodyStrategy {
	s.Instruction = &v
	return s
}

func (s *CreateMemoryRuleRequestBodyStrategy) SetType(v string) *CreateMemoryRuleRequestBodyStrategy {
	s.Type = &v
	return s
}

func (s *CreateMemoryRuleRequestBodyStrategy) Validate() error {
	return dara.Validate(s)
}

type CreateMemoryRuleRequestBodyTrigger struct {
	// Timing starts when the server receives the earliest pending message in the same session, and extraction is triggered when the specified interval is reached. Subsequent messages do not reset the timer. Extraction is not triggered when there are no pending messages. Unit: seconds. Valid values: 10 to 3,000. Default value: 20.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// 60
	IntervalSeconds *int32 `json:"intervalSeconds,omitempty" xml:"intervalSeconds,omitempty"`
	// Extraction is triggered when the cumulative number of pending messages in the same session reaches this threshold. Each message is counted once, regardless of the role and message type. Valid values: 1 to 50. Default value: 6.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// 5
	MessageCount *int32 `json:"messageCount,omitempty" xml:"messageCount,omitempty"`
	// Extraction is triggered when the cumulative number of tokens in the text of pending messages in the same session reaches this threshold. Valid values: 100 to 500,000. Default value: 5,000.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// 1024
	TokenCount *int32 `json:"tokenCount,omitempty" xml:"tokenCount,omitempty"`
}

func (s CreateMemoryRuleRequestBodyTrigger) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryRuleRequestBodyTrigger) GoString() string {
	return s.String()
}

func (s *CreateMemoryRuleRequestBodyTrigger) GetIntervalSeconds() *int32 {
	return s.IntervalSeconds
}

func (s *CreateMemoryRuleRequestBodyTrigger) GetMessageCount() *int32 {
	return s.MessageCount
}

func (s *CreateMemoryRuleRequestBodyTrigger) GetTokenCount() *int32 {
	return s.TokenCount
}

func (s *CreateMemoryRuleRequestBodyTrigger) SetIntervalSeconds(v int32) *CreateMemoryRuleRequestBodyTrigger {
	s.IntervalSeconds = &v
	return s
}

func (s *CreateMemoryRuleRequestBodyTrigger) SetMessageCount(v int32) *CreateMemoryRuleRequestBodyTrigger {
	s.MessageCount = &v
	return s
}

func (s *CreateMemoryRuleRequestBodyTrigger) SetTokenCount(v int32) *CreateMemoryRuleRequestBodyTrigger {
	s.TokenCount = &v
	return s
}

func (s *CreateMemoryRuleRequestBodyTrigger) Validate() error {
	return dara.Validate(s)
}
