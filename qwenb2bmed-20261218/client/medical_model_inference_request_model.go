// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMedicalModelInferenceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *MedicalModelInferenceRequest
	GetAppId() *string
	SetAppScene(v string) *MedicalModelInferenceRequest
	GetAppScene() *string
	SetHistoryOwner(v string) *MedicalModelInferenceRequest
	GetHistoryOwner() *string
	SetRequestId(v string) *MedicalModelInferenceRequest
	GetRequestId() *string
	SetSessionId(v string) *MedicalModelInferenceRequest
	GetSessionId() *string
	SetUserInfo(v *MedicalModelInferenceRequestUserInfo) *MedicalModelInferenceRequest
	GetUserInfo() *MedicalModelInferenceRequestUserInfo
	SetMessages(v []*MedicalModelInferenceRequestMessages) *MedicalModelInferenceRequest
	GetMessages() []*MedicalModelInferenceRequestMessages
	SetModelName(v string) *MedicalModelInferenceRequest
	GetModelName() *string
	SetOutputAudio(v bool) *MedicalModelInferenceRequest
	GetOutputAudio() *bool
	SetResponseStreaming(v bool) *MedicalModelInferenceRequest
	GetResponseStreaming() *bool
}

type MedicalModelInferenceRequest struct {
	// 条件必填。凭据已绑定固定应用时可省略，填写时须与绑定值一致。未绑定时必填。若凭据限制了可用应用，请填写已获授权的应用标识，否则可自行命名。使用非空字符串，最长 256 个 UTF-16 代码单元，首尾不能有空白字符，不能含控制字符。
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
	// 必填。GATEWAY 表示服务管理历史，CLIENT 表示您自行提供历史。同一会话保持一致。
	//
	// This parameter is required.
	//
	// example:
	//
	// GATEWAY
	HistoryOwner *string `json:"historyOwner,omitempty" xml:"historyOwner,omitempty"`
	// 必填。与请求头 X-Request-Id 使用同一个值。限 1–128 位英文字母、数字、点、下划线和连字符，不含冒号。不能以 gw-ingress- 开头。
	//
	// This parameter is required.
	//
	// example:
	//
	// med-model-text-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 必填。首次调用自行生成，同一会话续聊时复用。限 1–128 位英文字母、数字、点、下划线和连字符，不含冒号。
	//
	// This parameter is required.
	//
	// example:
	//
	// med-model-text-001-session
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// 可选对象，省略用户身份保持匿名；显式提供时按凭据规则校验。
	UserInfo *MedicalModelInferenceRequestUserInfo `json:"userInfo,omitempty" xml:"userInfo,omitempty" type:"Struct"`
	// 必填。按对话顺序提供非空消息数组，每项包含 role 和 content，最后一条为本轮 user 消息。
	//
	// This parameter is required.
	Messages []*MedicalModelInferenceRequestMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
	// 必填。Plus 填 med_qwen4-vl-125，Flash 填 qwen3-vl-32-fec7xzpvec。每次请求选择一个已开通的模型。取值区分大小写，首尾不能有空白字符。
	//
	// This parameter is required.
	//
	// example:
	//
	// med_qwen4-vl-125
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// 可选。开通语音输出后，传布尔值 true 朗读回答。传 false 或省略时不请求音频。
	OutputAudio *bool `json:"outputAudio,omitempty" xml:"outputAudio,omitempty"`
	// 建议显式填写 JSON 布尔值。false 返回完整 JSON，true 返回 SSE。省略时，若服务收到的 Accept 包含 text/event-stream 或 X-DashScope-SSE 为 enable，则返回 SSE，否则返回完整 JSON。
	//
	// example:
	//
	// false
	ResponseStreaming *bool `json:"responseStreaming,omitempty" xml:"responseStreaming,omitempty"`
}

func (s MedicalModelInferenceRequest) String() string {
	return dara.Prettify(s)
}

func (s MedicalModelInferenceRequest) GoString() string {
	return s.String()
}

func (s *MedicalModelInferenceRequest) GetAppId() *string {
	return s.AppId
}

func (s *MedicalModelInferenceRequest) GetAppScene() *string {
	return s.AppScene
}

func (s *MedicalModelInferenceRequest) GetHistoryOwner() *string {
	return s.HistoryOwner
}

func (s *MedicalModelInferenceRequest) GetRequestId() *string {
	return s.RequestId
}

func (s *MedicalModelInferenceRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *MedicalModelInferenceRequest) GetUserInfo() *MedicalModelInferenceRequestUserInfo {
	return s.UserInfo
}

func (s *MedicalModelInferenceRequest) GetMessages() []*MedicalModelInferenceRequestMessages {
	return s.Messages
}

func (s *MedicalModelInferenceRequest) GetModelName() *string {
	return s.ModelName
}

func (s *MedicalModelInferenceRequest) GetOutputAudio() *bool {
	return s.OutputAudio
}

func (s *MedicalModelInferenceRequest) GetResponseStreaming() *bool {
	return s.ResponseStreaming
}

func (s *MedicalModelInferenceRequest) SetAppId(v string) *MedicalModelInferenceRequest {
	s.AppId = &v
	return s
}

func (s *MedicalModelInferenceRequest) SetAppScene(v string) *MedicalModelInferenceRequest {
	s.AppScene = &v
	return s
}

func (s *MedicalModelInferenceRequest) SetHistoryOwner(v string) *MedicalModelInferenceRequest {
	s.HistoryOwner = &v
	return s
}

func (s *MedicalModelInferenceRequest) SetRequestId(v string) *MedicalModelInferenceRequest {
	s.RequestId = &v
	return s
}

func (s *MedicalModelInferenceRequest) SetSessionId(v string) *MedicalModelInferenceRequest {
	s.SessionId = &v
	return s
}

func (s *MedicalModelInferenceRequest) SetUserInfo(v *MedicalModelInferenceRequestUserInfo) *MedicalModelInferenceRequest {
	s.UserInfo = v
	return s
}

func (s *MedicalModelInferenceRequest) SetMessages(v []*MedicalModelInferenceRequestMessages) *MedicalModelInferenceRequest {
	s.Messages = v
	return s
}

func (s *MedicalModelInferenceRequest) SetModelName(v string) *MedicalModelInferenceRequest {
	s.ModelName = &v
	return s
}

func (s *MedicalModelInferenceRequest) SetOutputAudio(v bool) *MedicalModelInferenceRequest {
	s.OutputAudio = &v
	return s
}

func (s *MedicalModelInferenceRequest) SetResponseStreaming(v bool) *MedicalModelInferenceRequest {
	s.ResponseStreaming = &v
	return s
}

func (s *MedicalModelInferenceRequest) Validate() error {
	if s.UserInfo != nil {
		if err := s.UserInfo.Validate(); err != nil {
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
	return nil
}

type MedicalModelInferenceRequestUserInfo struct {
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

func (s MedicalModelInferenceRequestUserInfo) String() string {
	return dara.Prettify(s)
}

func (s MedicalModelInferenceRequestUserInfo) GoString() string {
	return s.String()
}

func (s *MedicalModelInferenceRequestUserInfo) GetDeviceId() *string {
	return s.DeviceId
}

func (s *MedicalModelInferenceRequestUserInfo) GetUserId() *string {
	return s.UserId
}

func (s *MedicalModelInferenceRequestUserInfo) GetUserIp() *string {
	return s.UserIp
}

func (s *MedicalModelInferenceRequestUserInfo) GetUserName() *string {
	return s.UserName
}

func (s *MedicalModelInferenceRequestUserInfo) SetDeviceId(v string) *MedicalModelInferenceRequestUserInfo {
	s.DeviceId = &v
	return s
}

func (s *MedicalModelInferenceRequestUserInfo) SetUserId(v string) *MedicalModelInferenceRequestUserInfo {
	s.UserId = &v
	return s
}

func (s *MedicalModelInferenceRequestUserInfo) SetUserIp(v string) *MedicalModelInferenceRequestUserInfo {
	s.UserIp = &v
	return s
}

func (s *MedicalModelInferenceRequestUserInfo) SetUserName(v string) *MedicalModelInferenceRequestUserInfo {
	s.UserName = &v
	return s
}

func (s *MedicalModelInferenceRequestUserInfo) Validate() error {
	return dara.Validate(s)
}

type MedicalModelInferenceRequestMessages struct {
	// 必填。首次调试可传非空文本，其他内容类型须符合所选服务的授权和格式要求。
	//
	// This parameter is required.
	//
	// example:
	//
	// 体检报告中的血红蛋白这一项是什么意思？
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// 必填。本轮消息填 user，历史消息按对话顺序填写 user 或 assistant。
	//
	// This parameter is required.
	//
	// example:
	//
	// user
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
}

func (s MedicalModelInferenceRequestMessages) String() string {
	return dara.Prettify(s)
}

func (s MedicalModelInferenceRequestMessages) GoString() string {
	return s.String()
}

func (s *MedicalModelInferenceRequestMessages) GetContent() interface{} {
	return s.Content
}

func (s *MedicalModelInferenceRequestMessages) GetRole() *string {
	return s.Role
}

func (s *MedicalModelInferenceRequestMessages) SetContent(v interface{}) *MedicalModelInferenceRequestMessages {
	s.Content = v
	return s
}

func (s *MedicalModelInferenceRequestMessages) SetRole(v string) *MedicalModelInferenceRequestMessages {
	s.Role = &v
	return s
}

func (s *MedicalModelInferenceRequestMessages) Validate() error {
	return dara.Validate(s)
}
