// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMedicalModelInferenceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommunication(v *MedicalModelInferenceRequestCommunication) *MedicalModelInferenceRequest
	GetCommunication() *MedicalModelInferenceRequestCommunication
	SetData(v *MedicalModelInferenceRequestData) *MedicalModelInferenceRequest
	GetData() *MedicalModelInferenceRequestData
	SetParams(v *MedicalModelInferenceRequestParams) *MedicalModelInferenceRequest
	GetParams() *MedicalModelInferenceRequestParams
}

type MedicalModelInferenceRequest struct {
	// Required. Specify requestId, sessionId, and historyOwner. If the credential is not bound to a fixed application, you must also specify appId.
	//
	// This parameter is required.
	Communication *MedicalModelInferenceRequestCommunication `json:"communication,omitempty" xml:"communication,omitempty" type:"Struct"`
	// Required. Specify an object that contains messages.
	//
	// This parameter is required.
	Data *MedicalModelInferenceRequestData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// Required. Specify modelName. We recommend that you explicitly specify the Boolean value for responseStreaming.
	//
	// This parameter is required.
	Params *MedicalModelInferenceRequestParams `json:"params,omitempty" xml:"params,omitempty" type:"Struct"`
}

func (s MedicalModelInferenceRequest) String() string {
	return dara.Prettify(s)
}

func (s MedicalModelInferenceRequest) GoString() string {
	return s.String()
}

func (s *MedicalModelInferenceRequest) GetCommunication() *MedicalModelInferenceRequestCommunication {
	return s.Communication
}

func (s *MedicalModelInferenceRequest) GetData() *MedicalModelInferenceRequestData {
	return s.Data
}

func (s *MedicalModelInferenceRequest) GetParams() *MedicalModelInferenceRequestParams {
	return s.Params
}

func (s *MedicalModelInferenceRequest) SetCommunication(v *MedicalModelInferenceRequestCommunication) *MedicalModelInferenceRequest {
	s.Communication = v
	return s
}

func (s *MedicalModelInferenceRequest) SetData(v *MedicalModelInferenceRequestData) *MedicalModelInferenceRequest {
	s.Data = v
	return s
}

func (s *MedicalModelInferenceRequest) SetParams(v *MedicalModelInferenceRequestParams) *MedicalModelInferenceRequest {
	s.Params = v
	return s
}

func (s *MedicalModelInferenceRequest) Validate() error {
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

type MedicalModelInferenceRequestCommunication struct {
	// Conditionally required. If the credential is bound to a fixed application, you can omit this parameter. If you specify this parameter, the value must be the same as the bound value. This parameter is required if the credential is not bound to an application. If the credential restricts available applications, specify an authorized application ID. Otherwise, you can specify a custom name. The value must be a non-empty string up to 256 UTF-16 code units in length. It cannot contain leading or trailing whitespace characters or control characters.
	//
	// example:
	//
	// my-app
	AppId *string `json:"appId,omitempty" xml:"appId,omitempty"`
	// Optional string. If omitted, no default value is added and the parameter is passed as is. This parameter is not used for authentication.
	//
	// example:
	//
	// medical-qa
	AppScene *string `json:"appScene,omitempty" xml:"appScene,omitempty"`
	// Required. GATEWAY indicates that the service manages the history. CLIENT indicates that you provide the history. To ensure session persistence, keep the value consistent within the same session.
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
	// med-model-text-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Required. Generate the value for the first call and reuse it for subsequent calls in the same session. The value must be 1 to 128 characters in length and can contain only letters, digits, periods, underscores, and hyphens. Colons are not allowed.
	//
	// This parameter is required.
	//
	// example:
	//
	// med-model-text-001-session
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// Optional object. If omitted, the user identity remains anonymous. If explicitly provided, the value is verified based on the credential rules.
	UserInfo *MedicalModelInferenceRequestCommunicationUserInfo `json:"userInfo,omitempty" xml:"userInfo,omitempty" type:"Struct"`
}

func (s MedicalModelInferenceRequestCommunication) String() string {
	return dara.Prettify(s)
}

func (s MedicalModelInferenceRequestCommunication) GoString() string {
	return s.String()
}

func (s *MedicalModelInferenceRequestCommunication) GetAppId() *string {
	return s.AppId
}

func (s *MedicalModelInferenceRequestCommunication) GetAppScene() *string {
	return s.AppScene
}

func (s *MedicalModelInferenceRequestCommunication) GetHistoryOwner() *string {
	return s.HistoryOwner
}

func (s *MedicalModelInferenceRequestCommunication) GetRequestId() *string {
	return s.RequestId
}

func (s *MedicalModelInferenceRequestCommunication) GetSessionId() *string {
	return s.SessionId
}

func (s *MedicalModelInferenceRequestCommunication) GetUserInfo() *MedicalModelInferenceRequestCommunicationUserInfo {
	return s.UserInfo
}

func (s *MedicalModelInferenceRequestCommunication) SetAppId(v string) *MedicalModelInferenceRequestCommunication {
	s.AppId = &v
	return s
}

func (s *MedicalModelInferenceRequestCommunication) SetAppScene(v string) *MedicalModelInferenceRequestCommunication {
	s.AppScene = &v
	return s
}

func (s *MedicalModelInferenceRequestCommunication) SetHistoryOwner(v string) *MedicalModelInferenceRequestCommunication {
	s.HistoryOwner = &v
	return s
}

func (s *MedicalModelInferenceRequestCommunication) SetRequestId(v string) *MedicalModelInferenceRequestCommunication {
	s.RequestId = &v
	return s
}

func (s *MedicalModelInferenceRequestCommunication) SetSessionId(v string) *MedicalModelInferenceRequestCommunication {
	s.SessionId = &v
	return s
}

func (s *MedicalModelInferenceRequestCommunication) SetUserInfo(v *MedicalModelInferenceRequestCommunicationUserInfo) *MedicalModelInferenceRequestCommunication {
	s.UserInfo = v
	return s
}

func (s *MedicalModelInferenceRequestCommunication) Validate() error {
	if s.UserInfo != nil {
		if err := s.UserInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type MedicalModelInferenceRequestCommunicationUserInfo struct {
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
	// SampleUser
	UserName *string `json:"userName,omitempty" xml:"userName,omitempty"`
}

func (s MedicalModelInferenceRequestCommunicationUserInfo) String() string {
	return dara.Prettify(s)
}

func (s MedicalModelInferenceRequestCommunicationUserInfo) GoString() string {
	return s.String()
}

func (s *MedicalModelInferenceRequestCommunicationUserInfo) GetDeviceId() *string {
	return s.DeviceId
}

func (s *MedicalModelInferenceRequestCommunicationUserInfo) GetUserId() *string {
	return s.UserId
}

func (s *MedicalModelInferenceRequestCommunicationUserInfo) GetUserIp() *string {
	return s.UserIp
}

func (s *MedicalModelInferenceRequestCommunicationUserInfo) GetUserName() *string {
	return s.UserName
}

func (s *MedicalModelInferenceRequestCommunicationUserInfo) SetDeviceId(v string) *MedicalModelInferenceRequestCommunicationUserInfo {
	s.DeviceId = &v
	return s
}

func (s *MedicalModelInferenceRequestCommunicationUserInfo) SetUserId(v string) *MedicalModelInferenceRequestCommunicationUserInfo {
	s.UserId = &v
	return s
}

func (s *MedicalModelInferenceRequestCommunicationUserInfo) SetUserIp(v string) *MedicalModelInferenceRequestCommunicationUserInfo {
	s.UserIp = &v
	return s
}

func (s *MedicalModelInferenceRequestCommunicationUserInfo) SetUserName(v string) *MedicalModelInferenceRequestCommunicationUserInfo {
	s.UserName = &v
	return s
}

func (s *MedicalModelInferenceRequestCommunicationUserInfo) Validate() error {
	return dara.Validate(s)
}

type MedicalModelInferenceRequestData struct {
	// Required. Provide a non-empty array of messages in conversation order. Each item must contain role and content. The last message must be the user message for the current turn.
	//
	// This parameter is required.
	Messages []*MedicalModelInferenceRequestDataMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
}

func (s MedicalModelInferenceRequestData) String() string {
	return dara.Prettify(s)
}

func (s MedicalModelInferenceRequestData) GoString() string {
	return s.String()
}

func (s *MedicalModelInferenceRequestData) GetMessages() []*MedicalModelInferenceRequestDataMessages {
	return s.Messages
}

func (s *MedicalModelInferenceRequestData) SetMessages(v []*MedicalModelInferenceRequestDataMessages) *MedicalModelInferenceRequestData {
	s.Messages = v
	return s
}

func (s *MedicalModelInferenceRequestData) Validate() error {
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

type MedicalModelInferenceRequestDataMessages struct {
	// Required. For initial debugging, you can pass non-empty text. Other content types must meet the authorization and format requirements of the selected service.
	//
	// This parameter is required.
	//
	// example:
	//
	// What does the hemoglobin item in the physical examination report mean?
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// Required. Set this parameter to user for the current message. For historical messages, set this parameter to user or assistant in conversation order.
	//
	// This parameter is required.
	//
	// example:
	//
	// user
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
}

func (s MedicalModelInferenceRequestDataMessages) String() string {
	return dara.Prettify(s)
}

func (s MedicalModelInferenceRequestDataMessages) GoString() string {
	return s.String()
}

func (s *MedicalModelInferenceRequestDataMessages) GetContent() interface{} {
	return s.Content
}

func (s *MedicalModelInferenceRequestDataMessages) GetRole() *string {
	return s.Role
}

func (s *MedicalModelInferenceRequestDataMessages) SetContent(v interface{}) *MedicalModelInferenceRequestDataMessages {
	s.Content = v
	return s
}

func (s *MedicalModelInferenceRequestDataMessages) SetRole(v string) *MedicalModelInferenceRequestDataMessages {
	s.Role = &v
	return s
}

func (s *MedicalModelInferenceRequestDataMessages) Validate() error {
	return dara.Validate(s)
}

type MedicalModelInferenceRequestParams struct {
	// Required. Set this parameter to med_qwen4-vl-125 for Plus or qwen3-vl-32-fec7xzpvec for Flash. Select one activated model for each request. The value is case-sensitive and cannot contain leading or trailing whitespace characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// med_qwen4-vl-125
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// Optional. After you enable voice output, set this parameter to the Boolean value true to read the response aloud. If you set this parameter to false or omit it, audio is not requested.
	OutputAudio *bool `json:"outputAudio,omitempty" xml:"outputAudio,omitempty"`
	// We recommend that you explicitly specify a JSON Boolean value. A value of false returns a complete JSON object, and a value of true returns an SSE stream. If omitted, the service returns an SSE stream if the received Accept header contains text/event-stream or X-DashScope-SSE is set to enable. Otherwise, the service returns a complete JSON object.
	//
	// example:
	//
	// false
	ResponseStreaming *bool `json:"responseStreaming,omitempty" xml:"responseStreaming,omitempty"`
}

func (s MedicalModelInferenceRequestParams) String() string {
	return dara.Prettify(s)
}

func (s MedicalModelInferenceRequestParams) GoString() string {
	return s.String()
}

func (s *MedicalModelInferenceRequestParams) GetModelName() *string {
	return s.ModelName
}

func (s *MedicalModelInferenceRequestParams) GetOutputAudio() *bool {
	return s.OutputAudio
}

func (s *MedicalModelInferenceRequestParams) GetResponseStreaming() *bool {
	return s.ResponseStreaming
}

func (s *MedicalModelInferenceRequestParams) SetModelName(v string) *MedicalModelInferenceRequestParams {
	s.ModelName = &v
	return s
}

func (s *MedicalModelInferenceRequestParams) SetOutputAudio(v bool) *MedicalModelInferenceRequestParams {
	s.OutputAudio = &v
	return s
}

func (s *MedicalModelInferenceRequestParams) SetResponseStreaming(v bool) *MedicalModelInferenceRequestParams {
	s.ResponseStreaming = &v
	return s
}

func (s *MedicalModelInferenceRequestParams) Validate() error {
	return dara.Validate(s)
}
