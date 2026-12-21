// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMedicalAgentChatRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommunication(v *MedicalAgentChatRequestCommunication) *MedicalAgentChatRequest
	GetCommunication() *MedicalAgentChatRequestCommunication
	SetData(v *MedicalAgentChatRequestData) *MedicalAgentChatRequest
	GetData() *MedicalAgentChatRequestData
	SetParams(v *MedicalAgentChatRequestParams) *MedicalAgentChatRequest
	GetParams() *MedicalAgentChatRequestParams
}

type MedicalAgentChatRequest struct {
	// Required. Specify requestId, sessionId, and historyOwner. If the credential is not bound to a fixed application, you must also specify appId.
	//
	// This parameter is required.
	Communication *MedicalAgentChatRequestCommunication `json:"communication,omitempty" xml:"communication,omitempty" type:"Struct"`
	// Required. Pass an object that contains messages.
	//
	// This parameter is required.
	Data *MedicalAgentChatRequestData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// Required. Specify directAgent. Explicitly specify the Boolean value for responseStreaming.
	//
	// This parameter is required.
	Params *MedicalAgentChatRequestParams `json:"params,omitempty" xml:"params,omitempty" type:"Struct"`
}

func (s MedicalAgentChatRequest) String() string {
	return dara.Prettify(s)
}

func (s MedicalAgentChatRequest) GoString() string {
	return s.String()
}

func (s *MedicalAgentChatRequest) GetCommunication() *MedicalAgentChatRequestCommunication {
	return s.Communication
}

func (s *MedicalAgentChatRequest) GetData() *MedicalAgentChatRequestData {
	return s.Data
}

func (s *MedicalAgentChatRequest) GetParams() *MedicalAgentChatRequestParams {
	return s.Params
}

func (s *MedicalAgentChatRequest) SetCommunication(v *MedicalAgentChatRequestCommunication) *MedicalAgentChatRequest {
	s.Communication = v
	return s
}

func (s *MedicalAgentChatRequest) SetData(v *MedicalAgentChatRequestData) *MedicalAgentChatRequest {
	s.Data = v
	return s
}

func (s *MedicalAgentChatRequest) SetParams(v *MedicalAgentChatRequestParams) *MedicalAgentChatRequest {
	s.Params = v
	return s
}

func (s *MedicalAgentChatRequest) Validate() error {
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

type MedicalAgentChatRequestCommunication struct {
	// Conditionally required. You can omit this parameter if the credential is bound to a fixed application. If you specify this parameter, the value must match the bound value. This parameter is required if the credential is not bound to an application. If the credential restricts available applications, specify an authorized application ID. Otherwise, you can customize the name. The value must be a non-empty string up to 256 UTF-16 code units in length. It cannot contain leading or trailing whitespace characters or control characters.
	//
	// example:
	//
	// my-app
	AppId *string `json:"appId,omitempty" xml:"appId,omitempty"`
	// Optional string. If omitted, no default value is added and the parameter is passed as is. It is not used for authentication.
	//
	// example:
	//
	// medical-qa
	AppScene *string `json:"appScene,omitempty" xml:"appScene,omitempty"`
	// Required. GATEWAY indicates that the service manages the history. CLIENT indicates that you provide the history. Ensure session persistence by keeping the value consistent within the same session.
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
	// med-agent-text-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Required. Generate the value for the first call and reuse it for subsequent calls in the same session. The value must be 1 to 128 characters in length and can contain only letters, digits, periods, underscores, and hyphens. Colons are not allowed.
	//
	// This parameter is required.
	//
	// example:
	//
	// med-agent-text-001-session
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// Optional object. If omitted, the user identity remains anonymous. If explicitly provided, it is validated against the credential rules.
	UserInfo *MedicalAgentChatRequestCommunicationUserInfo `json:"userInfo,omitempty" xml:"userInfo,omitempty" type:"Struct"`
}

func (s MedicalAgentChatRequestCommunication) String() string {
	return dara.Prettify(s)
}

func (s MedicalAgentChatRequestCommunication) GoString() string {
	return s.String()
}

func (s *MedicalAgentChatRequestCommunication) GetAppId() *string {
	return s.AppId
}

func (s *MedicalAgentChatRequestCommunication) GetAppScene() *string {
	return s.AppScene
}

func (s *MedicalAgentChatRequestCommunication) GetHistoryOwner() *string {
	return s.HistoryOwner
}

func (s *MedicalAgentChatRequestCommunication) GetRequestId() *string {
	return s.RequestId
}

func (s *MedicalAgentChatRequestCommunication) GetSessionId() *string {
	return s.SessionId
}

func (s *MedicalAgentChatRequestCommunication) GetUserInfo() *MedicalAgentChatRequestCommunicationUserInfo {
	return s.UserInfo
}

func (s *MedicalAgentChatRequestCommunication) SetAppId(v string) *MedicalAgentChatRequestCommunication {
	s.AppId = &v
	return s
}

func (s *MedicalAgentChatRequestCommunication) SetAppScene(v string) *MedicalAgentChatRequestCommunication {
	s.AppScene = &v
	return s
}

func (s *MedicalAgentChatRequestCommunication) SetHistoryOwner(v string) *MedicalAgentChatRequestCommunication {
	s.HistoryOwner = &v
	return s
}

func (s *MedicalAgentChatRequestCommunication) SetRequestId(v string) *MedicalAgentChatRequestCommunication {
	s.RequestId = &v
	return s
}

func (s *MedicalAgentChatRequestCommunication) SetSessionId(v string) *MedicalAgentChatRequestCommunication {
	s.SessionId = &v
	return s
}

func (s *MedicalAgentChatRequestCommunication) SetUserInfo(v *MedicalAgentChatRequestCommunicationUserInfo) *MedicalAgentChatRequestCommunication {
	s.UserInfo = v
	return s
}

func (s *MedicalAgentChatRequestCommunication) Validate() error {
	if s.UserInfo != nil {
		if err := s.UserInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type MedicalAgentChatRequestCommunicationUserInfo struct {
	// Optional string. The value can be up to 256 UTF-16 code units in length. For media requests, the value must be non-empty and cannot contain control characters.
	//
	// example:
	//
	// device-001
	DeviceId *string `json:"deviceId,omitempty" xml:"deviceId,omitempty"`
	// Optional. The value must be a non-empty string up to 256 UTF-16 code units in length. It cannot contain leading or trailing whitespace characters or control characters.
	//
	// example:
	//
	// user-001
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// Optional string. If omitted, no default value is added.
	//
	// example:
	//
	// 192.0.2.10
	UserIp *string `json:"userIp,omitempty" xml:"userIp,omitempty"`
	// Optional string. If omitted, no default value is added.
	//
	// example:
	//
	// Sample user
	UserName *string `json:"userName,omitempty" xml:"userName,omitempty"`
}

func (s MedicalAgentChatRequestCommunicationUserInfo) String() string {
	return dara.Prettify(s)
}

func (s MedicalAgentChatRequestCommunicationUserInfo) GoString() string {
	return s.String()
}

func (s *MedicalAgentChatRequestCommunicationUserInfo) GetDeviceId() *string {
	return s.DeviceId
}

func (s *MedicalAgentChatRequestCommunicationUserInfo) GetUserId() *string {
	return s.UserId
}

func (s *MedicalAgentChatRequestCommunicationUserInfo) GetUserIp() *string {
	return s.UserIp
}

func (s *MedicalAgentChatRequestCommunicationUserInfo) GetUserName() *string {
	return s.UserName
}

func (s *MedicalAgentChatRequestCommunicationUserInfo) SetDeviceId(v string) *MedicalAgentChatRequestCommunicationUserInfo {
	s.DeviceId = &v
	return s
}

func (s *MedicalAgentChatRequestCommunicationUserInfo) SetUserId(v string) *MedicalAgentChatRequestCommunicationUserInfo {
	s.UserId = &v
	return s
}

func (s *MedicalAgentChatRequestCommunicationUserInfo) SetUserIp(v string) *MedicalAgentChatRequestCommunicationUserInfo {
	s.UserIp = &v
	return s
}

func (s *MedicalAgentChatRequestCommunicationUserInfo) SetUserName(v string) *MedicalAgentChatRequestCommunicationUserInfo {
	s.UserName = &v
	return s
}

func (s *MedicalAgentChatRequestCommunicationUserInfo) Validate() error {
	return dara.Validate(s)
}

type MedicalAgentChatRequestData struct {
	// Required. Provide a non-empty array of messages in conversational order. Each item must include role and content. The last message must be the user message for the current turn.
	//
	// This parameter is required.
	Messages []*MedicalAgentChatRequestDataMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
}

func (s MedicalAgentChatRequestData) String() string {
	return dara.Prettify(s)
}

func (s MedicalAgentChatRequestData) GoString() string {
	return s.String()
}

func (s *MedicalAgentChatRequestData) GetMessages() []*MedicalAgentChatRequestDataMessages {
	return s.Messages
}

func (s *MedicalAgentChatRequestData) SetMessages(v []*MedicalAgentChatRequestDataMessages) *MedicalAgentChatRequestData {
	s.Messages = v
	return s
}

func (s *MedicalAgentChatRequestData) Validate() error {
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

type MedicalAgentChatRequestDataMessages struct {
	// Required. For medical Q&A, you can specify a text or image-text content block. For report interpretation, use an array and provide both a non-empty text block and a file block with type set to file_url. Specify the PDF URL in fileUrl.url.
	//
	// This parameter is required.
	//
	// example:
	//
	// What does the hemoglobin item in the physical examination report mean?
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// Required. Set to user for the current message. For historical messages, set to user or assistant in conversational order.
	//
	// This parameter is required.
	//
	// example:
	//
	// user
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
}

func (s MedicalAgentChatRequestDataMessages) String() string {
	return dara.Prettify(s)
}

func (s MedicalAgentChatRequestDataMessages) GoString() string {
	return s.String()
}

func (s *MedicalAgentChatRequestDataMessages) GetContent() interface{} {
	return s.Content
}

func (s *MedicalAgentChatRequestDataMessages) GetRole() *string {
	return s.Role
}

func (s *MedicalAgentChatRequestDataMessages) SetContent(v interface{}) *MedicalAgentChatRequestDataMessages {
	s.Content = v
	return s
}

func (s *MedicalAgentChatRequestDataMessages) SetRole(v string) *MedicalAgentChatRequestDataMessages {
	s.Role = &v
	return s
}

func (s *MedicalAgentChatRequestDataMessages) Validate() error {
	return dara.Validate(s)
}

type MedicalAgentChatRequestParams struct {
	// Optional. For medical Q&A that supports deep thinking, set to the string "true" to enable it or "false" to disable it.
	//
	// example:
	//
	// false
	Deepthink *string `json:"deepthink,omitempty" xml:"deepthink,omitempty"`
	// Required. Set to med_qa for medical Q&A. Set to medical_report for physical examination report interpretation. You must have activated this capability and submitted a text question and a PDF file in the current turn.
	//
	// This parameter is required.
	//
	// example:
	//
	// med_qa
	DirectAgent *string `json:"directAgent,omitempty" xml:"directAgent,omitempty"`
	// Optional. After you activate voice output, set to true to read the response aloud. Set to false or omit this parameter to skip audio requests.
	OutputAudio *bool `json:"outputAudio,omitempty" xml:"outputAudio,omitempty"`
	// Explicitly specify a JSON Boolean value. Set to false to return a complete JSON response or true to return an SSE stream. If omitted, the service returns an SSE stream if the received Accept header includes text/event-stream or X-DashScope-SSE is set to enable. Otherwise, it returns a complete JSON response.
	//
	// example:
	//
	// false
	ResponseStreaming *bool `json:"responseStreaming,omitempty" xml:"responseStreaming,omitempty"`
}

func (s MedicalAgentChatRequestParams) String() string {
	return dara.Prettify(s)
}

func (s MedicalAgentChatRequestParams) GoString() string {
	return s.String()
}

func (s *MedicalAgentChatRequestParams) GetDeepthink() *string {
	return s.Deepthink
}

func (s *MedicalAgentChatRequestParams) GetDirectAgent() *string {
	return s.DirectAgent
}

func (s *MedicalAgentChatRequestParams) GetOutputAudio() *bool {
	return s.OutputAudio
}

func (s *MedicalAgentChatRequestParams) GetResponseStreaming() *bool {
	return s.ResponseStreaming
}

func (s *MedicalAgentChatRequestParams) SetDeepthink(v string) *MedicalAgentChatRequestParams {
	s.Deepthink = &v
	return s
}

func (s *MedicalAgentChatRequestParams) SetDirectAgent(v string) *MedicalAgentChatRequestParams {
	s.DirectAgent = &v
	return s
}

func (s *MedicalAgentChatRequestParams) SetOutputAudio(v bool) *MedicalAgentChatRequestParams {
	s.OutputAudio = &v
	return s
}

func (s *MedicalAgentChatRequestParams) SetResponseStreaming(v bool) *MedicalAgentChatRequestParams {
	s.ResponseStreaming = &v
	return s
}

func (s *MedicalAgentChatRequestParams) Validate() error {
	return dara.Validate(s)
}
