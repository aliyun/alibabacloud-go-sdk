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
	// 必填对象，承载业务请求号、客户会话和历史归属；业务应用/用户身份按凭据规则提供。
	Communication *MedicalModelInferenceRequestCommunication `json:"communication,omitempty" xml:"communication,omitempty" type:"Struct"`
	// 必填对象，仅接受 messages。
	Data *MedicalModelInferenceRequestData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// 必填对象，须显式包含布尔值 responseStreaming（false 返回完整 JSON，true 返回 SSE）；扩展参数按已开通服务约定填写。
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
	// 未绑定固定应用的凭据必填，传入您自定义的非空应用标识（如 my-app）；已配置固定应用绑定的凭据可省略，显式传入时须与绑定值一致。最多 256 个 UTF-16 代码单元，首尾无空白且不含控制字符。
	//
	// example:
	//
	// my-app
	AppId *string `json:"appId,omitempty" xml:"appId,omitempty"`
	// 可选字符串，省略不补值，原样传递；不作为鉴权身份。
	//
	// example:
	//
	// medical-qa
	AppScene *string `json:"appScene,omitempty" xml:"appScene,omitempty"`
	// 每轮必填 GATEWAY 或 CLIENT，区分大小写。GATEWAY 仅传本轮 user；CLIENT 按 user/assistant 成对携带历史并追加本轮 user。同一会话不可中途切换。
	//
	// example:
	//
	// GATEWAY
	HistoryOwner *string `json:"historyOwner,omitempty" xml:"historyOwner,omitempty"`
	// 必填，与请求头 X-Request-Id 完全一致；允许 1 至 128 位字母、数字或 . _ : -，不得使用保留前缀 gw-ingress-。
	//
	// example:
	//
	// med-model-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 必填，客户创建的会话 ID，匹配 [A-Za-z0-9._:-]{1,512}。同一会话续聊复用并保持相同身份与 historyOwner。
	//
	// example:
	//
	// med-model-session-001
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// 可选对象，省略用户身份保持匿名；显式提供时按凭据规则校验。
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
	// 可选字符串，最多 256 个 UTF-16 代码单元；媒体请求实际填写时须非空白且不含控制字符。
	//
	// example:
	//
	// device-001
	DeviceId *string `json:"deviceId,omitempty" xml:"deviceId,omitempty"`
	// 可选，非空且最多 256 个 UTF-16 代码单元，首尾无空白且不含控制字符。
	//
	// example:
	//
	// user-001
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// 可选字符串，省略不补值。
	//
	// example:
	//
	// 192.0.2.10
	UserIp *string `json:"userIp,omitempty" xml:"userIp,omitempty"`
	// 可选字符串，省略不补值。
	//
	// example:
	//
	// 示例用户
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
	// 必填非空数组。GATEWAY 仅传本轮一条 user；CLIENT 按 user/assistant 成对提供历史并追加本轮 user。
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
	// 必填。文本可直接传字符串，也可使用 type=text 与 type=image_url 内容块数组（支持 HTTPS 图片 URL 或完整 Base64 Data URL）。
	//
	// example:
	//
	// 体检报告中的血红蛋白这一项是什么意思？
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// 必填，仅 user 或 assistant，区分大小写；最后一条须为本轮 user，assistant 仅支持文本。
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
	// 必填字符串，选择已开通的医疗模型，区分大小写且首尾无空白；例如 med_qwen4-vl-125，具体可用模型名称以已开通授权为准。本接口不接受 params.directAgent。
	//
	// example:
	//
	// med_qwen4-vl-125
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// 可选 JSON 布尔值。业务已开通 HTTP 音频输出时，true 请求合成音频，false 或省略不主动请求。
	OutputAudio *bool `json:"outputAudio,omitempty" xml:"outputAudio,omitempty"`
	// 必填 JSON 布尔值：false 返回一次完整 JSON，true 返回 SSE 流式响应。即使设置了 Accept 或 X-DashScope-SSE，也必须显式传入本字段。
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
