// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInvokeAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContext(v []*InvokeAgentRequestContext) *InvokeAgentRequest
	GetContext() []*InvokeAgentRequestContext
	SetForwardedProps(v *InvokeAgentRequestForwardedProps) *InvokeAgentRequest
	GetForwardedProps() *InvokeAgentRequestForwardedProps
	SetMessages(v []*InvokeAgentRequestMessages) *InvokeAgentRequest
	GetMessages() []*InvokeAgentRequestMessages
	SetParentRunId(v string) *InvokeAgentRequest
	GetParentRunId() *string
	SetResume(v []*InvokeAgentRequestResume) *InvokeAgentRequest
	GetResume() []*InvokeAgentRequestResume
	SetRunId(v string) *InvokeAgentRequest
	GetRunId() *string
	SetState(v interface{}) *InvokeAgentRequest
	GetState() interface{}
	SetThreadId(v string) *InvokeAgentRequest
	GetThreadId() *string
	SetTools(v []*InvokeAgentRequestTools) *InvokeAgentRequest
	GetTools() []*InvokeAgentRequestTools
}

type InvokeAgentRequest struct {
	// The AG-UI native context array. Each item contains description and value strings. Undeclared extension keys are still passed through. The current downstream service only logs a warning and ignores it. The ACK resource context is carried by forwardedProps.ackContext. If omitted, it is processed as an empty array. Null values are not accepted.
	//
	// example:
	//
	// [{"description":"cluster","value":"c-1"}]
	Context []*InvokeAgentRequestContext `json:"context,omitempty" xml:"context,omitempty" type:"Repeated"`
	// The AG-UI ACK extension parameters, including language, enableThinking, and source. Unknown extensions are preserved.
	//
	// example:
	//
	// {"enableThinking":true}
	ForwardedProps *InvokeAgentRequestForwardedProps `json:"forwardedProps,omitempty" xml:"forwardedProps,omitempty" type:"Struct"`
	// The AG-UI message list. In the current phase, user input only declares plain text content. Historical assistant and tool messages, as well as toolCalls, are preserved. Only the text of the last user message is consumed. If omitted, it is processed as an empty array. Null values are not accepted. Undeclared extension fields are passed through.
	//
	// example:
	//
	// [{"id":"m-1","role":"user","content":"Hello"}]
	Messages []*InvokeAgentRequestMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
	// The parent run ID. This parameter is optional and is not used by the current downstream service.
	//
	// example:
	//
	// r-0
	ParentRunId *string `json:"parentRunId,omitempty" xml:"parentRunId,omitempty"`
	// The AG-UI interrupt resume response list. Independent of the private protocol approval parameters. A single request must answer the current complete approval batch.
	//
	// example:
	//
	// [{"interruptId":"i-1","status":"resolved","payload":{"decision":"yes"}}]
	Resume []*InvokeAgentRequestResume `json:"resume,omitempty" xml:"resume,omitempty" type:"Repeated"`
	// The AG-UI run ID for the current run. Must be explicitly provided as a string. Empty strings are allowed and the downstream service generates the ID. Missing or null values are rejected.
	//
	// example:
	//
	// run-1
	RunId *string `json:"runId,omitempty" xml:"runId,omitempty"`
	// The AG-UI native state. Accepts any JSON value, including null. This parameter is not used by the current downstream service.
	//
	// example:
	//
	// {}
	State interface{} `json:"state,omitempty" xml:"state,omitempty"`
	// The AG-UI thread ID. Must be explicitly provided as a string. If not empty, only 32 lowercase hexadecimal characters [0-9a-f]{32} are accepted. A regular run can be created or resumed by using this ID. If an empty string is provided, the server generates a thread ID. A resume operation must use an existing thread ID. Missing or null values are rejected. This endpoint only accepts native requests and does not require the stream parameter.
	//
	// example:
	//
	// abcdef0123456789abcdef0123456789
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
	// The AG-UI native tool definitions. The name and description are strings, and parameters is an opaque JSON Schema. Accepted and passed through. The current downstream service only logs a warning and ignores it. Frontend tool injection is not supported. If omitted, it is processed as an empty array. Null values are not accepted.
	//
	// example:
	//
	// []
	Tools []*InvokeAgentRequestTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s InvokeAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s InvokeAgentRequest) GoString() string {
	return s.String()
}

func (s *InvokeAgentRequest) GetContext() []*InvokeAgentRequestContext {
	return s.Context
}

func (s *InvokeAgentRequest) GetForwardedProps() *InvokeAgentRequestForwardedProps {
	return s.ForwardedProps
}

func (s *InvokeAgentRequest) GetMessages() []*InvokeAgentRequestMessages {
	return s.Messages
}

func (s *InvokeAgentRequest) GetParentRunId() *string {
	return s.ParentRunId
}

func (s *InvokeAgentRequest) GetResume() []*InvokeAgentRequestResume {
	return s.Resume
}

func (s *InvokeAgentRequest) GetRunId() *string {
	return s.RunId
}

func (s *InvokeAgentRequest) GetState() interface{} {
	return s.State
}

func (s *InvokeAgentRequest) GetThreadId() *string {
	return s.ThreadId
}

func (s *InvokeAgentRequest) GetTools() []*InvokeAgentRequestTools {
	return s.Tools
}

func (s *InvokeAgentRequest) SetContext(v []*InvokeAgentRequestContext) *InvokeAgentRequest {
	s.Context = v
	return s
}

func (s *InvokeAgentRequest) SetForwardedProps(v *InvokeAgentRequestForwardedProps) *InvokeAgentRequest {
	s.ForwardedProps = v
	return s
}

func (s *InvokeAgentRequest) SetMessages(v []*InvokeAgentRequestMessages) *InvokeAgentRequest {
	s.Messages = v
	return s
}

func (s *InvokeAgentRequest) SetParentRunId(v string) *InvokeAgentRequest {
	s.ParentRunId = &v
	return s
}

func (s *InvokeAgentRequest) SetResume(v []*InvokeAgentRequestResume) *InvokeAgentRequest {
	s.Resume = v
	return s
}

func (s *InvokeAgentRequest) SetRunId(v string) *InvokeAgentRequest {
	s.RunId = &v
	return s
}

func (s *InvokeAgentRequest) SetState(v interface{}) *InvokeAgentRequest {
	s.State = v
	return s
}

func (s *InvokeAgentRequest) SetThreadId(v string) *InvokeAgentRequest {
	s.ThreadId = &v
	return s
}

func (s *InvokeAgentRequest) SetTools(v []*InvokeAgentRequestTools) *InvokeAgentRequest {
	s.Tools = v
	return s
}

func (s *InvokeAgentRequest) Validate() error {
	if s.Context != nil {
		for _, item := range s.Context {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ForwardedProps != nil {
		if err := s.ForwardedProps.Validate(); err != nil {
			return err
		}
	}
	if s.Messages != nil {
		for _, item := range s.Messages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Resume != nil {
		for _, item := range s.Resume {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Tools != nil {
		for _, item := range s.Tools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type InvokeAgentRequestContext struct {
	// The description of the orchestration template.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The environment variable value.
	//
	// This parameter is required.
	//
	// example:
	//
	// value
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s InvokeAgentRequestContext) String() string {
	return dara.Prettify(s)
}

func (s InvokeAgentRequestContext) GoString() string {
	return s.String()
}

func (s *InvokeAgentRequestContext) GetDescription() *string {
	return s.Description
}

func (s *InvokeAgentRequestContext) GetValue() *string {
	return s.Value
}

func (s *InvokeAgentRequestContext) SetDescription(v string) *InvokeAgentRequestContext {
	s.Description = &v
	return s
}

func (s *InvokeAgentRequestContext) SetValue(v string) *InvokeAgentRequestContext {
	s.Value = &v
	return s
}

func (s *InvokeAgentRequestContext) Validate() error {
	return dara.Validate(s)
}

type InvokeAgentRequestForwardedProps struct {
	// Specifies whether to enable thinking.
	//
	// example:
	//
	// true
	EnableThinking *bool `json:"enableThinking,omitempty" xml:"enableThinking,omitempty"`
	// The query language. Valid values:
	//
	// - zh: Chinese.
	//
	// - en: English.
	//
	// example:
	//
	// zh
	Language *string `json:"language,omitempty" xml:"language,omitempty"`
	// The source.
	//
	// example:
	//
	// user
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s InvokeAgentRequestForwardedProps) String() string {
	return dara.Prettify(s)
}

func (s InvokeAgentRequestForwardedProps) GoString() string {
	return s.String()
}

func (s *InvokeAgentRequestForwardedProps) GetEnableThinking() *bool {
	return s.EnableThinking
}

func (s *InvokeAgentRequestForwardedProps) GetLanguage() *string {
	return s.Language
}

func (s *InvokeAgentRequestForwardedProps) GetSource() *string {
	return s.Source
}

func (s *InvokeAgentRequestForwardedProps) SetEnableThinking(v bool) *InvokeAgentRequestForwardedProps {
	s.EnableThinking = &v
	return s
}

func (s *InvokeAgentRequestForwardedProps) SetLanguage(v string) *InvokeAgentRequestForwardedProps {
	s.Language = &v
	return s
}

func (s *InvokeAgentRequestForwardedProps) SetSource(v string) *InvokeAgentRequestForwardedProps {
	s.Source = &v
	return s
}

func (s *InvokeAgentRequestForwardedProps) Validate() error {
	return dara.Validate(s)
}

type InvokeAgentRequestMessages struct {
	// The plain text content. This parameter can be omitted when an assistant message only calls tools. Currently, only the text of the last user message is consumed.
	//
	// example:
	//
	// hello
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The encrypted content used to invoke a tool. The example is only a placeholder value.
	//
	// example:
	//
	// ""
	EncryptedValue *string `json:"encryptedValue,omitempty" xml:"encryptedValue,omitempty"`
	// The message ID.
	//
	// example:
	//
	// 64ea4d94937a4c5c84e2b3b814d14696
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The metadata.
	//
	// example:
	//
	// {}
	Metadata map[string]interface{} `json:"metadata,omitempty" xml:"metadata,omitempty"`
	// The name.
	//
	// example:
	//
	// n-1
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The message role. Valid values: user, developer, system, assistant, and tool. A user message requires text content. An assistant message can contain only toolCalls. A tool message requires content and toolCallId. Multimodal input is not declared in the current phase.
	//
	// example:
	//
	// user
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// The sub-agent call ID.
	//
	// example:
	//
	// 64ea4d94937a4c5c84e2b3b814d14696
	SubagentRunId *string `json:"subagentRunId,omitempty" xml:"subagentRunId,omitempty"`
	// Required when role is set to tool. References the tool_call ID from the previous Mobile-Use Agent response.
	//
	// example:
	//
	// 64ea4d94937a4c5c84e2b3b814d14696
	ToolCallId *string `json:"toolCallId,omitempty" xml:"toolCallId,omitempty"`
	// A structured tool invoke in a historical assistant message. The id, type, and function returned by the server are preserved.
	ToolCalls []*InvokeAgentRequestMessagesToolCalls `json:"toolCalls,omitempty" xml:"toolCalls,omitempty" type:"Repeated"`
}

func (s InvokeAgentRequestMessages) String() string {
	return dara.Prettify(s)
}

func (s InvokeAgentRequestMessages) GoString() string {
	return s.String()
}

func (s *InvokeAgentRequestMessages) GetContent() *string {
	return s.Content
}

func (s *InvokeAgentRequestMessages) GetEncryptedValue() *string {
	return s.EncryptedValue
}

func (s *InvokeAgentRequestMessages) GetId() *string {
	return s.Id
}

func (s *InvokeAgentRequestMessages) GetMetadata() map[string]interface{} {
	return s.Metadata
}

func (s *InvokeAgentRequestMessages) GetName() *string {
	return s.Name
}

func (s *InvokeAgentRequestMessages) GetRole() *string {
	return s.Role
}

func (s *InvokeAgentRequestMessages) GetSubagentRunId() *string {
	return s.SubagentRunId
}

func (s *InvokeAgentRequestMessages) GetToolCallId() *string {
	return s.ToolCallId
}

func (s *InvokeAgentRequestMessages) GetToolCalls() []*InvokeAgentRequestMessagesToolCalls {
	return s.ToolCalls
}

func (s *InvokeAgentRequestMessages) SetContent(v string) *InvokeAgentRequestMessages {
	s.Content = &v
	return s
}

func (s *InvokeAgentRequestMessages) SetEncryptedValue(v string) *InvokeAgentRequestMessages {
	s.EncryptedValue = &v
	return s
}

func (s *InvokeAgentRequestMessages) SetId(v string) *InvokeAgentRequestMessages {
	s.Id = &v
	return s
}

func (s *InvokeAgentRequestMessages) SetMetadata(v map[string]interface{}) *InvokeAgentRequestMessages {
	s.Metadata = v
	return s
}

func (s *InvokeAgentRequestMessages) SetName(v string) *InvokeAgentRequestMessages {
	s.Name = &v
	return s
}

func (s *InvokeAgentRequestMessages) SetRole(v string) *InvokeAgentRequestMessages {
	s.Role = &v
	return s
}

func (s *InvokeAgentRequestMessages) SetSubagentRunId(v string) *InvokeAgentRequestMessages {
	s.SubagentRunId = &v
	return s
}

func (s *InvokeAgentRequestMessages) SetToolCallId(v string) *InvokeAgentRequestMessages {
	s.ToolCallId = &v
	return s
}

func (s *InvokeAgentRequestMessages) SetToolCalls(v []*InvokeAgentRequestMessagesToolCalls) *InvokeAgentRequestMessages {
	s.ToolCalls = v
	return s
}

func (s *InvokeAgentRequestMessages) Validate() error {
	if s.ToolCalls != nil {
		for _, item := range s.ToolCalls {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type InvokeAgentRequestMessagesToolCalls struct {
	// The encrypted content. The example is an invalid placeholder value and does not contain real ciphertext.
	//
	// example:
	//
	// ""
	EncryptedValue *string `json:"encryptedValue,omitempty" xml:"encryptedValue,omitempty"`
	// The function information of the historical tool invoke, including the name and arguments in JSON string format. The actual return values should be preserved in subsequent turns.
	//
	// example:
	//
	// {"name": "xxx", "arguments": "xxx"}
	Function *InvokeAgentRequestMessagesToolCallsFunction `json:"function,omitempty" xml:"function,omitempty" type:"Struct"`
	// The trigger ID.
	//
	// example:
	//
	// 64ea4d94937a4c5c84e2b3b814d14696
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The metadata.
	//
	// example:
	//
	// {}
	Metadata map[string]interface{} `json:"metadata,omitempty" xml:"metadata,omitempty"`
	// The tool invoke type. Fixed to function.
	//
	// example:
	//
	// function
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s InvokeAgentRequestMessagesToolCalls) String() string {
	return dara.Prettify(s)
}

func (s InvokeAgentRequestMessagesToolCalls) GoString() string {
	return s.String()
}

func (s *InvokeAgentRequestMessagesToolCalls) GetEncryptedValue() *string {
	return s.EncryptedValue
}

func (s *InvokeAgentRequestMessagesToolCalls) GetFunction() *InvokeAgentRequestMessagesToolCallsFunction {
	return s.Function
}

func (s *InvokeAgentRequestMessagesToolCalls) GetId() *string {
	return s.Id
}

func (s *InvokeAgentRequestMessagesToolCalls) GetMetadata() map[string]interface{} {
	return s.Metadata
}

func (s *InvokeAgentRequestMessagesToolCalls) GetType() *string {
	return s.Type
}

func (s *InvokeAgentRequestMessagesToolCalls) SetEncryptedValue(v string) *InvokeAgentRequestMessagesToolCalls {
	s.EncryptedValue = &v
	return s
}

func (s *InvokeAgentRequestMessagesToolCalls) SetFunction(v *InvokeAgentRequestMessagesToolCallsFunction) *InvokeAgentRequestMessagesToolCalls {
	s.Function = v
	return s
}

func (s *InvokeAgentRequestMessagesToolCalls) SetId(v string) *InvokeAgentRequestMessagesToolCalls {
	s.Id = &v
	return s
}

func (s *InvokeAgentRequestMessagesToolCalls) SetMetadata(v map[string]interface{}) *InvokeAgentRequestMessagesToolCalls {
	s.Metadata = v
	return s
}

func (s *InvokeAgentRequestMessagesToolCalls) SetType(v string) *InvokeAgentRequestMessagesToolCalls {
	s.Type = &v
	return s
}

func (s *InvokeAgentRequestMessagesToolCalls) Validate() error {
	if s.Function != nil {
		if err := s.Function.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type InvokeAgentRequestMessagesToolCallsFunction struct {
	// The JSON string of the tool invoke parameters, not an expanded object.
	//
	// example:
	//
	// {}
	Arguments *string `json:"arguments,omitempty" xml:"arguments,omitempty"`
	// The function name.
	//
	// example:
	//
	// navy
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s InvokeAgentRequestMessagesToolCallsFunction) String() string {
	return dara.Prettify(s)
}

func (s InvokeAgentRequestMessagesToolCallsFunction) GoString() string {
	return s.String()
}

func (s *InvokeAgentRequestMessagesToolCallsFunction) GetArguments() *string {
	return s.Arguments
}

func (s *InvokeAgentRequestMessagesToolCallsFunction) GetName() *string {
	return s.Name
}

func (s *InvokeAgentRequestMessagesToolCallsFunction) SetArguments(v string) *InvokeAgentRequestMessagesToolCallsFunction {
	s.Arguments = &v
	return s
}

func (s *InvokeAgentRequestMessagesToolCallsFunction) SetName(v string) *InvokeAgentRequestMessagesToolCallsFunction {
	s.Name = &v
	return s
}

func (s *InvokeAgentRequestMessagesToolCallsFunction) Validate() error {
	return dara.Validate(s)
}

type InvokeAgentRequestResume struct {
	// Corresponds to outcome.interrupts[].id, not toolCallId.
	//
	// example:
	//
	// i-1
	InterruptId *string `json:"interruptId,omitempty" xml:"interruptId,omitempty"`
	// The arbitrary JSON response. Tool approval uses an object with decision=yes/no, and ask_human uses a string.
	//
	// example:
	//
	// {"decision":"yes"}
	Payload interface{} `json:"payload,omitempty" xml:"payload,omitempty"`
	// The response status. Valid values: resolved and cancelled. Both approval and rejection use resolved, which is distinguished by payload.decision.
	//
	// example:
	//
	// resolved
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s InvokeAgentRequestResume) String() string {
	return dara.Prettify(s)
}

func (s InvokeAgentRequestResume) GoString() string {
	return s.String()
}

func (s *InvokeAgentRequestResume) GetInterruptId() *string {
	return s.InterruptId
}

func (s *InvokeAgentRequestResume) GetPayload() interface{} {
	return s.Payload
}

func (s *InvokeAgentRequestResume) GetStatus() *string {
	return s.Status
}

func (s *InvokeAgentRequestResume) SetInterruptId(v string) *InvokeAgentRequestResume {
	s.InterruptId = &v
	return s
}

func (s *InvokeAgentRequestResume) SetPayload(v interface{}) *InvokeAgentRequestResume {
	s.Payload = v
	return s
}

func (s *InvokeAgentRequestResume) SetStatus(v string) *InvokeAgentRequestResume {
	s.Status = &v
	return s
}

func (s *InvokeAgentRequestResume) Validate() error {
	return dara.Validate(s)
}

type InvokeAgentRequestTools struct {
	// The description of the check item.
	//
	// This parameter is required.
	//
	// example:
	//
	// description
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The metadata.
	//
	// example:
	//
	// {}
	Metadata map[string]interface{} `json:"metadata,omitempty" xml:"metadata,omitempty"`
	// The environment variable name.
	//
	// This parameter is required.
	//
	// example:
	//
	// cluster-qa-icloud-edge-ohttp
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The optional JSON Schema for tool parameters. Cannot be null. The internal structure is defined by the tool.
	//
	// example:
	//
	// {\"region\": \"cn-shanghai\", \"vpcId\": \"vpc-uf6bnhlxne8enjurxxjv4\", \"functionName\": \"filemgr-cn-shanghai-334a349cd2\", \"mountPointsServerAddr\": \"334a349cd2-umc45.cn-shanghai.nas.aliyuncs.com\"}
	Parameters interface{} `json:"parameters,omitempty" xml:"parameters,omitempty"`
}

func (s InvokeAgentRequestTools) String() string {
	return dara.Prettify(s)
}

func (s InvokeAgentRequestTools) GoString() string {
	return s.String()
}

func (s *InvokeAgentRequestTools) GetDescription() *string {
	return s.Description
}

func (s *InvokeAgentRequestTools) GetMetadata() map[string]interface{} {
	return s.Metadata
}

func (s *InvokeAgentRequestTools) GetName() *string {
	return s.Name
}

func (s *InvokeAgentRequestTools) GetParameters() interface{} {
	return s.Parameters
}

func (s *InvokeAgentRequestTools) SetDescription(v string) *InvokeAgentRequestTools {
	s.Description = &v
	return s
}

func (s *InvokeAgentRequestTools) SetMetadata(v map[string]interface{}) *InvokeAgentRequestTools {
	s.Metadata = v
	return s
}

func (s *InvokeAgentRequestTools) SetName(v string) *InvokeAgentRequestTools {
	s.Name = &v
	return s
}

func (s *InvokeAgentRequestTools) SetParameters(v interface{}) *InvokeAgentRequestTools {
	s.Parameters = v
	return s
}

func (s *InvokeAgentRequestTools) Validate() error {
	return dara.Validate(s)
}
