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
	// The correlation ID, session ID, and application identity information for the current request.
	//
	// This parameter is required.
	Communication *MedicalAgentChatRequestCommunication `json:"communication,omitempty" xml:"communication,omitempty" type:"Struct"`
	// The business data that carries the messages for the current request.
	//
	// This parameter is required.
	Data *MedicalAgentChatRequestData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The medical service parameters.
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
	// The business application ID, such as my-app. This parameter is required for standard OpenAPI calls. You can omit it only when the service provider has configured a fixed application binding and allows omission. The value must comply with the binding and authorization. This value is not issued by the activation API.
	//
	// example:
	//
	// my-app
	AppId *string `json:"appId,omitempty" xml:"appId,omitempty"`
	// The optional business scenario tag.
	//
	// example:
	//
	// medical-qa
	AppScene *string `json:"appScene,omitempty" xml:"appScene,omitempty"`
	// Required for each request. Valid values: CLIENT and GATEWAY. When using medical_report, we recommend using a new sessionId and specifying CLIENT to pass only the current question and PDF. For follow-up conversations in med_qa, the history owner must remain unchanged.
	//
	// This parameter is required.
	//
	// example:
	//
	// GATEWAY
	HistoryOwner *string `json:"historyOwner,omitempty" xml:"historyOwner,omitempty"`
	// The business request ID for each request. The value must match the regular expression [A-Za-z0-9._-]{1,128} and cannot start with gw-ingress-. If X-Request-Id is also passed, it must be consistent with the body. For troubleshooting, refer to the x-acs-request-id response header.
	//
	// This parameter is required.
	//
	// example:
	//
	// med-agent-text-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The session ID. The value must match the regular expression [A-Za-z0-9._-]{1,128}. For follow-up conversations, keep the account, application, user ID (communication.userInfo.userId), and session ID consistent. For anonymous calls, assign different session IDs to different end users.
	//
	// This parameter is required.
	//
	// example:
	//
	// med-agent-text-001-session
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The business user and device information provided by the customer.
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
	// The device ID on the customer side.
	//
	// example:
	//
	// device-001
	DeviceId *string `json:"deviceId,omitempty" xml:"deviceId,omitempty"`
	// The business user ID in the customer application.
	//
	// example:
	//
	// user-001
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// The user IP address declared by the customer.
	//
	// example:
	//
	// 192.0.2.10
	UserIp *string `json:"userIp,omitempty" xml:"userIp,omitempty"`
	// The username on the customer side.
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
	// The list of messages arranged in conversation order.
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
	// The text or image-text content block. For medical Q&A, you can pass text or image-text content blocks. For report interpretation, you must pass an array of content blocks that includes both non-empty text and at least one file_url. Images are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// What does the hemoglobin item in the physical examination report mean?
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// The sender of the message.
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
	// The deep thinking switch. The value is a string.
	//
	// example:
	//
	// false
	Deepthink *string `json:"deepthink,omitempty" xml:"deepthink,omitempty"`
	// Required. The type of medical service. Set to med_qa for medical Q&A, and medical_report for single-turn PDF health report interpretation.
	//
	// This parameter is required.
	//
	// example:
	//
	// med_qa
	DirectAgent *string `json:"directAgent,omitempty" xml:"directAgent,omitempty"`
	// The HTTP audio output switch.
	OutputAudio *bool `json:"outputAudio,omitempty" xml:"outputAudio,omitempty"`
	// Specifies whether to return an SSE stream. A value of true selects SSE, and false selects complete JSON. Explicit values take precedence. If omitted, you can select SSE by using the Accept: text/event-stream header. We recommend that you explicitly specify this parameter.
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
