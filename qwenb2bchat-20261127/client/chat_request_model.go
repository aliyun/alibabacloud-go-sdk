// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChatRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommunication(v *ChatRequestCommunication) *ChatRequest
	GetCommunication() *ChatRequestCommunication
	SetData(v *ChatRequestData) *ChatRequest
	GetData() *ChatRequestData
	SetParams(v *ChatRequestParams) *ChatRequest
	GetParams() *ChatRequestParams
}

type ChatRequest struct {
	// Required object. Carries the business request ID, customer session, and history ownership. The business application or user identity is provided according to credential binding or delegation rules. It is not a container for POP system UIDs.
	//
	// This parameter is required.
	Communication *ChatRequestCommunication `json:"communication,omitempty" xml:"communication,omitempty" type:"Struct"`
	// Required object. Only messages is accepted. No default value.
	//
	// This parameter is required.
	Data *ChatRequestData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// Optional business parameter object, cannot be null. responseStreaming selects the response format, and historyOwner is filled in communication. Agent extensions forward JSON values and are used only after explicit agreement with the selected agent. Extension types, allowed values, default values, and combination constraints are subject to the integration conventions of the selected agent.
	Params *ChatRequestParams `json:"params,omitempty" xml:"params,omitempty" type:"Struct"`
}

func (s ChatRequest) String() string {
	return dara.Prettify(s)
}

func (s ChatRequest) GoString() string {
	return s.String()
}

func (s *ChatRequest) GetCommunication() *ChatRequestCommunication {
	return s.Communication
}

func (s *ChatRequest) GetData() *ChatRequestData {
	return s.Data
}

func (s *ChatRequest) GetParams() *ChatRequestParams {
	return s.Params
}

func (s *ChatRequest) SetCommunication(v *ChatRequestCommunication) *ChatRequest {
	s.Communication = v
	return s
}

func (s *ChatRequest) SetData(v *ChatRequestData) *ChatRequest {
	s.Data = v
	return s
}

func (s *ChatRequest) SetParams(v *ChatRequestParams) *ChatRequest {
	s.Params = v
	return s
}

func (s *ChatRequest) Validate() error {
	if s.Communication != nil {
		if err := s.Communication.Validate(); err != nil {
			return err
		}
	}
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	if s.Params != nil {
		if err := s.Params.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ChatRequestCommunication struct {
	// Conditionally required, depending on the application authorization of the business credentials. Can be omitted for fixed applications. If provided, it must match the bound value. Provided according to authorization in delegation scenarios. The identity value must be non-empty, up to 256 characters, and contain no leading or trailing whitespace or control characters. Example: example-app.
	//
	// example:
	//
	// example-app
	AppId *string `json:"appId,omitempty" xml:"appId,omitempty"`
	// Optional string. If omitted, no value is added and it is passed as is. Empty strings are allowed, but null or non-strings are not accepted. Example: customer-service. Not used as a trusted authentication identity.
	//
	// example:
	//
	// customer-service
	AppScene *string `json:"appScene,omitempty" xml:"appScene,omitempty"`
	// Required for each turn. GATEWAY or CLIENT, case-sensitive, no default. For GATEWAY, pass only the user message for the current turn. For CLIENT, pass paired user/assistant history and the user message for the current turn. Cannot be switched after the initial determination, otherwise a 409 error is returned. Must be placed in communication.historyOwner, not at the top level or in params.
	//
	// This parameter is required.
	//
	// example:
	//
	// GATEWAY
	HistoryOwner *string `json:"historyOwner,omitempty" xml:"historyOwner,omitempty"`
	// Required. Must be exactly the same as X-Request-Id. The format is [A-Za-z0-9._:-]{1,128}. The gw-ingress- prefix is not allowed. Example: chat-20261118-001. Used for correlation, not as an execution deduplication token.
	//
	// This parameter is required.
	//
	// example:
	//
	// chat-20261118-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Required. The session ID created by the customer, matching [A-Za-z0-9._:-]{1,512}, such as conversation-001. Reused when continuing the conversation in the same session, keeping the same identity and historyOwner. No default value. It is different from the business user identifier, order number, or service instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// conversation-001
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// Optional object. If omitted, the user identity remains anonymous. It does not become required simply because user mapping is configured. Explicit user values are validated against credential binding/delegation rules. Other fields are optional context.
	UserInfo *ChatRequestCommunicationUserInfo `json:"userInfo,omitempty" xml:"userInfo,omitempty" type:"Struct"`
}

func (s ChatRequestCommunication) String() string {
	return dara.Prettify(s)
}

func (s ChatRequestCommunication) GoString() string {
	return s.String()
}

func (s *ChatRequestCommunication) GetAppId() *string {
	return s.AppId
}

func (s *ChatRequestCommunication) GetAppScene() *string {
	return s.AppScene
}

func (s *ChatRequestCommunication) GetHistoryOwner() *string {
	return s.HistoryOwner
}

func (s *ChatRequestCommunication) GetRequestId() *string {
	return s.RequestId
}

func (s *ChatRequestCommunication) GetSessionId() *string {
	return s.SessionId
}

func (s *ChatRequestCommunication) GetUserInfo() *ChatRequestCommunicationUserInfo {
	return s.UserInfo
}

func (s *ChatRequestCommunication) SetAppId(v string) *ChatRequestCommunication {
	s.AppId = &v
	return s
}

func (s *ChatRequestCommunication) SetAppScene(v string) *ChatRequestCommunication {
	s.AppScene = &v
	return s
}

func (s *ChatRequestCommunication) SetHistoryOwner(v string) *ChatRequestCommunication {
	s.HistoryOwner = &v
	return s
}

func (s *ChatRequestCommunication) SetRequestId(v string) *ChatRequestCommunication {
	s.RequestId = &v
	return s
}

func (s *ChatRequestCommunication) SetSessionId(v string) *ChatRequestCommunication {
	s.SessionId = &v
	return s
}

func (s *ChatRequestCommunication) SetUserInfo(v *ChatRequestCommunicationUserInfo) *ChatRequestCommunication {
	s.UserInfo = v
	return s
}

func (s *ChatRequestCommunication) Validate() error {
	if s.UserInfo != nil {
		if err := s.UserInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ChatRequestCommunicationUserInfo struct {
	// Optional string, up to 256 UTF-16 code units. null is not accepted. Passing an empty string for plain text requests can pass gateway validation. If the current turn or history messages contain media, it must be a non-whitespace string without control characters when provided. Omit if not used. Example: device-001.
	//
	// example:
	//
	// device-001
	DeviceId *string `json:"deviceId,omitempty" xml:"deviceId,omitempty"`
	// Can always be omitted. If omitted, the user remains anonymous and user memory is not enabled. It does not automatically become required because user mapping is configured. If explicitly provided, it is validated against the user binding/delegation rules of the business credentials. Not an Alibaba Cloud UID. Must be non-empty, up to 256 characters, and contain no leading or trailing whitespace or control characters. Example: user-001.
	//
	// example:
	//
	// user-001
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// Optional string. If omitted, no value is added. The business user IP declared by the customer, not used to replace the trusted source IP identified by the gateway. Empty strings are allowed, but null is not accepted. Example: 192.0.2.10.
	//
	// example:
	//
	// 192.0.2.10
	UserIp *string `json:"userIp,omitempty" xml:"userIp,omitempty"`
	// Optional string. If omitted, no value is added. Empty strings are allowed, but null is not accepted. Example: Sample User.
	//
	// example:
	//
	// Sample User
	UserName *string `json:"userName,omitempty" xml:"userName,omitempty"`
}

func (s ChatRequestCommunicationUserInfo) String() string {
	return dara.Prettify(s)
}

func (s ChatRequestCommunicationUserInfo) GoString() string {
	return s.String()
}

func (s *ChatRequestCommunicationUserInfo) GetDeviceId() *string {
	return s.DeviceId
}

func (s *ChatRequestCommunicationUserInfo) GetUserId() *string {
	return s.UserId
}

func (s *ChatRequestCommunicationUserInfo) GetUserIp() *string {
	return s.UserIp
}

func (s *ChatRequestCommunicationUserInfo) GetUserName() *string {
	return s.UserName
}

func (s *ChatRequestCommunicationUserInfo) SetDeviceId(v string) *ChatRequestCommunicationUserInfo {
	s.DeviceId = &v
	return s
}

func (s *ChatRequestCommunicationUserInfo) SetUserId(v string) *ChatRequestCommunicationUserInfo {
	s.UserId = &v
	return s
}

func (s *ChatRequestCommunicationUserInfo) SetUserIp(v string) *ChatRequestCommunicationUserInfo {
	s.UserIp = &v
	return s
}

func (s *ChatRequestCommunicationUserInfo) SetUserName(v string) *ChatRequestCommunicationUserInfo {
	s.UserName = &v
	return s
}

func (s *ChatRequestCommunicationUserInfo) Validate() error {
	return dara.Validate(s)
}

type ChatRequestData struct {
	// Required non-empty array. For GATEWAY, exactly one user message for the current turn per round. For CLIENT, zero to multiple complete pairs of user/assistant history, followed by the user message for the current turn. The number of history messages is limited by the tenant policy. Each message can only have role and content.
	//
	// This parameter is required.
	Messages []*ChatRequestDataMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
}

func (s ChatRequestData) String() string {
	return dara.Prettify(s)
}

func (s ChatRequestData) GoString() string {
	return s.String()
}

func (s *ChatRequestData) GetMessages() []*ChatRequestDataMessages {
	return s.Messages
}

func (s *ChatRequestData) SetMessages(v []*ChatRequestDataMessages) *ChatRequestData {
	s.Messages = v
	return s
}

func (s *ChatRequestData) Validate() error {
	if s.Messages != nil {
		for _, item := range s.Messages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ChatRequestDataMessages struct {
	// Required. For text, you can directly pass a string, or use a content block with type=text and fill in text. When image input is enabled, use a content block with type=image_url and fill in imageUrl. Image references can be non-empty strings or objects containing only url, with the value being an HTTPS image URL accessible by the service or a complete Base64 Data URL. Compatible with type=image and the identically named image field. For each block, fill in only the type and the corresponding content field. assistant history only accepts text. If you have confirmed that the agent in use has file input enabled, provide the file URL according to the integration conventions of that agent. For image examples, see Appendix A.
	//
	// This parameter is required.
	//
	// example:
	//
	// Hello, please introduce today\"s tech news
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// Required. Only user or assistant, case-sensitive. Both hosting modes end with the user message for the current turn. system, tool, unknown roles, or two consecutive user messages are not accepted. assistant can only be text history.
	//
	// This parameter is required.
	//
	// example:
	//
	// user
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
}

func (s ChatRequestDataMessages) String() string {
	return dara.Prettify(s)
}

func (s ChatRequestDataMessages) GoString() string {
	return s.String()
}

func (s *ChatRequestDataMessages) GetContent() interface{} {
	return s.Content
}

func (s *ChatRequestDataMessages) GetRole() *string {
	return s.Role
}

func (s *ChatRequestDataMessages) SetContent(v interface{}) *ChatRequestDataMessages {
	s.Content = v
	return s
}

func (s *ChatRequestDataMessages) SetRole(v string) *ChatRequestDataMessages {
	s.Role = &v
	return s
}

func (s *ChatRequestDataMessages) Validate() error {
	return dara.Validate(s)
}

type ChatRequestParams struct {
	// Optional. Use the exact string debug_level=DEBUG1 to request joint debugging and diagnostics. When public diagnostic results are generated, they can be read in data.debug. Fields are allowed to be missing.
	//
	// example:
	//
	// debug_level=DEBUG1
	Debug interface{} `json:"debug,omitempty" xml:"debug,omitempty"`
	// Optional string. The exact string true requests deep thinking, while the string false or omission uses normal routing. The JSON boolean value true does not enable deep thinking in the hub. Deep thinking also requires the corresponding capability to be enabled.
	//
	// example:
	//
	// true
	Deepthink *string `json:"deepthink,omitempty" xml:"deepthink,omitempty"`
	// Optional string. Selects the agent to use for the current turn, which must be an exact match for the authorization scope. Cannot be null, empty, or contain leading or trailing whitespace characters. Returns 403 DIRECT_AGENT_FORBIDDEN if lacking authorization. Medical Q&A with authorization uses med_qa, and learning Q&A uses study_qa. If omitted, the service default processing method is used.
	//
	// example:
	//
	// med_qa
	DirectAgent *string `json:"directAgent,omitempty" xml:"directAgent,omitempty"`
	// Optional boolean value. Controls text-image mixed layout output when enabled by the selected agent. The gateway retains and passes it down. Default behavior and supported card types are subject to the agent contract, and no unified default is assumed. Public messages and cards are still parsed according to mimeType/metaData.
	//
	// example:
	//
	// true
	EnableTextImageMixed *bool `json:"enableTextImageMixed,omitempty" xml:"enableTextImageMixed,omitempty"`
	// Optional. Support, range, default, and combination constraints are determined by the selected agent. The gateway does not fabricate a unified default.
	//
	// example:
	//
	// 1024
	MaxTokens *int32 `json:"maxTokens,omitempty" xml:"maxTokens,omitempty"`
	// Optional JSON boolean value. true requests the gateway to read the business response aloud, requiring HTTP audio resources to be enabled and the response to contain readable text. false or omission does not request additional speech. JSON responses may contain audioFrames, and SSE may have separate audio events.
	//
	// example:
	//
	// false
	OutputAudio *bool `json:"outputAudio,omitempty" xml:"outputAudio,omitempty"`
	// Optional JSON boolean value. false returns a single complete JSON, and true returns SSE. If omitted, SSE is used if the actual back-to-origin Accept contains text/event-stream or X-DashScope-SSE is enable; otherwise, JSON is used. Strings, numbers, and null are all invalid. It is recommended to pass the value explicitly.
	//
	// example:
	//
	// false
	ResponseStreaming *bool `json:"responseStreaming,omitempty" xml:"responseStreaming,omitempty"`
	// Optional. Support, range, default, and combination constraints are determined by the selected agent. The gateway does not fabricate a unified default.
	//
	// example:
	//
	// 0.7
	Temperature *float32 `json:"temperature,omitempty" xml:"temperature,omitempty"`
	// Optional. Support, range, default, and combination constraints are determined by the selected agent. The gateway does not fabricate a unified default.
	//
	// example:
	//
	// 0.8
	TopP *float32 `json:"topP,omitempty" xml:"topP,omitempty"`
}

func (s ChatRequestParams) String() string {
	return dara.Prettify(s)
}

func (s ChatRequestParams) GoString() string {
	return s.String()
}

func (s *ChatRequestParams) GetDebug() interface{} {
	return s.Debug
}

func (s *ChatRequestParams) GetDeepthink() *string {
	return s.Deepthink
}

func (s *ChatRequestParams) GetDirectAgent() *string {
	return s.DirectAgent
}

func (s *ChatRequestParams) GetEnableTextImageMixed() *bool {
	return s.EnableTextImageMixed
}

func (s *ChatRequestParams) GetMaxTokens() *int32 {
	return s.MaxTokens
}

func (s *ChatRequestParams) GetOutputAudio() *bool {
	return s.OutputAudio
}

func (s *ChatRequestParams) GetResponseStreaming() *bool {
	return s.ResponseStreaming
}

func (s *ChatRequestParams) GetTemperature() *float32 {
	return s.Temperature
}

func (s *ChatRequestParams) GetTopP() *float32 {
	return s.TopP
}

func (s *ChatRequestParams) SetDebug(v interface{}) *ChatRequestParams {
	s.Debug = v
	return s
}

func (s *ChatRequestParams) SetDeepthink(v string) *ChatRequestParams {
	s.Deepthink = &v
	return s
}

func (s *ChatRequestParams) SetDirectAgent(v string) *ChatRequestParams {
	s.DirectAgent = &v
	return s
}

func (s *ChatRequestParams) SetEnableTextImageMixed(v bool) *ChatRequestParams {
	s.EnableTextImageMixed = &v
	return s
}

func (s *ChatRequestParams) SetMaxTokens(v int32) *ChatRequestParams {
	s.MaxTokens = &v
	return s
}

func (s *ChatRequestParams) SetOutputAudio(v bool) *ChatRequestParams {
	s.OutputAudio = &v
	return s
}

func (s *ChatRequestParams) SetResponseStreaming(v bool) *ChatRequestParams {
	s.ResponseStreaming = &v
	return s
}

func (s *ChatRequestParams) SetTemperature(v float32) *ChatRequestParams {
	s.Temperature = &v
	return s
}

func (s *ChatRequestParams) SetTopP(v float32) *ChatRequestParams {
	s.TopP = &v
	return s
}

func (s *ChatRequestParams) Validate() error {
	return dara.Validate(s)
}
