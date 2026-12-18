// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateMemoryRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UpdateMemoryRuleRequestBody) *UpdateMemoryRuleRequest
	GetBody() *UpdateMemoryRuleRequestBody
}

type UpdateMemoryRuleRequest struct {
	// The request body for this operation.
	//
	// This parameter is required.
	Body *UpdateMemoryRuleRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s UpdateMemoryRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateMemoryRuleRequest) GoString() string {
	return s.String()
}

func (s *UpdateMemoryRuleRequest) GetBody() *UpdateMemoryRuleRequestBody {
	return s.Body
}

func (s *UpdateMemoryRuleRequest) SetBody(v *UpdateMemoryRuleRequestBody) *UpdateMemoryRuleRequest {
	s.Body = v
	return s
}

func (s *UpdateMemoryRuleRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateMemoryRuleRequestBody struct {
	// The description of the memory rule. The description can be up to 1,024 characters in length.
	//
	// example:
	//
	// Extract long-term preferences explicitly expressed by the user
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Specifies whether the rule is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name of the memory rule. The name must be 1 to 128 characters in length.
	//
	// example:
	//
	// Long-term preferences
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The memory extraction strategy, including the strategy type and custom extraction requirements.
	Strategy *UpdateMemoryRuleRequestBodyStrategy `json:"strategy,omitempty" xml:"strategy,omitempty" type:"Struct"`
	// If omitted, the original configuration is retained. If an object is passed, the original configuration is completely replaced. Missing conditions are filled with the default values of 6 messages, 5,000 tokens, and 20 seconds. Extraction is triggered when any condition is met. If an empty object {} is passed, the system default strategy is restored.
	//
	// if can be null:
	// false
	Trigger *UpdateMemoryRuleRequestBodyTrigger `json:"trigger,omitempty" xml:"trigger,omitempty" type:"Struct"`
}

func (s UpdateMemoryRuleRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateMemoryRuleRequestBody) GoString() string {
	return s.String()
}

func (s *UpdateMemoryRuleRequestBody) GetDescription() *string {
	return s.Description
}

func (s *UpdateMemoryRuleRequestBody) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateMemoryRuleRequestBody) GetName() *string {
	return s.Name
}

func (s *UpdateMemoryRuleRequestBody) GetStrategy() *UpdateMemoryRuleRequestBodyStrategy {
	return s.Strategy
}

func (s *UpdateMemoryRuleRequestBody) GetTrigger() *UpdateMemoryRuleRequestBodyTrigger {
	return s.Trigger
}

func (s *UpdateMemoryRuleRequestBody) SetDescription(v string) *UpdateMemoryRuleRequestBody {
	s.Description = &v
	return s
}

func (s *UpdateMemoryRuleRequestBody) SetEnabled(v bool) *UpdateMemoryRuleRequestBody {
	s.Enabled = &v
	return s
}

func (s *UpdateMemoryRuleRequestBody) SetName(v string) *UpdateMemoryRuleRequestBody {
	s.Name = &v
	return s
}

func (s *UpdateMemoryRuleRequestBody) SetStrategy(v *UpdateMemoryRuleRequestBodyStrategy) *UpdateMemoryRuleRequestBody {
	s.Strategy = v
	return s
}

func (s *UpdateMemoryRuleRequestBody) SetTrigger(v *UpdateMemoryRuleRequestBodyTrigger) *UpdateMemoryRuleRequestBody {
	s.Trigger = v
	return s
}

func (s *UpdateMemoryRuleRequestBody) Validate() error {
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

type UpdateMemoryRuleRequestBodyStrategy struct {
	// The extraction requirements to update. If omitted, the original value is retained. If an empty string is provided, the value is cleared. The auto type does not support non-empty instructions. When switching to auto, you must clear existing instructions.
	//
	// example:
	//
	// Retain only long-term preferences explicitly expressed by the user
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty"`
	// The type of the memory extraction strategy. Valid values: auto (automatic extraction, which currently generates semantic memories), semantic (semantic memory), skill (skill memory), user_profile (user preference), and session_summary (session summary).
	//
	// example:
	//
	// auto
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateMemoryRuleRequestBodyStrategy) String() string {
	return dara.Prettify(s)
}

func (s UpdateMemoryRuleRequestBodyStrategy) GoString() string {
	return s.String()
}

func (s *UpdateMemoryRuleRequestBodyStrategy) GetInstruction() *string {
	return s.Instruction
}

func (s *UpdateMemoryRuleRequestBodyStrategy) GetType() *string {
	return s.Type
}

func (s *UpdateMemoryRuleRequestBodyStrategy) SetInstruction(v string) *UpdateMemoryRuleRequestBodyStrategy {
	s.Instruction = &v
	return s
}

func (s *UpdateMemoryRuleRequestBodyStrategy) SetType(v string) *UpdateMemoryRuleRequestBodyStrategy {
	s.Type = &v
	return s
}

func (s *UpdateMemoryRuleRequestBodyStrategy) Validate() error {
	return dara.Validate(s)
}

type UpdateMemoryRuleRequestBodyTrigger struct {
	// The time interval after which extraction is triggered. Timing starts when the server receives the earliest message to be extracted in the same session. Subsequent messages do not reset the timer. Extraction is not triggered if there are no messages to be extracted. Unit: seconds. Valid values: 10 to 3,000. Default value: 20.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// 60
	IntervalSeconds *int32 `json:"intervalSeconds,omitempty" xml:"intervalSeconds,omitempty"`
	// The threshold for the cumulative number of messages to be extracted in the same session. Each message is counted once, regardless of the role and message type. Valid values: 1 to 50. Default value: 6.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// 5
	MessageCount *int32 `json:"messageCount,omitempty" xml:"messageCount,omitempty"`
	// The threshold for the cumulative number of tokens in the text of messages to be extracted in the same session. Valid values: 100 to 500,000. Default value: 5,000.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// 1024
	TokenCount *int32 `json:"tokenCount,omitempty" xml:"tokenCount,omitempty"`
}

func (s UpdateMemoryRuleRequestBodyTrigger) String() string {
	return dara.Prettify(s)
}

func (s UpdateMemoryRuleRequestBodyTrigger) GoString() string {
	return s.String()
}

func (s *UpdateMemoryRuleRequestBodyTrigger) GetIntervalSeconds() *int32 {
	return s.IntervalSeconds
}

func (s *UpdateMemoryRuleRequestBodyTrigger) GetMessageCount() *int32 {
	return s.MessageCount
}

func (s *UpdateMemoryRuleRequestBodyTrigger) GetTokenCount() *int32 {
	return s.TokenCount
}

func (s *UpdateMemoryRuleRequestBodyTrigger) SetIntervalSeconds(v int32) *UpdateMemoryRuleRequestBodyTrigger {
	s.IntervalSeconds = &v
	return s
}

func (s *UpdateMemoryRuleRequestBodyTrigger) SetMessageCount(v int32) *UpdateMemoryRuleRequestBodyTrigger {
	s.MessageCount = &v
	return s
}

func (s *UpdateMemoryRuleRequestBodyTrigger) SetTokenCount(v int32) *UpdateMemoryRuleRequestBodyTrigger {
	s.TokenCount = &v
	return s
}

func (s *UpdateMemoryRuleRequestBodyTrigger) Validate() error {
	return dara.Validate(s)
}
