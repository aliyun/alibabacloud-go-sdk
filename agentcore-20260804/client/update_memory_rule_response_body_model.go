// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateMemoryRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateMemoryRuleResponseBody
	GetCode() *string
	SetData(v *UpdateMemoryRuleResponseBodyData) *UpdateMemoryRuleResponseBody
	GetData() *UpdateMemoryRuleResponseBodyData
	SetHttpStatusCode(v int32) *UpdateMemoryRuleResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateMemoryRuleResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateMemoryRuleResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateMemoryRuleResponseBody
	GetSuccess() *bool
}

type UpdateMemoryRuleResponseBody struct {
	// The code returned for the request.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The processing result of the request.
	Data *UpdateMemoryRuleResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code returned for the request.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The description of the request processing result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request. Provide this value when troubleshooting API call issues.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request was successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UpdateMemoryRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateMemoryRuleResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateMemoryRuleResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateMemoryRuleResponseBody) GetData() *UpdateMemoryRuleResponseBodyData {
	return s.Data
}

func (s *UpdateMemoryRuleResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateMemoryRuleResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateMemoryRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateMemoryRuleResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateMemoryRuleResponseBody) SetCode(v string) *UpdateMemoryRuleResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateMemoryRuleResponseBody) SetData(v *UpdateMemoryRuleResponseBodyData) *UpdateMemoryRuleResponseBody {
	s.Data = v
	return s
}

func (s *UpdateMemoryRuleResponseBody) SetHttpStatusCode(v int32) *UpdateMemoryRuleResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateMemoryRuleResponseBody) SetMessage(v string) *UpdateMemoryRuleResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateMemoryRuleResponseBody) SetRequestId(v string) *UpdateMemoryRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateMemoryRuleResponseBody) SetSuccess(v bool) *UpdateMemoryRuleResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateMemoryRuleResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateMemoryRuleResponseBodyData struct {
	// The creation time in RFC 3339 format with a time zone.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-09-23T10:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The description of the memory rule. The description can be up to 1,024 characters in length.
	//
	// example:
	//
	// Extract long-term preferences explicitly expressed by the user
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Specifies whether the rule is enabled.
	//
	// This parameter is required.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The unique identifier of the memory store.
	//
	// This parameter is required.
	//
	// example:
	//
	// ms-2f5f9c5a8d0e4c3b
	MemoryStoreId *string `json:"memoryStoreId,omitempty" xml:"memoryStoreId,omitempty"`
	// The name of the memory rule. The name must be 1 to 128 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Long-term preferences
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The unique ID of the memory rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// rule-2f5f9c5a8d0e4c3b
	RuleId *string `json:"ruleId,omitempty" xml:"ruleId,omitempty"`
	// The memory extraction strategy, including the strategy type and custom extraction requirements.
	//
	// This parameter is required.
	Strategy *UpdateMemoryRuleResponseBodyDataStrategy `json:"strategy,omitempty" xml:"strategy,omitempty" type:"Struct"`
	// The custom conditions returned after default values are populated. Extraction is triggered when any condition is met. This field is not returned when the system default policy is used.
	Trigger *UpdateMemoryRuleResponseBodyDataTrigger `json:"trigger,omitempty" xml:"trigger,omitempty" type:"Struct"`
	// The last update time in RFC 3339 format with a time zone.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-09-23T10:00:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s UpdateMemoryRuleResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateMemoryRuleResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateMemoryRuleResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *UpdateMemoryRuleResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *UpdateMemoryRuleResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateMemoryRuleResponseBodyData) GetMemoryStoreId() *string {
	return s.MemoryStoreId
}

func (s *UpdateMemoryRuleResponseBodyData) GetName() *string {
	return s.Name
}

func (s *UpdateMemoryRuleResponseBodyData) GetRuleId() *string {
	return s.RuleId
}

func (s *UpdateMemoryRuleResponseBodyData) GetStrategy() *UpdateMemoryRuleResponseBodyDataStrategy {
	return s.Strategy
}

func (s *UpdateMemoryRuleResponseBodyData) GetTrigger() *UpdateMemoryRuleResponseBodyDataTrigger {
	return s.Trigger
}

func (s *UpdateMemoryRuleResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *UpdateMemoryRuleResponseBodyData) SetCreatedAt(v string) *UpdateMemoryRuleResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *UpdateMemoryRuleResponseBodyData) SetDescription(v string) *UpdateMemoryRuleResponseBodyData {
	s.Description = &v
	return s
}

func (s *UpdateMemoryRuleResponseBodyData) SetEnabled(v bool) *UpdateMemoryRuleResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *UpdateMemoryRuleResponseBodyData) SetMemoryStoreId(v string) *UpdateMemoryRuleResponseBodyData {
	s.MemoryStoreId = &v
	return s
}

func (s *UpdateMemoryRuleResponseBodyData) SetName(v string) *UpdateMemoryRuleResponseBodyData {
	s.Name = &v
	return s
}

func (s *UpdateMemoryRuleResponseBodyData) SetRuleId(v string) *UpdateMemoryRuleResponseBodyData {
	s.RuleId = &v
	return s
}

func (s *UpdateMemoryRuleResponseBodyData) SetStrategy(v *UpdateMemoryRuleResponseBodyDataStrategy) *UpdateMemoryRuleResponseBodyData {
	s.Strategy = v
	return s
}

func (s *UpdateMemoryRuleResponseBodyData) SetTrigger(v *UpdateMemoryRuleResponseBodyDataTrigger) *UpdateMemoryRuleResponseBodyData {
	s.Trigger = v
	return s
}

func (s *UpdateMemoryRuleResponseBodyData) SetUpdatedAt(v string) *UpdateMemoryRuleResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *UpdateMemoryRuleResponseBodyData) Validate() error {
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

type UpdateMemoryRuleResponseBodyDataStrategy struct {
	// The custom extraction requirements used to limit the content to be retained. If a conflict occurs with the memory store extraction instruction, this rule takes precedence. Non-empty instructions are not supported for the auto type.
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

func (s UpdateMemoryRuleResponseBodyDataStrategy) String() string {
	return dara.Prettify(s)
}

func (s UpdateMemoryRuleResponseBodyDataStrategy) GoString() string {
	return s.String()
}

func (s *UpdateMemoryRuleResponseBodyDataStrategy) GetInstruction() *string {
	return s.Instruction
}

func (s *UpdateMemoryRuleResponseBodyDataStrategy) GetType() *string {
	return s.Type
}

func (s *UpdateMemoryRuleResponseBodyDataStrategy) SetInstruction(v string) *UpdateMemoryRuleResponseBodyDataStrategy {
	s.Instruction = &v
	return s
}

func (s *UpdateMemoryRuleResponseBodyDataStrategy) SetType(v string) *UpdateMemoryRuleResponseBodyDataStrategy {
	s.Type = &v
	return s
}

func (s *UpdateMemoryRuleResponseBodyDataStrategy) Validate() error {
	return dara.Validate(s)
}

type UpdateMemoryRuleResponseBodyDataTrigger struct {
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

func (s UpdateMemoryRuleResponseBodyDataTrigger) String() string {
	return dara.Prettify(s)
}

func (s UpdateMemoryRuleResponseBodyDataTrigger) GoString() string {
	return s.String()
}

func (s *UpdateMemoryRuleResponseBodyDataTrigger) GetIntervalSeconds() *int32 {
	return s.IntervalSeconds
}

func (s *UpdateMemoryRuleResponseBodyDataTrigger) GetMessageCount() *int32 {
	return s.MessageCount
}

func (s *UpdateMemoryRuleResponseBodyDataTrigger) GetTokenCount() *int32 {
	return s.TokenCount
}

func (s *UpdateMemoryRuleResponseBodyDataTrigger) SetIntervalSeconds(v int32) *UpdateMemoryRuleResponseBodyDataTrigger {
	s.IntervalSeconds = &v
	return s
}

func (s *UpdateMemoryRuleResponseBodyDataTrigger) SetMessageCount(v int32) *UpdateMemoryRuleResponseBodyDataTrigger {
	s.MessageCount = &v
	return s
}

func (s *UpdateMemoryRuleResponseBodyDataTrigger) SetTokenCount(v int32) *UpdateMemoryRuleResponseBodyDataTrigger {
	s.TokenCount = &v
	return s
}

func (s *UpdateMemoryRuleResponseBodyDataTrigger) Validate() error {
	return dara.Validate(s)
}
