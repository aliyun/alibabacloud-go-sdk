// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendAsyncChatMessageShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SendAsyncChatMessageShrinkRequest
	GetAppToken() *string
	SetAutoPreference(v string) *SendAsyncChatMessageShrinkRequest
	GetAutoPreference() *string
	SetContent(v string) *SendAsyncChatMessageShrinkRequest
	GetContent() *string
	SetContentType(v string) *SendAsyncChatMessageShrinkRequest
	GetContentType() *string
	SetContextItemsShrink(v string) *SendAsyncChatMessageShrinkRequest
	GetContextItemsShrink() *string
	SetDigitalEmployeeNameShrink(v string) *SendAsyncChatMessageShrinkRequest
	GetDigitalEmployeeNameShrink() *string
	SetDirectChat(v bool) *SendAsyncChatMessageShrinkRequest
	GetDirectChat() *bool
	SetDirectMaxHistoryRounds(v interface{}) *SendAsyncChatMessageShrinkRequest
	GetDirectMaxHistoryRounds() interface{}
	SetEnableWebSearch(v bool) *SendAsyncChatMessageShrinkRequest
	GetEnableWebSearch() *bool
	SetFilesShrink(v string) *SendAsyncChatMessageShrinkRequest
	GetFilesShrink() *string
	SetLocale(v string) *SendAsyncChatMessageShrinkRequest
	GetLocale() *string
	SetMcpCredentialParametersShrink(v string) *SendAsyncChatMessageShrinkRequest
	GetMcpCredentialParametersShrink() *string
	SetModel(v string) *SendAsyncChatMessageShrinkRequest
	GetModel() *string
	SetOpsUserCode(v string) *SendAsyncChatMessageShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SendAsyncChatMessageShrinkRequest
	GetOpsUserId() *string
	SetReuseLastSession(v bool) *SendAsyncChatMessageShrinkRequest
	GetReuseLastSession() *bool
	SetSegmentsShrink(v string) *SendAsyncChatMessageShrinkRequest
	GetSegmentsShrink() *string
	SetSessionId(v string) *SendAsyncChatMessageShrinkRequest
	GetSessionId() *string
	SetStream(v bool) *SendAsyncChatMessageShrinkRequest
	GetStream() *bool
	SetTaskExecutionShrink(v string) *SendAsyncChatMessageShrinkRequest
	GetTaskExecutionShrink() *string
	SetTenantId(v string) *SendAsyncChatMessageShrinkRequest
	GetTenantId() *string
	SetThinkingEnabled(v bool) *SendAsyncChatMessageShrinkRequest
	GetThinkingEnabled() *bool
	SetThinkingLevel(v string) *SendAsyncChatMessageShrinkRequest
	GetThinkingLevel() *string
	SetWorkMode(v string) *SendAsyncChatMessageShrinkRequest
	GetWorkMode() *string
}

type SendAsyncChatMessageShrinkRequest struct {
	// The platform application token issued by the console. If this parameter is provided, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The preference for the auto tier. Valid values: none (default), performance (prioritizes effectiveness), and credit (prioritizes cost). If this parameter is not specified or is set to null, the session setting is inherited. An empty value resets the preference to none.
	//
	// example:
	//
	// credit
	AutoPreference *string `json:"autoPreference,omitempty" xml:"autoPreference,omitempty"`
	// The body of the user message.
	//
	// This parameter is required.
	//
	// example:
	//
	// Sample content
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The message type. Valid values: Text and Markdown.
	//
	// example:
	//
	// Text
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The references and annotations for the current turn.
	//
	// example:
	//
	// []
	ContextItemsShrink *string `json:"contextItems,omitempty" xml:"contextItems,omitempty"`
	// The list of digital employee names. For compatibility with the legacy format, a single string can also be passed.
	//
	// example:
	//
	// ["pcitc-magent"]
	DigitalEmployeeNameShrink *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// **[Deprecated]*	- Use workMode=direct instead. If this parameter is set to true, winnexo_chat is retained and the request is processed in direct mode at the request level.
	//
	// example:
	//
	// false
	DirectChat *bool `json:"directChat,omitempty" xml:"directChat,omitempty"`
	// The maximum number of historical turns referenced in the current turn for the direct mode. The value must be an integer ranging from 0 to 100. Default value: 0. Invalid values fall back to the original single-turn path. This parameter is ignored in non-direct modes.
	//
	// example:
	//
	// 1
	DirectMaxHistoryRounds interface{} `json:"directMaxHistoryRounds,omitempty" xml:"directMaxHistoryRounds,omitempty"`
	// Specifies whether to enable web search. Default value: false. In task execution scenarios where taskExecution is provided, the task configuration takes precedence.
	//
	// example:
	//
	// false
	EnableWebSearch *bool `json:"enableWebSearch,omitempty" xml:"enableWebSearch,omitempty"`
	// The list of file references. Each item is an object, and the fileId parameter is required. The file ID is returned by the uploadChatFile operation.
	FilesShrink *string `json:"files,omitempty" xml:"files,omitempty"`
	// The language for the current turn. Valid values: zh-CN and en-US. This parameter is used for API error messages and passed through to CodeAgent. If this parameter is omitted, the current language behavior is retained and the user settings are not modified.
	//
	// example:
	//
	// en-US
	Locale *string `json:"locale,omitempty" xml:"locale,omitempty"`
	// The Model Context Protocol (MCP) credential parameters used for the current chat turn. The keys are case-sensitive placeholder names, and the values are strings. After the asynchronous receipt is returned, the backend continues to use the values of the current turn. You must pass these parameters again for the next turn in the same session.
	//
	// example:
	//
	// {"Finance-Auth":"mcp-demo-value-20261207"}
	McpCredentialParametersShrink *string `json:"mcpCredentialParameters,omitempty" xml:"mcpCredentialParameters,omitempty"`
	// The model tier. Valid values: quick, standard, flagship, auto, or other currently available model names. The value is case-insensitive. If this parameter is not provided, the session setting is inherited. For a new session, the default value is standard.
	//
	// example:
	//
	// quick
	Model *string `json:"model,omitempty" xml:"model,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or a user attribute code. You must provide either opsUserId or opsUserCode. If both are provided, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or a user attribute code. You must provide either opsUserId or opsUserCode. If both are provided, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// Specifies whether to reuse the most recent session under the digital employee when sessionId is not provided, which is typically used in CLI scenarios. Default value: false. If this parameter is set to false, a new session is created.
	//
	// example:
	//
	// false
	ReuseLastSession *bool `json:"reuseLastSession,omitempty" xml:"reuseLastSession,omitempty"`
	// The structured segments in the message, such as session or object mentions.
	//
	// example:
	//
	// []
	SegmentsShrink *string `json:"segments,omitempty" xml:"segments,omitempty"`
	// The session ID. If this parameter is not provided, a new session is created.
	//
	// example:
	//
	// exampleSessionId
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// Specifies whether to use streaming generation. This API always generates backend content in streaming mode and writes it to the message stream. The value of this parameter does not change the response structure.
	//
	// example:
	//
	// true
	Stream *bool `json:"stream,omitempty" xml:"stream,omitempty"`
	// The task execution metadata returned by the executeScheduledTask operation. If this parameter is provided, the request is processed through the task execution pipeline.
	TaskExecutionShrink *string `json:"taskExecution,omitempty" xml:"taskExecution,omitempty"`
	// The tenant ID. This is a common parameter. If this parameter is not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// Specifies whether to explicitly override the thinking mode for the current turn. If this parameter is not provided for the auto tier, the decision model determines the behavior. If this parameter is not provided for a fixed tier, the personal settings are used. The final behavior is subject to the model capabilities and tenant switches.
	//
	// example:
	//
	// true
	ThinkingEnabled *bool `json:"thinkingEnabled,omitempty" xml:"thinkingEnabled,omitempty"`
	// The thinking intensity explicitly overridden for the current turn. If this parameter is not provided for the auto tier, the decision model determines the behavior. If this parameter is not provided for a fixed tier, the personal settings are used. The final behavior is subject to the model capabilities and tenant switches.
	//
	// example:
	//
	// high
	ThinkingLevel *string `json:"thinkingLevel,omitempty" xml:"thinkingLevel,omitempty"`
	// The session work mode. Valid values: ask (quick Q&A), work (deep work, default), and direct (direct connection mode, which does not start the sandbox, uses independent direct history controlled by directMaxHistoryRounds, and is equivalent to directChat=true). The ask and work modes are session-level. By default, continued chats inherit the session mode. To switch modes, create a new session or fork the current one. In multi-digital-employee or task execution scenarios, if ask is provided, it takes effect as work. If directChat is set to true, this parameter is ignored.
	//
	// example:
	//
	// work
	WorkMode *string `json:"workMode,omitempty" xml:"workMode,omitempty"`
}

func (s SendAsyncChatMessageShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SendAsyncChatMessageShrinkRequest) GoString() string {
	return s.String()
}

func (s *SendAsyncChatMessageShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SendAsyncChatMessageShrinkRequest) GetAutoPreference() *string {
	return s.AutoPreference
}

func (s *SendAsyncChatMessageShrinkRequest) GetContent() *string {
	return s.Content
}

func (s *SendAsyncChatMessageShrinkRequest) GetContentType() *string {
	return s.ContentType
}

func (s *SendAsyncChatMessageShrinkRequest) GetContextItemsShrink() *string {
	return s.ContextItemsShrink
}

func (s *SendAsyncChatMessageShrinkRequest) GetDigitalEmployeeNameShrink() *string {
	return s.DigitalEmployeeNameShrink
}

func (s *SendAsyncChatMessageShrinkRequest) GetDirectChat() *bool {
	return s.DirectChat
}

func (s *SendAsyncChatMessageShrinkRequest) GetDirectMaxHistoryRounds() interface{} {
	return s.DirectMaxHistoryRounds
}

func (s *SendAsyncChatMessageShrinkRequest) GetEnableWebSearch() *bool {
	return s.EnableWebSearch
}

func (s *SendAsyncChatMessageShrinkRequest) GetFilesShrink() *string {
	return s.FilesShrink
}

func (s *SendAsyncChatMessageShrinkRequest) GetLocale() *string {
	return s.Locale
}

func (s *SendAsyncChatMessageShrinkRequest) GetMcpCredentialParametersShrink() *string {
	return s.McpCredentialParametersShrink
}

func (s *SendAsyncChatMessageShrinkRequest) GetModel() *string {
	return s.Model
}

func (s *SendAsyncChatMessageShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SendAsyncChatMessageShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SendAsyncChatMessageShrinkRequest) GetReuseLastSession() *bool {
	return s.ReuseLastSession
}

func (s *SendAsyncChatMessageShrinkRequest) GetSegmentsShrink() *string {
	return s.SegmentsShrink
}

func (s *SendAsyncChatMessageShrinkRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *SendAsyncChatMessageShrinkRequest) GetStream() *bool {
	return s.Stream
}

func (s *SendAsyncChatMessageShrinkRequest) GetTaskExecutionShrink() *string {
	return s.TaskExecutionShrink
}

func (s *SendAsyncChatMessageShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SendAsyncChatMessageShrinkRequest) GetThinkingEnabled() *bool {
	return s.ThinkingEnabled
}

func (s *SendAsyncChatMessageShrinkRequest) GetThinkingLevel() *string {
	return s.ThinkingLevel
}

func (s *SendAsyncChatMessageShrinkRequest) GetWorkMode() *string {
	return s.WorkMode
}

func (s *SendAsyncChatMessageShrinkRequest) SetAppToken(v string) *SendAsyncChatMessageShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetAutoPreference(v string) *SendAsyncChatMessageShrinkRequest {
	s.AutoPreference = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetContent(v string) *SendAsyncChatMessageShrinkRequest {
	s.Content = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetContentType(v string) *SendAsyncChatMessageShrinkRequest {
	s.ContentType = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetContextItemsShrink(v string) *SendAsyncChatMessageShrinkRequest {
	s.ContextItemsShrink = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetDigitalEmployeeNameShrink(v string) *SendAsyncChatMessageShrinkRequest {
	s.DigitalEmployeeNameShrink = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetDirectChat(v bool) *SendAsyncChatMessageShrinkRequest {
	s.DirectChat = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetDirectMaxHistoryRounds(v interface{}) *SendAsyncChatMessageShrinkRequest {
	s.DirectMaxHistoryRounds = v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetEnableWebSearch(v bool) *SendAsyncChatMessageShrinkRequest {
	s.EnableWebSearch = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetFilesShrink(v string) *SendAsyncChatMessageShrinkRequest {
	s.FilesShrink = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetLocale(v string) *SendAsyncChatMessageShrinkRequest {
	s.Locale = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetMcpCredentialParametersShrink(v string) *SendAsyncChatMessageShrinkRequest {
	s.McpCredentialParametersShrink = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetModel(v string) *SendAsyncChatMessageShrinkRequest {
	s.Model = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetOpsUserCode(v string) *SendAsyncChatMessageShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetOpsUserId(v string) *SendAsyncChatMessageShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetReuseLastSession(v bool) *SendAsyncChatMessageShrinkRequest {
	s.ReuseLastSession = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetSegmentsShrink(v string) *SendAsyncChatMessageShrinkRequest {
	s.SegmentsShrink = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetSessionId(v string) *SendAsyncChatMessageShrinkRequest {
	s.SessionId = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetStream(v bool) *SendAsyncChatMessageShrinkRequest {
	s.Stream = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetTaskExecutionShrink(v string) *SendAsyncChatMessageShrinkRequest {
	s.TaskExecutionShrink = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetTenantId(v string) *SendAsyncChatMessageShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetThinkingEnabled(v bool) *SendAsyncChatMessageShrinkRequest {
	s.ThinkingEnabled = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetThinkingLevel(v string) *SendAsyncChatMessageShrinkRequest {
	s.ThinkingLevel = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) SetWorkMode(v string) *SendAsyncChatMessageShrinkRequest {
	s.WorkMode = &v
	return s
}

func (s *SendAsyncChatMessageShrinkRequest) Validate() error {
	return dara.Validate(s)
}
