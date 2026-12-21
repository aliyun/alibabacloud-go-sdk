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
	// Required. Specify requestId, sessionId, and historyOwner. If a fixed application is not bound, you must also specify appId.
	//
	// This parameter is required.
	Communication *ChatRequestCommunication `json:"communication,omitempty" xml:"communication,omitempty" type:"Struct"`
	// Required object. Only messages are accepted. No default value is provided.
	//
	// This parameter is required.
	Data *ChatRequestData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// Optional. Explicitly specify the Boolean value for responseStreaming. enableThinking controls deep thinking. For standard conversations in the Professional Edition, you can omit medQa and studyQa. The system selects medical Q&A or study tutoring based on the question. Set the corresponding switch to false to disable the capability. Specifying a study agent requires additional authorization.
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
	// Conditionally required. You can omit this parameter if the credential is bound to a fixed application. If you specify this parameter, the value must match the bound value. This parameter is required if no application is bound. If the credential restricts available applications, specify an authorized application ID. Otherwise, you can customize the name. The value must be a non-empty string of up to 256 UTF-16 code units. It cannot contain leading or trailing whitespace characters or control characters.
	//
	// example:
	//
	// my-app
	AppId *string `json:"appId,omitempty" xml:"appId,omitempty"`
	// Optional string. If omitted, no default value is added and the parameter is passed as is. Empty strings are allowed, but null or non-string values are not accepted. Example: customer-service. This parameter is not used as a trusted authentication identity.
	//
	// example:
	//
	// customer-service
	AppScene *string `json:"appScene,omitempty" xml:"appScene,omitempty"`
	// Required. GATEWAY indicates that the service manages the history. CLIENT indicates that you provide the history. Ensure session persistence by keeping this value consistent within the same session.
	//
	// This parameter is required.
	//
	// example:
	//
	// GATEWAY
	HistoryOwner *string `json:"historyOwner,omitempty" xml:"historyOwner,omitempty"`
	// Required. Use the same value as the X-Request-Id request header. The value must be 1 to 128 characters in length and can contain only letters, digits, periods, underscores, and hyphens. Colons are not allowed. The value cannot start with gw-ingress-.
	//
	// This parameter is required.
	//
	// example:
	//
	// chat-example-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Required. Generate the value for the first call and reuse it for subsequent calls in the same session. The value must be 1 to 128 characters in length and can contain only letters, digits, periods, underscores, and hyphens. Colons are not allowed.
	//
	// This parameter is required.
	//
	// example:
	//
	// chat-session-001
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// Optional object. If omitted, the user identity remains anonymous. This parameter is not automatically required even if user mapping is configured. Explicit user values are validated based on the credential binding and delegation rules. Other fields are optional context.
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
	// Optional string. The value can contain up to 256 UTF-16 code units. Null is not accepted. Passing an empty string for plain text requests can pass gateway validation. If the current or historical messages contain media, the value must be a non-blank string without control characters when provided. Omit this parameter if it is not used. Example: device-001.
	//
	// example:
	//
	// device-001
	DeviceId *string `json:"deviceId,omitempty" xml:"deviceId,omitempty"`
	// You can always omit this parameter. If omitted, the user remains anonymous and user memory is disabled. This parameter is not automatically required even if user mapping is configured. If explicitly provided, the value is validated based on the user binding and delegation rules of the business credential. This is not an Alibaba Cloud UID. The value must be a non-empty string of up to 256 characters and cannot contain leading or trailing whitespace characters or control characters. Example: user-001.
	//
	// example:
	//
	// user-001
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// Optional string. If omitted, no default value is added. This is the business user IP address declared by the customer and is not used to replace the trusted source IP address identified by the gateway. Empty strings are allowed, but null is not accepted. Example: 192.0.2.10.
	//
	// example:
	//
	// 192.0.2.10
	UserIp *string `json:"userIp,omitempty" xml:"userIp,omitempty"`
	// Optional string. If omitted, no default value is added. Empty strings are allowed, but null is not accepted. Example: Sample user.
	//
	// example:
	//
	// Sample user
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
	// Required non-empty array. For GATEWAY, pass only the user message for the current turn. For CLIENT, you can pass paired user and assistant historical messages first, followed by the user message for the current turn.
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
	// Required. For text, you can pass a string directly or use a content block with type=text and fill in the text field. If image input is activated, use a content block with type=image_url and fill in the imageUrl field. Image references can be non-empty strings or objects containing only the url field. The value must be an HTTPS image URL accessible by the service or a complete Base64 data URL. The type=image and the image field with the same name are compatible. For each block, specify only the type and the corresponding content field. The assistant history accepts only text. If file input is activated for the agent in use, provide the file URL according to the integration conventions of the agent. For image examples, see Appendix A.
	//
	// This parameter is required.
	//
	// example:
	//
	// Hello, please tell me about today\"s tech news
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// Required. The value can only be user or assistant and is case-sensitive. Both hosting modes must end with the user message for the current turn. Values such as system, tool, unknown roles, or two consecutive user messages are not accepted. The assistant role can only contain text history.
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
	// Optional. Use the exact string debug_level=DEBUG1 to request debugging and diagnostics. When public diagnostics results are generated, you can read them in data.debug. Fields can be omitted.
	//
	// example:
	//
	// debug_level=DEBUG1
	Debug interface{} `json:"debug,omitempty" xml:"debug,omitempty"`
	// Optional. Use the string true or false. For standard conversations, we recommend that you use the Boolean parameter enableThinking. If both are passed, enableThinking takes precedence.
	//
	// example:
	//
	// true
	Deepthink *string `json:"deepthink,omitempty" xml:"deepthink,omitempty"`
	// Omit this field for standard conversations. If authorized, you can set this parameter to study_qa to specify the study agent. If you are not authorized, an HTTP 403 error and PERMISSION_ERROR are returned. To directly call medical services, use MedicalAgentChat of Qwen Health.
	//
	// example:
	//
	// study_qa
	DirectAgent *string `json:"directAgent,omitempty" xml:"directAgent,omitempty"`
	// Optional Boolean value. Controls mixed text and image output when enabled by the selected agent. The gateway retains and passes down this parameter. The default behavior and supported card types follow the agent contract, and no unified default is assumed. Public messages and cards are still parsed based on mimeType and metaData.
	//
	// example:
	//
	// true
	EnableTextImageMixed *bool `json:"enableTextImageMixed,omitempty" xml:"enableTextImageMixed,omitempty"`
	// Optional. The support status, range, default value, and combination constraints are determined by the selected agent. The gateway does not fabricate a unified default value.
	//
	// example:
	//
	// 1024
	MaxTokens *int32 `json:"maxTokens,omitempty" xml:"maxTokens,omitempty"`
	// Optional. If voice output is activated, set this parameter to true to read the answer aloud. Set this parameter to false or omit it to disable audio output.
	//
	// example:
	//
	// false
	OutputAudio *bool `json:"outputAudio,omitempty" xml:"outputAudio,omitempty"`
	// Explicitly specify a JSON Boolean value. Set this parameter to false to return a full JSON response, or true to return an SSE stream. If omitted, the service returns an SSE stream if the received Accept header includes text/event-stream or X-DashScope-SSE is set to enable. Otherwise, a full JSON response is returned.
	//
	// example:
	//
	// false
	ResponseStreaming *bool `json:"responseStreaming,omitempty" xml:"responseStreaming,omitempty"`
	// Optional. The support status, range, default value, and combination constraints are determined by the selected agent. The gateway does not fabricate a unified default value.
	//
	// example:
	//
	// 0.7
	Temperature *float32 `json:"temperature,omitempty" xml:"temperature,omitempty"`
	// Optional. The support status, range, default value, and combination constraints are determined by the selected agent. The gateway does not fabricate a unified default value.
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
