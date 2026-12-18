// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMemoryRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateMemoryRuleResponseBody
	GetCode() *string
	SetData(v *CreateMemoryRuleResponseBodyData) *CreateMemoryRuleResponseBody
	GetData() *CreateMemoryRuleResponseBodyData
	SetHttpStatusCode(v int32) *CreateMemoryRuleResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateMemoryRuleResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateMemoryRuleResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateMemoryRuleResponseBody
	GetSuccess() *bool
}

type CreateMemoryRuleResponseBody struct {
	// The result code of the request.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The processing result of the request.
	Data *CreateMemoryRuleResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code corresponding to the request processing result.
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
	// The unique identifier of the request. Provide this value when troubleshooting call issues.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateMemoryRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryRuleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateMemoryRuleResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateMemoryRuleResponseBody) GetData() *CreateMemoryRuleResponseBodyData {
	return s.Data
}

func (s *CreateMemoryRuleResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateMemoryRuleResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateMemoryRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateMemoryRuleResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateMemoryRuleResponseBody) SetCode(v string) *CreateMemoryRuleResponseBody {
	s.Code = &v
	return s
}

func (s *CreateMemoryRuleResponseBody) SetData(v *CreateMemoryRuleResponseBodyData) *CreateMemoryRuleResponseBody {
	s.Data = v
	return s
}

func (s *CreateMemoryRuleResponseBody) SetHttpStatusCode(v int32) *CreateMemoryRuleResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateMemoryRuleResponseBody) SetMessage(v string) *CreateMemoryRuleResponseBody {
	s.Message = &v
	return s
}

func (s *CreateMemoryRuleResponseBody) SetRequestId(v string) *CreateMemoryRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateMemoryRuleResponseBody) SetSuccess(v bool) *CreateMemoryRuleResponseBody {
	s.Success = &v
	return s
}

func (s *CreateMemoryRuleResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateMemoryRuleResponseBodyData struct {
	// The creation time in RFC 3339 format with time zone.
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
	// Indicates whether the rule is enabled.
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
	// The unique identifier of the memory rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// rule-2f5f9c5a8d0e4c3b
	RuleId *string `json:"ruleId,omitempty" xml:"ruleId,omitempty"`
	// The memory extraction strategy, which includes the strategy type and custom extraction requirements.
	//
	// This parameter is required.
	Strategy *CreateMemoryRuleResponseBodyDataStrategy `json:"strategy,omitempty" xml:"strategy,omitempty" type:"Struct"`
	// Returns all custom conditions after default values are populated. Extraction is triggered when any condition is met. This field is not returned when the system default policy is used.
	Trigger *CreateMemoryRuleResponseBodyDataTrigger `json:"trigger,omitempty" xml:"trigger,omitempty" type:"Struct"`
	// The last update time in RFC 3339 format with time zone.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-09-23T10:00:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s CreateMemoryRuleResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryRuleResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateMemoryRuleResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *CreateMemoryRuleResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *CreateMemoryRuleResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateMemoryRuleResponseBodyData) GetMemoryStoreId() *string {
	return s.MemoryStoreId
}

func (s *CreateMemoryRuleResponseBodyData) GetName() *string {
	return s.Name
}

func (s *CreateMemoryRuleResponseBodyData) GetRuleId() *string {
	return s.RuleId
}

func (s *CreateMemoryRuleResponseBodyData) GetStrategy() *CreateMemoryRuleResponseBodyDataStrategy {
	return s.Strategy
}

func (s *CreateMemoryRuleResponseBodyData) GetTrigger() *CreateMemoryRuleResponseBodyDataTrigger {
	return s.Trigger
}

func (s *CreateMemoryRuleResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *CreateMemoryRuleResponseBodyData) SetCreatedAt(v string) *CreateMemoryRuleResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *CreateMemoryRuleResponseBodyData) SetDescription(v string) *CreateMemoryRuleResponseBodyData {
	s.Description = &v
	return s
}

func (s *CreateMemoryRuleResponseBodyData) SetEnabled(v bool) *CreateMemoryRuleResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *CreateMemoryRuleResponseBodyData) SetMemoryStoreId(v string) *CreateMemoryRuleResponseBodyData {
	s.MemoryStoreId = &v
	return s
}

func (s *CreateMemoryRuleResponseBodyData) SetName(v string) *CreateMemoryRuleResponseBodyData {
	s.Name = &v
	return s
}

func (s *CreateMemoryRuleResponseBodyData) SetRuleId(v string) *CreateMemoryRuleResponseBodyData {
	s.RuleId = &v
	return s
}

func (s *CreateMemoryRuleResponseBodyData) SetStrategy(v *CreateMemoryRuleResponseBodyDataStrategy) *CreateMemoryRuleResponseBodyData {
	s.Strategy = v
	return s
}

func (s *CreateMemoryRuleResponseBodyData) SetTrigger(v *CreateMemoryRuleResponseBodyDataTrigger) *CreateMemoryRuleResponseBodyData {
	s.Trigger = v
	return s
}

func (s *CreateMemoryRuleResponseBodyData) SetUpdatedAt(v string) *CreateMemoryRuleResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *CreateMemoryRuleResponseBodyData) Validate() error {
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

type CreateMemoryRuleResponseBodyDataStrategy struct {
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

func (s CreateMemoryRuleResponseBodyDataStrategy) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryRuleResponseBodyDataStrategy) GoString() string {
	return s.String()
}

func (s *CreateMemoryRuleResponseBodyDataStrategy) GetInstruction() *string {
	return s.Instruction
}

func (s *CreateMemoryRuleResponseBodyDataStrategy) GetType() *string {
	return s.Type
}

func (s *CreateMemoryRuleResponseBodyDataStrategy) SetInstruction(v string) *CreateMemoryRuleResponseBodyDataStrategy {
	s.Instruction = &v
	return s
}

func (s *CreateMemoryRuleResponseBodyDataStrategy) SetType(v string) *CreateMemoryRuleResponseBodyDataStrategy {
	s.Type = &v
	return s
}

func (s *CreateMemoryRuleResponseBodyDataStrategy) Validate() error {
	return dara.Validate(s)
}

type CreateMemoryRuleResponseBodyDataTrigger struct {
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

func (s CreateMemoryRuleResponseBodyDataTrigger) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryRuleResponseBodyDataTrigger) GoString() string {
	return s.String()
}

func (s *CreateMemoryRuleResponseBodyDataTrigger) GetIntervalSeconds() *int32 {
	return s.IntervalSeconds
}

func (s *CreateMemoryRuleResponseBodyDataTrigger) GetMessageCount() *int32 {
	return s.MessageCount
}

func (s *CreateMemoryRuleResponseBodyDataTrigger) GetTokenCount() *int32 {
	return s.TokenCount
}

func (s *CreateMemoryRuleResponseBodyDataTrigger) SetIntervalSeconds(v int32) *CreateMemoryRuleResponseBodyDataTrigger {
	s.IntervalSeconds = &v
	return s
}

func (s *CreateMemoryRuleResponseBodyDataTrigger) SetMessageCount(v int32) *CreateMemoryRuleResponseBodyDataTrigger {
	s.MessageCount = &v
	return s
}

func (s *CreateMemoryRuleResponseBodyDataTrigger) SetTokenCount(v int32) *CreateMemoryRuleResponseBodyDataTrigger {
	s.TokenCount = &v
	return s
}

func (s *CreateMemoryRuleResponseBodyDataTrigger) Validate() error {
	return dara.Validate(s)
}
