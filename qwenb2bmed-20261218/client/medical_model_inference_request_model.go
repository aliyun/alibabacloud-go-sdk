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
	// The correlation ID, session, and application identity information for this request.
	//
	// This parameter is required.
	Communication *MedicalModelInferenceRequestCommunication `json:"communication,omitempty" xml:"communication,omitempty" type:"Struct"`
	// The business data that carries the messages for this request.
	//
	// This parameter is required.
	Data *MedicalModelInferenceRequestData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The model inference parameters. Optional generation parameters are at the same level as `modelName`, use lower camel case, and take effect only for the current request. Example: `{"modelName":"med_qwen4-vl-125","temperature":0.1,"topP":0.9}`.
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
	// The business application ID, such as my-app, which is required for standard OpenAPI calls. You can omit this parameter only when the service provider has configured a fixed application binding and allows omission. The passed value must comply with the binding and authorization. This value is not issued by the activation API.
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
	// The conversation history owner. It must remain unchanged when continuing a conversation; switching it returns 409. If set to GATEWAY, except for the optional system message, only the current user message is passed, and the server manages and selects the most recent history based on the configuration. If set to CLIENT, the client submits the most recent complete Q&A pairs up to the current application configuration limit.
	//
	// This parameter is required.
	//
	// example:
	//
	// GATEWAY
	HistoryOwner *string `json:"historyOwner,omitempty" xml:"historyOwner,omitempty"`
	// The business request ID. Specify a new ID for each request. The value must match the regular expression [A-Za-z0-9._-]{1,128} and must not start with gw-ingress-. If the X-Request-Id header is also provided, it must match the value in the request body. For troubleshooting purposes, the x-acs-request-id response header is also returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// med-model-text-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The session ID. It must match [A-Za-z0-9._-]{1,128}. To continue a conversation, keep the account, application, user ID (communication.userInfo.userId), and session ID consistent. For anonymous calls, assign different session IDs to different end users.
	//
	// This parameter is required.
	//
	// example:
	//
	// med-model-text-001-session
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The business user and device information provided by the customer.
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
	// The customer-side device ID.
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
	// The customer-side username.
	//
	// example:
	//
	// Sample user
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
	// The list of messages arranged in conversation order.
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
	// The text or image-text content block.
	//
	// This parameter is required.
	//
	// example:
	//
	// What does the hemoglobin item in the physical examination report mean?
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// The message sender. system indicates the system prompt, which is optional. You can pass at most one system message, which must be placed at the beginning and only supports non-empty plain text.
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
	// Required. Select one activated model for each request. For Plus, specify `med_qwen4-vl-125`. For Flash, specify `qwen3-vl-32-fec7xzpvec`. The model name is case-sensitive and cannot contain leading or trailing whitespace. Do not specify `params.directAgent` at the same time.
	//
	// This parameter is required.
	//
	// example:
	//
	// med_qwen4-vl-125
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// Specifies whether to enable HTTP audio output.
	OutputAudio *bool `json:"outputAudio,omitempty" xml:"outputAudio,omitempty"`
	// 可选，仅对本轮请求生效。对已出现的词元施加固定分值调整，不随出现次数累加；正值鼓励新内容，负值鼓励复用，0 为中性。服务端有效范围为 [-2, 2]，推荐值 0.0，越界值将被服务端忽略。
	//
	// example:
	//
	// 0.0
	PresencePenalty *float64 `json:"presencePenalty,omitempty" xml:"presencePenalty,omitempty"`
	// 可选，仅对本轮请求生效。控制思考强度，可能影响耗时和生成长度；仅在 Flash 开启思考时生效，单独传入不会开启思考。有效值为 low、medium、xhigh，推荐值 medium；high 等无效值将被服务端忽略。
	//
	// example:
	//
	// medium
	ReasoningEffort *string `json:"reasoningEffort,omitempty" xml:"reasoningEffort,omitempty"`
	// 可选，仅对本轮请求生效。按比例调整已出现词元的分数，1 无惩罚，大于 1 抑制重复，过高可能影响医学术语的必要复用。服务端有效范围为 (0, 2]，推荐值 1.02，越界值将被服务端忽略。
	//
	// example:
	//
	// 1.02
	RepetitionPenalty *float64 `json:"repetitionPenalty,omitempty" xml:"repetitionPenalty,omitempty"`
	// Specifies whether to return an SSE stream. A value of true selects SSE, and false selects a complete JSON object. Explicit values take precedence. If omitted, you can select SSE by using Accept: text/event-stream. We recommend that you explicitly specify this parameter.
	//
	// example:
	//
	// false
	ResponseStreaming *bool `json:"responseStreaming,omitempty" xml:"responseStreaming,omitempty"`
	// 可选，仅对本轮请求生效。控制采样随机性，越低越偏向高概率候选，仍可能产生不同回答。服务端有效范围为有限数且 >= 0，推荐值 0.1，越界值将被服务端忽略。
	//
	// example:
	//
	// 0.1
	Temperature *float64 `json:"temperature,omitempty" xml:"temperature,omitempty"`
	// 可选，仅对本轮请求生效。按概率从高到低保留累计概率达到阈值的候选词元，降低阈值会缩小候选范围。服务端有效范围为 (0, 1]，推荐值 0.9，越界值将被服务端忽略。
	//
	// example:
	//
	// 0.9
	TopP *float64 `json:"topP,omitempty" xml:"topP,omitempty"`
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

func (s *MedicalModelInferenceRequestParams) GetPresencePenalty() *float64 {
	return s.PresencePenalty
}

func (s *MedicalModelInferenceRequestParams) GetReasoningEffort() *string {
	return s.ReasoningEffort
}

func (s *MedicalModelInferenceRequestParams) GetRepetitionPenalty() *float64 {
	return s.RepetitionPenalty
}

func (s *MedicalModelInferenceRequestParams) GetResponseStreaming() *bool {
	return s.ResponseStreaming
}

func (s *MedicalModelInferenceRequestParams) GetTemperature() *float64 {
	return s.Temperature
}

func (s *MedicalModelInferenceRequestParams) GetTopP() *float64 {
	return s.TopP
}

func (s *MedicalModelInferenceRequestParams) SetModelName(v string) *MedicalModelInferenceRequestParams {
	s.ModelName = &v
	return s
}

func (s *MedicalModelInferenceRequestParams) SetOutputAudio(v bool) *MedicalModelInferenceRequestParams {
	s.OutputAudio = &v
	return s
}

func (s *MedicalModelInferenceRequestParams) SetPresencePenalty(v float64) *MedicalModelInferenceRequestParams {
	s.PresencePenalty = &v
	return s
}

func (s *MedicalModelInferenceRequestParams) SetReasoningEffort(v string) *MedicalModelInferenceRequestParams {
	s.ReasoningEffort = &v
	return s
}

func (s *MedicalModelInferenceRequestParams) SetRepetitionPenalty(v float64) *MedicalModelInferenceRequestParams {
	s.RepetitionPenalty = &v
	return s
}

func (s *MedicalModelInferenceRequestParams) SetResponseStreaming(v bool) *MedicalModelInferenceRequestParams {
	s.ResponseStreaming = &v
	return s
}

func (s *MedicalModelInferenceRequestParams) SetTemperature(v float64) *MedicalModelInferenceRequestParams {
	s.Temperature = &v
	return s
}

func (s *MedicalModelInferenceRequestParams) SetTopP(v float64) *MedicalModelInferenceRequestParams {
	s.TopP = &v
	return s
}

func (s *MedicalModelInferenceRequestParams) Validate() error {
	return dara.Validate(s)
}
