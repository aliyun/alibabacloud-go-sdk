// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetYaoChiAgentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetActivityContent(v interface{}) *GetYaoChiAgentResponseBody
	GetActivityContent() interface{}
	SetActivityType(v string) *GetYaoChiAgentResponseBody
	GetActivityType() *string
	SetCode(v string) *GetYaoChiAgentResponseBody
	GetCode() *string
	SetContent(v string) *GetYaoChiAgentResponseBody
	GetContent() *string
	SetDelta(v interface{}) *GetYaoChiAgentResponseBody
	GetDelta() interface{}
	SetDescription(v string) *GetYaoChiAgentResponseBody
	GetDescription() *string
	SetEncryptedValue(v string) *GetYaoChiAgentResponseBody
	GetEncryptedValue() *string
	SetEntityId(v string) *GetYaoChiAgentResponseBody
	GetEntityId() *string
	SetEvent(v interface{}) *GetYaoChiAgentResponseBody
	GetEvent() interface{}
	SetFunctionCall(v []*GetYaoChiAgentResponseBodyFunctionCall) *GetYaoChiAgentResponseBody
	GetFunctionCall() []*GetYaoChiAgentResponseBodyFunctionCall
	SetInput(v interface{}) *GetYaoChiAgentResponseBody
	GetInput() interface{}
	SetMessage(v string) *GetYaoChiAgentResponseBody
	GetMessage() *string
	SetMessageId(v string) *GetYaoChiAgentResponseBody
	GetMessageId() *string
	SetMessages(v interface{}) *GetYaoChiAgentResponseBody
	GetMessages() interface{}
	SetName(v string) *GetYaoChiAgentResponseBody
	GetName() *string
	SetOutcome(v interface{}) *GetYaoChiAgentResponseBody
	GetOutcome() interface{}
	SetParentId(v string) *GetYaoChiAgentResponseBody
	GetParentId() *string
	SetParentMessageId(v string) *GetYaoChiAgentResponseBody
	GetParentMessageId() *string
	SetParentRunId(v string) *GetYaoChiAgentResponseBody
	GetParentRunId() *string
	SetParentSubagentRunId(v string) *GetYaoChiAgentResponseBody
	GetParentSubagentRunId() *string
	SetParentToolCallId(v string) *GetYaoChiAgentResponseBody
	GetParentToolCallId() *string
	SetPatch(v interface{}) *GetYaoChiAgentResponseBody
	GetPatch() interface{}
	SetProduct(v string) *GetYaoChiAgentResponseBody
	GetProduct() *string
	SetQueryId(v string) *GetYaoChiAgentResponseBody
	GetQueryId() *string
	SetRawEvent(v interface{}) *GetYaoChiAgentResponseBody
	GetRawEvent() interface{}
	SetReasoningContent(v string) *GetYaoChiAgentResponseBody
	GetReasoningContent() *string
	SetReplace(v bool) *GetYaoChiAgentResponseBody
	GetReplace() *bool
	SetRequestId(v string) *GetYaoChiAgentResponseBody
	GetRequestId() *string
	SetResult(v interface{}) *GetYaoChiAgentResponseBody
	GetResult() interface{}
	SetRole(v string) *GetYaoChiAgentResponseBody
	GetRole() *string
	SetRunId(v string) *GetYaoChiAgentResponseBody
	GetRunId() *string
	SetSequence(v int64) *GetYaoChiAgentResponseBody
	GetSequence() *int64
	SetSessionId(v string) *GetYaoChiAgentResponseBody
	GetSessionId() *string
	SetSnapshot(v interface{}) *GetYaoChiAgentResponseBody
	GetSnapshot() interface{}
	SetSource(v string) *GetYaoChiAgentResponseBody
	GetSource() *string
	SetStepName(v string) *GetYaoChiAgentResponseBody
	GetStepName() *string
	SetSubAgentCall(v []*GetYaoChiAgentResponseBodySubAgentCall) *GetYaoChiAgentResponseBody
	GetSubAgentCall() []*GetYaoChiAgentResponseBodySubAgentCall
	SetSubagentRunId(v string) *GetYaoChiAgentResponseBody
	GetSubagentRunId() *string
	SetSubtype(v string) *GetYaoChiAgentResponseBody
	GetSubtype() *string
	SetThreadId(v string) *GetYaoChiAgentResponseBody
	GetThreadId() *string
	SetTimestamp(v int64) *GetYaoChiAgentResponseBody
	GetTimestamp() *int64
	SetTitle(v string) *GetYaoChiAgentResponseBody
	GetTitle() *string
	SetToolCallId(v string) *GetYaoChiAgentResponseBody
	GetToolCallId() *string
	SetToolCallName(v string) *GetYaoChiAgentResponseBody
	GetToolCallName() *string
	SetType(v string) *GetYaoChiAgentResponseBody
	GetType() *string
	SetUiFunctionCall(v []*GetYaoChiAgentResponseBodyUiFunctionCall) *GetYaoChiAgentResponseBody
	GetUiFunctionCall() []*GetYaoChiAgentResponseBodyUiFunctionCall
	SetUsage(v interface{}) *GetYaoChiAgentResponseBody
	GetUsage() interface{}
	SetValue(v interface{}) *GetYaoChiAgentResponseBody
	GetValue() interface{}
}

type GetYaoChiAgentResponseBody struct {
	// The structured content of the activity card. The format is determined by ActivityType.
	//
	// example:
	//
	// {"questions":["How do I view slow SQL statements?"]}
	ActivityContent interface{} `json:"ActivityContent,omitempty" xml:"ActivityContent,omitempty"`
	// The type identifier of the activity card.
	//
	// example:
	//
	// yaochi.suggested_questions.v1
	ActivityType *string `json:"ActivityType,omitempty" xml:"ActivityType,omitempty"`
	// The error code in the error event.
	//
	// example:
	//
	// RUN_CONFLICT
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The response content.
	//
	// example:
	//
	// I see you have several PolarDB instances, and I will
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The incremental content of the current event. For text events, this is the appended text. For status events, this can be a patch array.
	//
	// example:
	//
	// Query completed
	Delta interface{} `json:"Delta,omitempty" xml:"Delta,omitempty"`
	// The description of the subtask.
	//
	// example:
	//
	// Query the running status of the instance
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The encrypted value associated with the specified message or tool invoke.
	//
	// example:
	//
	// encrypted-example
	EncryptedValue *string `json:"EncryptedValue,omitempty" xml:"EncryptedValue,omitempty"`
	// The message ID or tool invoke ID associated with the encrypted value.
	//
	// example:
	//
	// msg-1
	EntityId *string `json:"EntityId,omitempty" xml:"EntityId,omitempty"`
	// The event data in the raw event wrapper.
	//
	// example:
	//
	// {"status":"completed"}
	Event interface{} `json:"Event,omitempty" xml:"Event,omitempty"`
	// The tool invoke list.
	FunctionCall []*GetYaoChiAgentResponseBodyFunctionCall `json:"FunctionCall,omitempty" xml:"FunctionCall,omitempty" type:"Repeated"`
	// The input information carried by the run start event.
	//
	// example:
	//
	// {"messages":[{"id":"u1","role":"user","content":"Hello"}]}
	Input interface{} `json:"Input,omitempty" xml:"Input,omitempty"`
	// The description of the error event.
	//
	// example:
	//
	// The session is temporarily unavailable
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the message associated with the current event.
	//
	// example:
	//
	// msg-1
	MessageId *string `json:"MessageId,omitempty" xml:"MessageId,omitempty"`
	// The array of messages in the message snapshot.
	//
	// example:
	//
	// [{"id":"u1","role":"user","content":"Hello"}]
	Messages interface{} `json:"Messages,omitempty" xml:"Messages,omitempty"`
	// The name of the custom event or subtask.
	//
	// example:
	//
	// instance_check
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The end status and related information of the current run.
	//
	// example:
	//
	// {"type":"success"}
	Outcome interface{} `json:"Outcome,omitempty" xml:"Outcome,omitempty"`
	// The parent ID. This field exists only when the message is generated by a sub-agent, and its value is the sub-agent ID.
	//
	// example:
	//
	// 12345
	ParentId *string `json:"ParentId,omitempty" xml:"ParentId,omitempty"`
	// The ID of the parent message that initiated the current tool invoke or subtask.
	//
	// example:
	//
	// msg-1
	ParentMessageId *string `json:"ParentMessageId,omitempty" xml:"ParentMessageId,omitempty"`
	// The ID of the parent run.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440001
	ParentRunId *string `json:"ParentRunId,omitempty" xml:"ParentRunId,omitempty"`
	// The run ID of the parent sub-agent.
	//
	// example:
	//
	// sub-1
	ParentSubagentRunId *string `json:"ParentSubagentRunId,omitempty" xml:"ParentSubagentRunId,omitempty"`
	// The tool invoke ID that initiated the current subtask.
	//
	// example:
	//
	// call-1
	ParentToolCallId *string `json:"ParentToolCallId,omitempty" xml:"ParentToolCallId,omitempty"`
	// The array of JSON Patch operations that sequentially update the content of the activity card.
	//
	// example:
	//
	// [{"op":"replace","path":"/questions/0","value":"How do I view bills?"}]
	Patch interface{} `json:"Patch,omitempty" xml:"Patch,omitempty"`
	// The cloud service type.
	//
	// example:
	//
	// polardb
	Product *string `json:"Product,omitempty" xml:"Product,omitempty"`
	// The query ID. This value is the same as the QueryId request parameter.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-xxxxxxxxxxxx
	QueryId *string `json:"QueryId,omitempty" xml:"QueryId,omitempty"`
	// The supplementary information attached to the event, which may include the tool execution status.
	//
	// example:
	//
	// {"toolState":"success"}
	RawEvent interface{} `json:"RawEvent,omitempty" xml:"RawEvent,omitempty"`
	// The model reasoning content.
	//
	// example:
	//
	// The user wants to know if there are any abnormalities, so I should first
	ReasoningContent *string `json:"ReasoningContent,omitempty" xml:"ReasoningContent,omitempty"`
	// Specifies whether to replace the existing activity content with a new snapshot. A value of true indicates that the content is replaced.
	//
	// example:
	//
	// true
	Replace *bool `json:"Replace,omitempty" xml:"Replace,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 7172BECE-588A-5961-8126-C216E16B****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The result data carried by the run or subtask end event.
	//
	// example:
	//
	// {"status":"completed"}
	Result interface{} `json:"Result,omitempty" xml:"Result,omitempty"`
	// The sender role of the current message.
	//
	// example:
	//
	// assistant
	Role *string `json:"Role,omitempty" xml:"Role,omitempty"`
	// The run ID of the current conversation turn, which corresponds to the QueryId.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440002
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
	// The sequence number of the event within the current turn. This number is used for sorting and resuming interrupted connections.
	//
	// example:
	//
	// 12
	Sequence *int64 `json:"Sequence,omitempty" xml:"Sequence,omitempty"`
	// The session ID. This value is the same as the SessionId request parameter.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-xxxxxxxxxxxx
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// The complete snapshot of the current state.
	//
	// example:
	//
	// {"status":"running"}
	Snapshot interface{} `json:"Snapshot,omitempty" xml:"Snapshot,omitempty"`
	// The source of the raw event.
	//
	// example:
	//
	// yaochi
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The name of the current execution step.
	//
	// example:
	//
	// Query instance
	StepName *string `json:"StepName,omitempty" xml:"StepName,omitempty"`
	// The list of sub-agent call information.
	SubAgentCall []*GetYaoChiAgentResponseBodySubAgentCall `json:"SubAgentCall,omitempty" xml:"SubAgentCall,omitempty" type:"Repeated"`
	// The run ID of the current sub-agent.
	//
	// example:
	//
	// sub-2
	SubagentRunId *string `json:"SubagentRunId,omitempty" xml:"SubagentRunId,omitempty"`
	// The entity type associated with the encrypted value, which can be message or tool-call.
	//
	// example:
	//
	// message
	Subtype *string `json:"Subtype,omitempty" xml:"Subtype,omitempty"`
	// The conversation thread ID, which corresponds to the SessionId.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	ThreadId *string `json:"ThreadId,omitempty" xml:"ThreadId,omitempty"`
	// The timestamp when the event was generated, in milliseconds.
	//
	// example:
	//
	// 1797823438000
	Timestamp *int64 `json:"Timestamp,omitempty" xml:"Timestamp,omitempty"`
	// The display title associated with the event.
	//
	// example:
	//
	// Instance query
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The tool invoke ID, which is used to associate events from the same invoke.
	//
	// example:
	//
	// call-1
	ToolCallId *string `json:"ToolCallId,omitempty" xml:"ToolCallId,omitempty"`
	// The name of the called tool.
	//
	// example:
	//
	// search_skills
	ToolCallName *string `json:"ToolCallName,omitempty" xml:"ToolCallName,omitempty"`
	// The AG-UI event type. This type is used to determine which fields are included in the current event.
	//
	// example:
	//
	// TEXT_MESSAGE_CONTENT
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The card tool invoke list.
	UiFunctionCall []*GetYaoChiAgentResponseBodyUiFunctionCall `json:"UiFunctionCall,omitempty" xml:"UiFunctionCall,omitempty" type:"Repeated"`
	// The model usage information for the current run.
	//
	// example:
	//
	// [{"model":"example","inputTokens":12,"outputTokens":8}]
	Usage interface{} `json:"Usage,omitempty" xml:"Usage,omitempty"`
	// The data carried by the custom event. The format is determined by the event name.
	//
	// example:
	//
	// {"status":"running"}
	Value interface{} `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s GetYaoChiAgentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetYaoChiAgentResponseBody) GoString() string {
	return s.String()
}

func (s *GetYaoChiAgentResponseBody) GetActivityContent() interface{} {
	return s.ActivityContent
}

func (s *GetYaoChiAgentResponseBody) GetActivityType() *string {
	return s.ActivityType
}

func (s *GetYaoChiAgentResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetYaoChiAgentResponseBody) GetContent() *string {
	return s.Content
}

func (s *GetYaoChiAgentResponseBody) GetDelta() interface{} {
	return s.Delta
}

func (s *GetYaoChiAgentResponseBody) GetDescription() *string {
	return s.Description
}

func (s *GetYaoChiAgentResponseBody) GetEncryptedValue() *string {
	return s.EncryptedValue
}

func (s *GetYaoChiAgentResponseBody) GetEntityId() *string {
	return s.EntityId
}

func (s *GetYaoChiAgentResponseBody) GetEvent() interface{} {
	return s.Event
}

func (s *GetYaoChiAgentResponseBody) GetFunctionCall() []*GetYaoChiAgentResponseBodyFunctionCall {
	return s.FunctionCall
}

func (s *GetYaoChiAgentResponseBody) GetInput() interface{} {
	return s.Input
}

func (s *GetYaoChiAgentResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetYaoChiAgentResponseBody) GetMessageId() *string {
	return s.MessageId
}

func (s *GetYaoChiAgentResponseBody) GetMessages() interface{} {
	return s.Messages
}

func (s *GetYaoChiAgentResponseBody) GetName() *string {
	return s.Name
}

func (s *GetYaoChiAgentResponseBody) GetOutcome() interface{} {
	return s.Outcome
}

func (s *GetYaoChiAgentResponseBody) GetParentId() *string {
	return s.ParentId
}

func (s *GetYaoChiAgentResponseBody) GetParentMessageId() *string {
	return s.ParentMessageId
}

func (s *GetYaoChiAgentResponseBody) GetParentRunId() *string {
	return s.ParentRunId
}

func (s *GetYaoChiAgentResponseBody) GetParentSubagentRunId() *string {
	return s.ParentSubagentRunId
}

func (s *GetYaoChiAgentResponseBody) GetParentToolCallId() *string {
	return s.ParentToolCallId
}

func (s *GetYaoChiAgentResponseBody) GetPatch() interface{} {
	return s.Patch
}

func (s *GetYaoChiAgentResponseBody) GetProduct() *string {
	return s.Product
}

func (s *GetYaoChiAgentResponseBody) GetQueryId() *string {
	return s.QueryId
}

func (s *GetYaoChiAgentResponseBody) GetRawEvent() interface{} {
	return s.RawEvent
}

func (s *GetYaoChiAgentResponseBody) GetReasoningContent() *string {
	return s.ReasoningContent
}

func (s *GetYaoChiAgentResponseBody) GetReplace() *bool {
	return s.Replace
}

func (s *GetYaoChiAgentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetYaoChiAgentResponseBody) GetResult() interface{} {
	return s.Result
}

func (s *GetYaoChiAgentResponseBody) GetRole() *string {
	return s.Role
}

func (s *GetYaoChiAgentResponseBody) GetRunId() *string {
	return s.RunId
}

func (s *GetYaoChiAgentResponseBody) GetSequence() *int64 {
	return s.Sequence
}

func (s *GetYaoChiAgentResponseBody) GetSessionId() *string {
	return s.SessionId
}

func (s *GetYaoChiAgentResponseBody) GetSnapshot() interface{} {
	return s.Snapshot
}

func (s *GetYaoChiAgentResponseBody) GetSource() *string {
	return s.Source
}

func (s *GetYaoChiAgentResponseBody) GetStepName() *string {
	return s.StepName
}

func (s *GetYaoChiAgentResponseBody) GetSubAgentCall() []*GetYaoChiAgentResponseBodySubAgentCall {
	return s.SubAgentCall
}

func (s *GetYaoChiAgentResponseBody) GetSubagentRunId() *string {
	return s.SubagentRunId
}

func (s *GetYaoChiAgentResponseBody) GetSubtype() *string {
	return s.Subtype
}

func (s *GetYaoChiAgentResponseBody) GetThreadId() *string {
	return s.ThreadId
}

func (s *GetYaoChiAgentResponseBody) GetTimestamp() *int64 {
	return s.Timestamp
}

func (s *GetYaoChiAgentResponseBody) GetTitle() *string {
	return s.Title
}

func (s *GetYaoChiAgentResponseBody) GetToolCallId() *string {
	return s.ToolCallId
}

func (s *GetYaoChiAgentResponseBody) GetToolCallName() *string {
	return s.ToolCallName
}

func (s *GetYaoChiAgentResponseBody) GetType() *string {
	return s.Type
}

func (s *GetYaoChiAgentResponseBody) GetUiFunctionCall() []*GetYaoChiAgentResponseBodyUiFunctionCall {
	return s.UiFunctionCall
}

func (s *GetYaoChiAgentResponseBody) GetUsage() interface{} {
	return s.Usage
}

func (s *GetYaoChiAgentResponseBody) GetValue() interface{} {
	return s.Value
}

func (s *GetYaoChiAgentResponseBody) SetActivityContent(v interface{}) *GetYaoChiAgentResponseBody {
	s.ActivityContent = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetActivityType(v string) *GetYaoChiAgentResponseBody {
	s.ActivityType = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetCode(v string) *GetYaoChiAgentResponseBody {
	s.Code = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetContent(v string) *GetYaoChiAgentResponseBody {
	s.Content = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetDelta(v interface{}) *GetYaoChiAgentResponseBody {
	s.Delta = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetDescription(v string) *GetYaoChiAgentResponseBody {
	s.Description = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetEncryptedValue(v string) *GetYaoChiAgentResponseBody {
	s.EncryptedValue = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetEntityId(v string) *GetYaoChiAgentResponseBody {
	s.EntityId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetEvent(v interface{}) *GetYaoChiAgentResponseBody {
	s.Event = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetFunctionCall(v []*GetYaoChiAgentResponseBodyFunctionCall) *GetYaoChiAgentResponseBody {
	s.FunctionCall = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetInput(v interface{}) *GetYaoChiAgentResponseBody {
	s.Input = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetMessage(v string) *GetYaoChiAgentResponseBody {
	s.Message = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetMessageId(v string) *GetYaoChiAgentResponseBody {
	s.MessageId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetMessages(v interface{}) *GetYaoChiAgentResponseBody {
	s.Messages = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetName(v string) *GetYaoChiAgentResponseBody {
	s.Name = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetOutcome(v interface{}) *GetYaoChiAgentResponseBody {
	s.Outcome = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetParentId(v string) *GetYaoChiAgentResponseBody {
	s.ParentId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetParentMessageId(v string) *GetYaoChiAgentResponseBody {
	s.ParentMessageId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetParentRunId(v string) *GetYaoChiAgentResponseBody {
	s.ParentRunId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetParentSubagentRunId(v string) *GetYaoChiAgentResponseBody {
	s.ParentSubagentRunId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetParentToolCallId(v string) *GetYaoChiAgentResponseBody {
	s.ParentToolCallId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetPatch(v interface{}) *GetYaoChiAgentResponseBody {
	s.Patch = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetProduct(v string) *GetYaoChiAgentResponseBody {
	s.Product = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetQueryId(v string) *GetYaoChiAgentResponseBody {
	s.QueryId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetRawEvent(v interface{}) *GetYaoChiAgentResponseBody {
	s.RawEvent = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetReasoningContent(v string) *GetYaoChiAgentResponseBody {
	s.ReasoningContent = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetReplace(v bool) *GetYaoChiAgentResponseBody {
	s.Replace = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetRequestId(v string) *GetYaoChiAgentResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetResult(v interface{}) *GetYaoChiAgentResponseBody {
	s.Result = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetRole(v string) *GetYaoChiAgentResponseBody {
	s.Role = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetRunId(v string) *GetYaoChiAgentResponseBody {
	s.RunId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetSequence(v int64) *GetYaoChiAgentResponseBody {
	s.Sequence = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetSessionId(v string) *GetYaoChiAgentResponseBody {
	s.SessionId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetSnapshot(v interface{}) *GetYaoChiAgentResponseBody {
	s.Snapshot = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetSource(v string) *GetYaoChiAgentResponseBody {
	s.Source = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetStepName(v string) *GetYaoChiAgentResponseBody {
	s.StepName = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetSubAgentCall(v []*GetYaoChiAgentResponseBodySubAgentCall) *GetYaoChiAgentResponseBody {
	s.SubAgentCall = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetSubagentRunId(v string) *GetYaoChiAgentResponseBody {
	s.SubagentRunId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetSubtype(v string) *GetYaoChiAgentResponseBody {
	s.Subtype = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetThreadId(v string) *GetYaoChiAgentResponseBody {
	s.ThreadId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetTimestamp(v int64) *GetYaoChiAgentResponseBody {
	s.Timestamp = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetTitle(v string) *GetYaoChiAgentResponseBody {
	s.Title = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetToolCallId(v string) *GetYaoChiAgentResponseBody {
	s.ToolCallId = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetToolCallName(v string) *GetYaoChiAgentResponseBody {
	s.ToolCallName = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetType(v string) *GetYaoChiAgentResponseBody {
	s.Type = &v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetUiFunctionCall(v []*GetYaoChiAgentResponseBodyUiFunctionCall) *GetYaoChiAgentResponseBody {
	s.UiFunctionCall = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetUsage(v interface{}) *GetYaoChiAgentResponseBody {
	s.Usage = v
	return s
}

func (s *GetYaoChiAgentResponseBody) SetValue(v interface{}) *GetYaoChiAgentResponseBody {
	s.Value = v
	return s
}

func (s *GetYaoChiAgentResponseBody) Validate() error {
	if s.FunctionCall != nil {
		for _, item := range s.FunctionCall {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SubAgentCall != nil {
		for _, item := range s.SubAgentCall {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.UiFunctionCall != nil {
		for _, item := range s.UiFunctionCall {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetYaoChiAgentResponseBodyFunctionCall struct {
	// The arguments of the called tool.
	//
	// example:
	//
	// {"arg": "xxx"}
	Arguments *string `json:"Arguments,omitempty" xml:"Arguments,omitempty"`
	// The tool ID.
	//
	// example:
	//
	// 12345
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the called tool.
	//
	// example:
	//
	// sqlReview
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The tool invoke status.
	//
	// example:
	//
	// RUNNING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetYaoChiAgentResponseBodyFunctionCall) String() string {
	return dara.Prettify(s)
}

func (s GetYaoChiAgentResponseBodyFunctionCall) GoString() string {
	return s.String()
}

func (s *GetYaoChiAgentResponseBodyFunctionCall) GetArguments() *string {
	return s.Arguments
}

func (s *GetYaoChiAgentResponseBodyFunctionCall) GetId() *string {
	return s.Id
}

func (s *GetYaoChiAgentResponseBodyFunctionCall) GetName() *string {
	return s.Name
}

func (s *GetYaoChiAgentResponseBodyFunctionCall) GetStatus() *string {
	return s.Status
}

func (s *GetYaoChiAgentResponseBodyFunctionCall) SetArguments(v string) *GetYaoChiAgentResponseBodyFunctionCall {
	s.Arguments = &v
	return s
}

func (s *GetYaoChiAgentResponseBodyFunctionCall) SetId(v string) *GetYaoChiAgentResponseBodyFunctionCall {
	s.Id = &v
	return s
}

func (s *GetYaoChiAgentResponseBodyFunctionCall) SetName(v string) *GetYaoChiAgentResponseBodyFunctionCall {
	s.Name = &v
	return s
}

func (s *GetYaoChiAgentResponseBodyFunctionCall) SetStatus(v string) *GetYaoChiAgentResponseBodyFunctionCall {
	s.Status = &v
	return s
}

func (s *GetYaoChiAgentResponseBodyFunctionCall) Validate() error {
	return dara.Validate(s)
}

type GetYaoChiAgentResponseBodySubAgentCall struct {
	// The status of the sub-agent.
	//
	// example:
	//
	// running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The sub-agent ID.
	//
	// example:
	//
	// 12345
	SubAgentId *string `json:"SubAgentId,omitempty" xml:"SubAgentId,omitempty"`
	// The name of the sub-agent.
	//
	// example:
	//
	// XX Agent
	SubAgentName *string `json:"SubAgentName,omitempty" xml:"SubAgentName,omitempty"`
}

func (s GetYaoChiAgentResponseBodySubAgentCall) String() string {
	return dara.Prettify(s)
}

func (s GetYaoChiAgentResponseBodySubAgentCall) GoString() string {
	return s.String()
}

func (s *GetYaoChiAgentResponseBodySubAgentCall) GetStatus() *string {
	return s.Status
}

func (s *GetYaoChiAgentResponseBodySubAgentCall) GetSubAgentId() *string {
	return s.SubAgentId
}

func (s *GetYaoChiAgentResponseBodySubAgentCall) GetSubAgentName() *string {
	return s.SubAgentName
}

func (s *GetYaoChiAgentResponseBodySubAgentCall) SetStatus(v string) *GetYaoChiAgentResponseBodySubAgentCall {
	s.Status = &v
	return s
}

func (s *GetYaoChiAgentResponseBodySubAgentCall) SetSubAgentId(v string) *GetYaoChiAgentResponseBodySubAgentCall {
	s.SubAgentId = &v
	return s
}

func (s *GetYaoChiAgentResponseBodySubAgentCall) SetSubAgentName(v string) *GetYaoChiAgentResponseBodySubAgentCall {
	s.SubAgentName = &v
	return s
}

func (s *GetYaoChiAgentResponseBodySubAgentCall) Validate() error {
	return dara.Validate(s)
}

type GetYaoChiAgentResponseBodyUiFunctionCall struct {
	// The arguments for the card tool.
	//
	// example:
	//
	// {"arg": "xxx"}
	ArgsText *string `json:"ArgsText,omitempty" xml:"ArgsText,omitempty"`
	// The name of the card tool.
	//
	// example:
	//
	// card
	ToolName *string `json:"ToolName,omitempty" xml:"ToolName,omitempty"`
}

func (s GetYaoChiAgentResponseBodyUiFunctionCall) String() string {
	return dara.Prettify(s)
}

func (s GetYaoChiAgentResponseBodyUiFunctionCall) GoString() string {
	return s.String()
}

func (s *GetYaoChiAgentResponseBodyUiFunctionCall) GetArgsText() *string {
	return s.ArgsText
}

func (s *GetYaoChiAgentResponseBodyUiFunctionCall) GetToolName() *string {
	return s.ToolName
}

func (s *GetYaoChiAgentResponseBodyUiFunctionCall) SetArgsText(v string) *GetYaoChiAgentResponseBodyUiFunctionCall {
	s.ArgsText = &v
	return s
}

func (s *GetYaoChiAgentResponseBodyUiFunctionCall) SetToolName(v string) *GetYaoChiAgentResponseBodyUiFunctionCall {
	s.ToolName = &v
	return s
}

func (s *GetYaoChiAgentResponseBodyUiFunctionCall) Validate() error {
	return dara.Validate(s)
}
