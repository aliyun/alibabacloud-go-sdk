// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMedicalAgentChatRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *MedicalAgentChatRequest
	GetAppId() *string
	SetAppScene(v string) *MedicalAgentChatRequest
	GetAppScene() *string
	SetHistoryOwner(v string) *MedicalAgentChatRequest
	GetHistoryOwner() *string
	SetRequestId(v string) *MedicalAgentChatRequest
	GetRequestId() *string
	SetSessionId(v string) *MedicalAgentChatRequest
	GetSessionId() *string
	SetUserInfo(v *MedicalAgentChatRequestUserInfo) *MedicalAgentChatRequest
	GetUserInfo() *MedicalAgentChatRequestUserInfo
	SetMessages(v []*MedicalAgentChatRequestMessages) *MedicalAgentChatRequest
	GetMessages() []*MedicalAgentChatRequestMessages
	SetDeepthink(v string) *MedicalAgentChatRequest
	GetDeepthink() *string
	SetDirectAgent(v string) *MedicalAgentChatRequest
	GetDirectAgent() *string
	SetOutputAudio(v bool) *MedicalAgentChatRequest
	GetOutputAudio() *bool
	SetResponseStreaming(v bool) *MedicalAgentChatRequest
	GetResponseStreaming() *bool
}

type MedicalAgentChatRequest struct {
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
	// med-agent-text-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 必填。首次调用自行生成，同一会话续聊时复用。限 1–128 位英文字母、数字、点、下划线和连字符，不含冒号。
	//
	// This parameter is required.
	//
	// example:
	//
	// med-agent-text-001-session
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// 可选对象，省略用户身份保持匿名；显式提供时按凭据规则校验。
	UserInfo *MedicalAgentChatRequestUserInfo `json:"userInfo,omitempty" xml:"userInfo,omitempty" type:"Struct"`
	// 必填。按对话顺序提供非空消息数组，每项包含 role 和 content，最后一条为本轮 user 消息。
	//
	// This parameter is required.
	Messages []*MedicalAgentChatRequestMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
	// 可选。支持深度思考的医疗问答使用字符串 "true" 开启，"false" 关闭。
	//
	// example:
	//
	// false
	Deepthink *string `json:"deepthink,omitempty" xml:"deepthink,omitempty"`
	// 必填。医疗问答用 med_qa。体检报告解读用 medical_report，须已开通该能力，并在本轮提交文字问题和 PDF。
	//
	// This parameter is required.
	//
	// example:
	//
	// med_qa
	DirectAgent *string `json:"directAgent,omitempty" xml:"directAgent,omitempty"`
	// 可选。开通语音输出后，传布尔值 true 朗读回答。传 false 或省略时不请求音频。
	OutputAudio *bool `json:"outputAudio,omitempty" xml:"outputAudio,omitempty"`
	// 建议显式填写 JSON 布尔值。false 返回完整 JSON，true 返回 SSE。省略时，若服务收到的 Accept 包含 text/event-stream 或 X-DashScope-SSE 为 enable，则返回 SSE，否则返回完整 JSON。
	//
	// example:
	//
	// false
	ResponseStreaming *bool `json:"responseStreaming,omitempty" xml:"responseStreaming,omitempty"`
}

func (s MedicalAgentChatRequest) String() string {
	return dara.Prettify(s)
}

func (s MedicalAgentChatRequest) GoString() string {
	return s.String()
}

func (s *MedicalAgentChatRequest) GetAppId() *string {
	return s.AppId
}

func (s *MedicalAgentChatRequest) GetAppScene() *string {
	return s.AppScene
}

func (s *MedicalAgentChatRequest) GetHistoryOwner() *string {
	return s.HistoryOwner
}

func (s *MedicalAgentChatRequest) GetRequestId() *string {
	return s.RequestId
}

func (s *MedicalAgentChatRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *MedicalAgentChatRequest) GetUserInfo() *MedicalAgentChatRequestUserInfo {
	return s.UserInfo
}

func (s *MedicalAgentChatRequest) GetMessages() []*MedicalAgentChatRequestMessages {
	return s.Messages
}

func (s *MedicalAgentChatRequest) GetDeepthink() *string {
	return s.Deepthink
}

func (s *MedicalAgentChatRequest) GetDirectAgent() *string {
	return s.DirectAgent
}

func (s *MedicalAgentChatRequest) GetOutputAudio() *bool {
	return s.OutputAudio
}

func (s *MedicalAgentChatRequest) GetResponseStreaming() *bool {
	return s.ResponseStreaming
}

func (s *MedicalAgentChatRequest) SetAppId(v string) *MedicalAgentChatRequest {
	s.AppId = &v
	return s
}

func (s *MedicalAgentChatRequest) SetAppScene(v string) *MedicalAgentChatRequest {
	s.AppScene = &v
	return s
}

func (s *MedicalAgentChatRequest) SetHistoryOwner(v string) *MedicalAgentChatRequest {
	s.HistoryOwner = &v
	return s
}

func (s *MedicalAgentChatRequest) SetRequestId(v string) *MedicalAgentChatRequest {
	s.RequestId = &v
	return s
}

func (s *MedicalAgentChatRequest) SetSessionId(v string) *MedicalAgentChatRequest {
	s.SessionId = &v
	return s
}

func (s *MedicalAgentChatRequest) SetUserInfo(v *MedicalAgentChatRequestUserInfo) *MedicalAgentChatRequest {
	s.UserInfo = v
	return s
}

func (s *MedicalAgentChatRequest) SetMessages(v []*MedicalAgentChatRequestMessages) *MedicalAgentChatRequest {
	s.Messages = v
	return s
}

func (s *MedicalAgentChatRequest) SetDeepthink(v string) *MedicalAgentChatRequest {
	s.Deepthink = &v
	return s
}

func (s *MedicalAgentChatRequest) SetDirectAgent(v string) *MedicalAgentChatRequest {
	s.DirectAgent = &v
	return s
}

func (s *MedicalAgentChatRequest) SetOutputAudio(v bool) *MedicalAgentChatRequest {
	s.OutputAudio = &v
	return s
}

func (s *MedicalAgentChatRequest) SetResponseStreaming(v bool) *MedicalAgentChatRequest {
	s.ResponseStreaming = &v
	return s
}

func (s *MedicalAgentChatRequest) Validate() error {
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

type MedicalAgentChatRequestUserInfo struct {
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

func (s MedicalAgentChatRequestUserInfo) String() string {
	return dara.Prettify(s)
}

func (s MedicalAgentChatRequestUserInfo) GoString() string {
	return s.String()
}

func (s *MedicalAgentChatRequestUserInfo) GetDeviceId() *string {
	return s.DeviceId
}

func (s *MedicalAgentChatRequestUserInfo) GetUserId() *string {
	return s.UserId
}

func (s *MedicalAgentChatRequestUserInfo) GetUserIp() *string {
	return s.UserIp
}

func (s *MedicalAgentChatRequestUserInfo) GetUserName() *string {
	return s.UserName
}

func (s *MedicalAgentChatRequestUserInfo) SetDeviceId(v string) *MedicalAgentChatRequestUserInfo {
	s.DeviceId = &v
	return s
}

func (s *MedicalAgentChatRequestUserInfo) SetUserId(v string) *MedicalAgentChatRequestUserInfo {
	s.UserId = &v
	return s
}

func (s *MedicalAgentChatRequestUserInfo) SetUserIp(v string) *MedicalAgentChatRequestUserInfo {
	s.UserIp = &v
	return s
}

func (s *MedicalAgentChatRequestUserInfo) SetUserName(v string) *MedicalAgentChatRequestUserInfo {
	s.UserName = &v
	return s
}

func (s *MedicalAgentChatRequestUserInfo) Validate() error {
	return dara.Validate(s)
}

type MedicalAgentChatRequestMessages struct {
	// 必填。医疗问答可填文本或图文内容块。报告解读使用数组，同时提供非空文本块和 type 为 file_url 的文件块，PDF 地址填写在 fileUrl.url。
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

func (s MedicalAgentChatRequestMessages) String() string {
	return dara.Prettify(s)
}

func (s MedicalAgentChatRequestMessages) GoString() string {
	return s.String()
}

func (s *MedicalAgentChatRequestMessages) GetContent() interface{} {
	return s.Content
}

func (s *MedicalAgentChatRequestMessages) GetRole() *string {
	return s.Role
}

func (s *MedicalAgentChatRequestMessages) SetContent(v interface{}) *MedicalAgentChatRequestMessages {
	s.Content = v
	return s
}

func (s *MedicalAgentChatRequestMessages) SetRole(v string) *MedicalAgentChatRequestMessages {
	s.Role = &v
	return s
}

func (s *MedicalAgentChatRequestMessages) Validate() error {
	return dara.Validate(s)
}
