// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMemoryRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetMemoryRuleResponseBody
	GetCode() *string
	SetData(v *GetMemoryRuleResponseBodyData) *GetMemoryRuleResponseBody
	GetData() *GetMemoryRuleResponseBodyData
	SetHttpStatusCode(v int32) *GetMemoryRuleResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetMemoryRuleResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetMemoryRuleResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetMemoryRuleResponseBody
	GetSuccess() *bool
}

type GetMemoryRuleResponseBody struct {
	// The code of the request processing result.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The processing result of the request.
	Data *GetMemoryRuleResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the request. You can provide this value for troubleshooting.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetMemoryRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMemoryRuleResponseBody) GoString() string {
	return s.String()
}

func (s *GetMemoryRuleResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetMemoryRuleResponseBody) GetData() *GetMemoryRuleResponseBodyData {
	return s.Data
}

func (s *GetMemoryRuleResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetMemoryRuleResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetMemoryRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMemoryRuleResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetMemoryRuleResponseBody) SetCode(v string) *GetMemoryRuleResponseBody {
	s.Code = &v
	return s
}

func (s *GetMemoryRuleResponseBody) SetData(v *GetMemoryRuleResponseBodyData) *GetMemoryRuleResponseBody {
	s.Data = v
	return s
}

func (s *GetMemoryRuleResponseBody) SetHttpStatusCode(v int32) *GetMemoryRuleResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetMemoryRuleResponseBody) SetMessage(v string) *GetMemoryRuleResponseBody {
	s.Message = &v
	return s
}

func (s *GetMemoryRuleResponseBody) SetRequestId(v string) *GetMemoryRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMemoryRuleResponseBody) SetSuccess(v bool) *GetMemoryRuleResponseBody {
	s.Success = &v
	return s
}

func (s *GetMemoryRuleResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMemoryRuleResponseBodyData struct {
	// The time when the rule was created. The time is in RFC 3339 format with time zone information.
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
	// The number of failed tasks corresponding to the rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	FailedTaskCount *int64 `json:"failedTaskCount,omitempty" xml:"failedTaskCount,omitempty"`
	// The start time of the latest task. The time is in RFC 3339 format with time zone information.
	//
	// example:
	//
	// 2026-09-23T10:00:00Z
	LastExecutedAt *string `json:"lastExecutedAt,omitempty" xml:"lastExecutedAt,omitempty"`
	// The ID of the latest task for the rule.
	//
	// example:
	//
	// task-2f5f9c5a8d0e4c3b
	LastTaskId *string `json:"lastTaskId,omitempty" xml:"lastTaskId,omitempty"`
	// The execution status of the latest task for the rule.
	//
	// example:
	//
	// SUCCEEDED
	LastTaskStatus *string `json:"lastTaskStatus,omitempty" xml:"lastTaskStatus,omitempty"`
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
	// The memory extraction strategy, including the strategy type and custom extraction requirements.
	//
	// This parameter is required.
	Strategy *GetMemoryRuleResponseBodyDataStrategy `json:"strategy,omitempty" xml:"strategy,omitempty" type:"Struct"`
	// The number of successful tasks corresponding to the rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	SucceededTaskCount *int64 `json:"succeededTaskCount,omitempty" xml:"succeededTaskCount,omitempty"`
	// The total number of tasks corresponding to the rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3
	TaskCount *int64 `json:"taskCount,omitempty" xml:"taskCount,omitempty"`
	// Returns all custom conditions with default values populated. Extraction is triggered when any condition is met. This field is not returned when the system default strategy is used.
	Trigger *GetMemoryRuleResponseBodyDataTrigger `json:"trigger,omitempty" xml:"trigger,omitempty" type:"Struct"`
	// The time when the rule was last updated. The time is in RFC 3339 format with time zone information.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-09-23T10:00:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s GetMemoryRuleResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMemoryRuleResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMemoryRuleResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetMemoryRuleResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *GetMemoryRuleResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetMemoryRuleResponseBodyData) GetFailedTaskCount() *int64 {
	return s.FailedTaskCount
}

func (s *GetMemoryRuleResponseBodyData) GetLastExecutedAt() *string {
	return s.LastExecutedAt
}

func (s *GetMemoryRuleResponseBodyData) GetLastTaskId() *string {
	return s.LastTaskId
}

func (s *GetMemoryRuleResponseBodyData) GetLastTaskStatus() *string {
	return s.LastTaskStatus
}

func (s *GetMemoryRuleResponseBodyData) GetMemoryStoreId() *string {
	return s.MemoryStoreId
}

func (s *GetMemoryRuleResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetMemoryRuleResponseBodyData) GetRuleId() *string {
	return s.RuleId
}

func (s *GetMemoryRuleResponseBodyData) GetStrategy() *GetMemoryRuleResponseBodyDataStrategy {
	return s.Strategy
}

func (s *GetMemoryRuleResponseBodyData) GetSucceededTaskCount() *int64 {
	return s.SucceededTaskCount
}

func (s *GetMemoryRuleResponseBodyData) GetTaskCount() *int64 {
	return s.TaskCount
}

func (s *GetMemoryRuleResponseBodyData) GetTrigger() *GetMemoryRuleResponseBodyDataTrigger {
	return s.Trigger
}

func (s *GetMemoryRuleResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetMemoryRuleResponseBodyData) SetCreatedAt(v string) *GetMemoryRuleResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetDescription(v string) *GetMemoryRuleResponseBodyData {
	s.Description = &v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetEnabled(v bool) *GetMemoryRuleResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetFailedTaskCount(v int64) *GetMemoryRuleResponseBodyData {
	s.FailedTaskCount = &v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetLastExecutedAt(v string) *GetMemoryRuleResponseBodyData {
	s.LastExecutedAt = &v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetLastTaskId(v string) *GetMemoryRuleResponseBodyData {
	s.LastTaskId = &v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetLastTaskStatus(v string) *GetMemoryRuleResponseBodyData {
	s.LastTaskStatus = &v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetMemoryStoreId(v string) *GetMemoryRuleResponseBodyData {
	s.MemoryStoreId = &v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetName(v string) *GetMemoryRuleResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetRuleId(v string) *GetMemoryRuleResponseBodyData {
	s.RuleId = &v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetStrategy(v *GetMemoryRuleResponseBodyDataStrategy) *GetMemoryRuleResponseBodyData {
	s.Strategy = v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetSucceededTaskCount(v int64) *GetMemoryRuleResponseBodyData {
	s.SucceededTaskCount = &v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetTaskCount(v int64) *GetMemoryRuleResponseBodyData {
	s.TaskCount = &v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetTrigger(v *GetMemoryRuleResponseBodyDataTrigger) *GetMemoryRuleResponseBodyData {
	s.Trigger = v
	return s
}

func (s *GetMemoryRuleResponseBodyData) SetUpdatedAt(v string) *GetMemoryRuleResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetMemoryRuleResponseBodyData) Validate() error {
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

type GetMemoryRuleResponseBodyDataStrategy struct {
	// The custom extraction requirements used to restrict the content to be retained. If a conflict occurs with the memory store extraction instruction, the settings of this rule prevail. The auto type does not support non-empty instructions.
	//
	// example:
	//
	// Retain only long-term preferences explicitly expressed by the user
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty"`
	// The type of the memory extraction strategy. Valid values: auto (automatic extraction, which currently generates semantic memories), semantic (semantic memory), skill (skill), user_profile (user preference), and session_summary (session summary).
	//
	// This parameter is required.
	//
	// example:
	//
	// auto
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetMemoryRuleResponseBodyDataStrategy) String() string {
	return dara.Prettify(s)
}

func (s GetMemoryRuleResponseBodyDataStrategy) GoString() string {
	return s.String()
}

func (s *GetMemoryRuleResponseBodyDataStrategy) GetInstruction() *string {
	return s.Instruction
}

func (s *GetMemoryRuleResponseBodyDataStrategy) GetType() *string {
	return s.Type
}

func (s *GetMemoryRuleResponseBodyDataStrategy) SetInstruction(v string) *GetMemoryRuleResponseBodyDataStrategy {
	s.Instruction = &v
	return s
}

func (s *GetMemoryRuleResponseBodyDataStrategy) SetType(v string) *GetMemoryRuleResponseBodyDataStrategy {
	s.Type = &v
	return s
}

func (s *GetMemoryRuleResponseBodyDataStrategy) Validate() error {
	return dara.Validate(s)
}

type GetMemoryRuleResponseBodyDataTrigger struct {
	// The trigger interval. Timing starts when the server receives the earliest message to be extracted in the same session, and extraction is triggered when the specified interval is reached. Subsequent messages do not reset the timer. Extraction is not triggered when there are no messages to be extracted. Unit: seconds. Valid values: 10 to 3,000. Default value: 20.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// 60
	IntervalSeconds *int32 `json:"intervalSeconds,omitempty" xml:"intervalSeconds,omitempty"`
	// The threshold for the number of messages to be extracted in the same session. Extraction is triggered when the cumulative number of messages reaches this value. Each message is counted once, regardless of the role and message type. Valid values: 1 to 50. Default value: 6.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// 5
	MessageCount *int32 `json:"messageCount,omitempty" xml:"messageCount,omitempty"`
	// The threshold for the number of tokens in the text of messages to be extracted in the same session. Extraction is triggered when the cumulative number of tokens reaches this value. Valid values: 100 to 500,000. Default value: 5,000.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// 1024
	TokenCount *int32 `json:"tokenCount,omitempty" xml:"tokenCount,omitempty"`
}

func (s GetMemoryRuleResponseBodyDataTrigger) String() string {
	return dara.Prettify(s)
}

func (s GetMemoryRuleResponseBodyDataTrigger) GoString() string {
	return s.String()
}

func (s *GetMemoryRuleResponseBodyDataTrigger) GetIntervalSeconds() *int32 {
	return s.IntervalSeconds
}

func (s *GetMemoryRuleResponseBodyDataTrigger) GetMessageCount() *int32 {
	return s.MessageCount
}

func (s *GetMemoryRuleResponseBodyDataTrigger) GetTokenCount() *int32 {
	return s.TokenCount
}

func (s *GetMemoryRuleResponseBodyDataTrigger) SetIntervalSeconds(v int32) *GetMemoryRuleResponseBodyDataTrigger {
	s.IntervalSeconds = &v
	return s
}

func (s *GetMemoryRuleResponseBodyDataTrigger) SetMessageCount(v int32) *GetMemoryRuleResponseBodyDataTrigger {
	s.MessageCount = &v
	return s
}

func (s *GetMemoryRuleResponseBodyDataTrigger) SetTokenCount(v int32) *GetMemoryRuleResponseBodyDataTrigger {
	s.TokenCount = &v
	return s
}

func (s *GetMemoryRuleResponseBodyDataTrigger) Validate() error {
	return dara.Validate(s)
}
