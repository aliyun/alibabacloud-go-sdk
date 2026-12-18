// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMemoryRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListMemoryRulesResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ListMemoryRulesResponseBody
	GetHttpStatusCode() *int32
	SetItems(v []*ListMemoryRulesResponseBodyItems) *ListMemoryRulesResponseBody
	GetItems() []*ListMemoryRulesResponseBodyItems
	SetMaxResults(v int32) *ListMemoryRulesResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListMemoryRulesResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListMemoryRulesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListMemoryRulesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListMemoryRulesResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListMemoryRulesResponseBody
	GetTotalCount() *int64
}

type ListMemoryRulesResponseBody struct {
	// The result code of the request.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The HTTP status code corresponding to the request processing result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The records on the current page.
	Items []*ListMemoryRulesResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The maximum number of records to return per page. Default value: 100. Valid values: 1 to 100.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The description of the request processing result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The token for the next page. If this parameter is not returned, no more results exist.
	//
	// example:
	//
	// eyJvZmZzZXQiOjIwMH0=
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The unique ID of the request. You can provide this value when troubleshooting call issues.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of records that meet the filter conditions. This field may be empty if statistics are not provided.
	//
	// example:
	//
	// 20
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListMemoryRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMemoryRulesResponseBody) GoString() string {
	return s.String()
}

func (s *ListMemoryRulesResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListMemoryRulesResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListMemoryRulesResponseBody) GetItems() []*ListMemoryRulesResponseBodyItems {
	return s.Items
}

func (s *ListMemoryRulesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMemoryRulesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListMemoryRulesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMemoryRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMemoryRulesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListMemoryRulesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListMemoryRulesResponseBody) SetCode(v string) *ListMemoryRulesResponseBody {
	s.Code = &v
	return s
}

func (s *ListMemoryRulesResponseBody) SetHttpStatusCode(v int32) *ListMemoryRulesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListMemoryRulesResponseBody) SetItems(v []*ListMemoryRulesResponseBodyItems) *ListMemoryRulesResponseBody {
	s.Items = v
	return s
}

func (s *ListMemoryRulesResponseBody) SetMaxResults(v int32) *ListMemoryRulesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListMemoryRulesResponseBody) SetMessage(v string) *ListMemoryRulesResponseBody {
	s.Message = &v
	return s
}

func (s *ListMemoryRulesResponseBody) SetNextToken(v string) *ListMemoryRulesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListMemoryRulesResponseBody) SetRequestId(v string) *ListMemoryRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMemoryRulesResponseBody) SetSuccess(v bool) *ListMemoryRulesResponseBody {
	s.Success = &v
	return s
}

func (s *ListMemoryRulesResponseBody) SetTotalCount(v int64) *ListMemoryRulesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListMemoryRulesResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMemoryRulesResponseBodyItems struct {
	// The time when the rule was created. The time is displayed in the RFC 3339 format with a time zone.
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
	// The unique ID of the memory store.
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
	// Long-term preference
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
	Strategy *ListMemoryRulesResponseBodyItemsStrategy `json:"strategy,omitempty" xml:"strategy,omitempty" type:"Struct"`
	// The custom conditions with default values filled in. Extraction is triggered when any condition is met. This field is not returned when the system default strategy is used.
	Trigger *ListMemoryRulesResponseBodyItemsTrigger `json:"trigger,omitempty" xml:"trigger,omitempty" type:"Struct"`
	// The time when the rule was last updated. The time is displayed in the RFC 3339 format with a time zone.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-09-23T10:00:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s ListMemoryRulesResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListMemoryRulesResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListMemoryRulesResponseBodyItems) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListMemoryRulesResponseBodyItems) GetDescription() *string {
	return s.Description
}

func (s *ListMemoryRulesResponseBodyItems) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListMemoryRulesResponseBodyItems) GetMemoryStoreId() *string {
	return s.MemoryStoreId
}

func (s *ListMemoryRulesResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *ListMemoryRulesResponseBodyItems) GetRuleId() *string {
	return s.RuleId
}

func (s *ListMemoryRulesResponseBodyItems) GetStrategy() *ListMemoryRulesResponseBodyItemsStrategy {
	return s.Strategy
}

func (s *ListMemoryRulesResponseBodyItems) GetTrigger() *ListMemoryRulesResponseBodyItemsTrigger {
	return s.Trigger
}

func (s *ListMemoryRulesResponseBodyItems) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListMemoryRulesResponseBodyItems) SetCreatedAt(v string) *ListMemoryRulesResponseBodyItems {
	s.CreatedAt = &v
	return s
}

func (s *ListMemoryRulesResponseBodyItems) SetDescription(v string) *ListMemoryRulesResponseBodyItems {
	s.Description = &v
	return s
}

func (s *ListMemoryRulesResponseBodyItems) SetEnabled(v bool) *ListMemoryRulesResponseBodyItems {
	s.Enabled = &v
	return s
}

func (s *ListMemoryRulesResponseBodyItems) SetMemoryStoreId(v string) *ListMemoryRulesResponseBodyItems {
	s.MemoryStoreId = &v
	return s
}

func (s *ListMemoryRulesResponseBodyItems) SetName(v string) *ListMemoryRulesResponseBodyItems {
	s.Name = &v
	return s
}

func (s *ListMemoryRulesResponseBodyItems) SetRuleId(v string) *ListMemoryRulesResponseBodyItems {
	s.RuleId = &v
	return s
}

func (s *ListMemoryRulesResponseBodyItems) SetStrategy(v *ListMemoryRulesResponseBodyItemsStrategy) *ListMemoryRulesResponseBodyItems {
	s.Strategy = v
	return s
}

func (s *ListMemoryRulesResponseBodyItems) SetTrigger(v *ListMemoryRulesResponseBodyItemsTrigger) *ListMemoryRulesResponseBodyItems {
	s.Trigger = v
	return s
}

func (s *ListMemoryRulesResponseBodyItems) SetUpdatedAt(v string) *ListMemoryRulesResponseBodyItems {
	s.UpdatedAt = &v
	return s
}

func (s *ListMemoryRulesResponseBodyItems) Validate() error {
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

type ListMemoryRulesResponseBodyItemsStrategy struct {
	// The custom extraction requirements used to restrict the content to be retained. If a conflict occurs with the memory store extraction instruction, the settings of this rule prevail. The auto type does not support non-empty instructions.
	//
	// example:
	//
	// Retain only long-term preferences explicitly expressed by the user
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty"`
	// The type of the memory extraction strategy. Valid values:
	//
	// - auto: Automatic extraction, which currently generates semantic memories.
	//
	// - semantic: Semantic memory.
	//
	// - skill: Skill memory.
	//
	// - user_profile: User preference.
	//
	// - session_summary: Session summary.
	//
	// This parameter is required.
	//
	// example:
	//
	// auto
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListMemoryRulesResponseBodyItemsStrategy) String() string {
	return dara.Prettify(s)
}

func (s ListMemoryRulesResponseBodyItemsStrategy) GoString() string {
	return s.String()
}

func (s *ListMemoryRulesResponseBodyItemsStrategy) GetInstruction() *string {
	return s.Instruction
}

func (s *ListMemoryRulesResponseBodyItemsStrategy) GetType() *string {
	return s.Type
}

func (s *ListMemoryRulesResponseBodyItemsStrategy) SetInstruction(v string) *ListMemoryRulesResponseBodyItemsStrategy {
	s.Instruction = &v
	return s
}

func (s *ListMemoryRulesResponseBodyItemsStrategy) SetType(v string) *ListMemoryRulesResponseBodyItemsStrategy {
	s.Type = &v
	return s
}

func (s *ListMemoryRulesResponseBodyItemsStrategy) Validate() error {
	return dara.Validate(s)
}

type ListMemoryRulesResponseBodyItemsTrigger struct {
	// The time interval for triggering extraction. Timing starts when the server receives the earliest message to be extracted in the same session, and extraction is triggered when the specified interval is reached. Subsequent messages do not reset the timer. Extraction is not triggered when there are no messages to be extracted. Unit: seconds. Valid values: 10 to 3,000. Default value for custom settings: 20.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// 60
	IntervalSeconds *int32 `json:"intervalSeconds,omitempty" xml:"intervalSeconds,omitempty"`
	// The threshold for the number of messages to be extracted in the same session. Extraction is triggered when the cumulative number of messages reaches this value. Each message is counted once, regardless of the role and message type. Valid values: 1 to 50. Default value for custom settings: 6.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// 5
	MessageCount *int32 `json:"messageCount,omitempty" xml:"messageCount,omitempty"`
	// The threshold for the number of tokens in the text of messages to be extracted in the same session. Extraction is triggered when the cumulative number of tokens reaches this value. Valid values: 100 to 500,000. Default value for custom settings: 5,000.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// 1024
	TokenCount *int32 `json:"tokenCount,omitempty" xml:"tokenCount,omitempty"`
}

func (s ListMemoryRulesResponseBodyItemsTrigger) String() string {
	return dara.Prettify(s)
}

func (s ListMemoryRulesResponseBodyItemsTrigger) GoString() string {
	return s.String()
}

func (s *ListMemoryRulesResponseBodyItemsTrigger) GetIntervalSeconds() *int32 {
	return s.IntervalSeconds
}

func (s *ListMemoryRulesResponseBodyItemsTrigger) GetMessageCount() *int32 {
	return s.MessageCount
}

func (s *ListMemoryRulesResponseBodyItemsTrigger) GetTokenCount() *int32 {
	return s.TokenCount
}

func (s *ListMemoryRulesResponseBodyItemsTrigger) SetIntervalSeconds(v int32) *ListMemoryRulesResponseBodyItemsTrigger {
	s.IntervalSeconds = &v
	return s
}

func (s *ListMemoryRulesResponseBodyItemsTrigger) SetMessageCount(v int32) *ListMemoryRulesResponseBodyItemsTrigger {
	s.MessageCount = &v
	return s
}

func (s *ListMemoryRulesResponseBodyItemsTrigger) SetTokenCount(v int32) *ListMemoryRulesResponseBodyItemsTrigger {
	s.TokenCount = &v
	return s
}

func (s *ListMemoryRulesResponseBodyItemsTrigger) Validate() error {
	return dara.Validate(s)
}
