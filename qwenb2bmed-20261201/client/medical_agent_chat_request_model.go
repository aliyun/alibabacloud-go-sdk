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
	// 必填对象，承载业务请求号、客户会话和历史归属；业务应用/用户身份按凭据规则提供。
	Communication *MedicalAgentChatRequestCommunication `json:"communication,omitempty" xml:"communication,omitempty" type:"Struct"`
	// 必填对象，仅接受 messages。
	Data *MedicalAgentChatRequestData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// 必填对象，须显式包含 directAgent（med_qa 或已授权的 medical_report）与布尔值 responseStreaming（false 返回完整 JSON，true 返回 SSE）；扩展参数按已开通服务约定填写。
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
	// med-req-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 必填，客户创建的会话 ID，匹配 [A-Za-z0-9._:-]{1,512}。同一会话续聊复用并保持相同身份与 historyOwner。
	//
	// example:
	//
	// med-session-001
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// 可选对象，省略用户身份保持匿名；显式提供时按凭据规则校验。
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
	// 必填非空数组。GATEWAY 仅传本轮一条 user；CLIENT 按 user/assistant 成对提供历史并追加本轮 user。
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
	// 可选字符串。精确字符串 true 开启深度思考，字符串 false 或省略关闭。JSON 布尔值 true 不会开启深度思考。
	//
	// example:
	//
	// false
	Deepthink *string `json:"deepthink,omitempty" xml:"deepthink,omitempty"`
	// 必填字符串，区分大小写且首尾无空白。支持 med_qa（医疗问答）或已授权的 medical_report（体检报告解读）。
	//
	// example:
	//
	// med_qa
	DirectAgent *string `json:"directAgent,omitempty" xml:"directAgent,omitempty"`
	// 可选 JSON 布尔值。业务已开通 HTTP 音频输出时，true 请求合成音频，false 或省略不主动请求。
	OutputAudio *bool `json:"outputAudio,omitempty" xml:"outputAudio,omitempty"`
	// 必填 JSON 布尔值：false 返回一次完整 JSON，true 返回 SSE 流式响应。即使设置了 Accept 或 X-DashScope-SSE，也必须显式传入本字段。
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
