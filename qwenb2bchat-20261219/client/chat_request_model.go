// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChatRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *ChatRequest
	GetAppId() *string
	SetAppScene(v string) *ChatRequest
	GetAppScene() *string
	SetHistoryOwner(v string) *ChatRequest
	GetHistoryOwner() *string
	SetRequestId(v string) *ChatRequest
	GetRequestId() *string
	SetSessionId(v string) *ChatRequest
	GetSessionId() *string
	SetUserInfo(v *ChatRequestUserInfo) *ChatRequest
	GetUserInfo() *ChatRequestUserInfo
	SetMessages(v []*ChatRequestMessages) *ChatRequest
	GetMessages() []*ChatRequestMessages
	SetDebug(v interface{}) *ChatRequest
	GetDebug() interface{}
	SetDeepthink(v string) *ChatRequest
	GetDeepthink() *string
	SetDirectAgent(v string) *ChatRequest
	GetDirectAgent() *string
	SetEnableTextImageMixed(v bool) *ChatRequest
	GetEnableTextImageMixed() *bool
	SetMaxTokens(v int32) *ChatRequest
	GetMaxTokens() *int32
	SetOutputAudio(v bool) *ChatRequest
	GetOutputAudio() *bool
	SetResponseStreaming(v bool) *ChatRequest
	GetResponseStreaming() *bool
	SetTemperature(v float32) *ChatRequest
	GetTemperature() *float32
	SetTopP(v float32) *ChatRequest
	GetTopP() *float32
}

type ChatRequest struct {
	// 条件必填。凭据已绑定固定应用时可省略，填写时须与绑定值一致。未绑定时必填。若凭据限制了可用应用，请填写已获授权的应用标识，否则可自行命名。使用非空字符串，最长 256 个 UTF-16 代码单元，首尾不能有空白字符，不能含控制字符。
	//
	// example:
	//
	// my-app
	AppId *string `json:"appId,omitempty" xml:"appId,omitempty"`
	// 可选字符串，省略不补值，原样传递；允许空串，不接受 null 或非字符串。例 customer-service。不作为可信鉴权身份。
	//
	// example:
	//
	// customer-service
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
	// chat-example-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 必填。首次调用自行生成，同一会话续聊时复用。限 1–128 位英文字母、数字、点、下划线和连字符，不含冒号。
	//
	// This parameter is required.
	//
	// example:
	//
	// chat-session-001
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// 可选对象，省略用户身份保持匿名，不因配置用户映射而必填。显式用户值按凭据绑定/委托规则校验；其他字段是可选上下文。
	UserInfo *ChatRequestUserInfo `json:"userInfo,omitempty" xml:"userInfo,omitempty" type:"Struct"`
	// 必填非空数组。GATEWAY 每轮只传本轮 user 消息。CLIENT 可先传成对的 user 和 assistant 历史消息，再附本轮 user 消息。
	//
	// This parameter is required.
	Messages []*ChatRequestMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
	// 可选。使用精确字符串 debug_level=DEBUG1 请求联调诊断。公开诊断结果产生时可在 data.debug 中读取，字段允许缺省。
	//
	// example:
	//
	// debug_level=DEBUG1
	Debug interface{} `json:"debug,omitempty" xml:"debug,omitempty"`
	// 可选。使用字符串 "true" 或 "false"。普通对话推荐使用布尔参数 enableThinking，同时传入时以 enableThinking 为准。
	//
	// example:
	//
	// true
	Deepthink *string `json:"deepthink,omitempty" xml:"deepthink,omitempty"`
	// 普通对话省略此字段。如已获授权，可填 study_qa 指定学习 Agent。未获授权时返回 HTTP 403 和 PERMISSION_ERROR。直接调用医疗服务请使用千问健康的 MedicalAgentChat。
	//
	// example:
	//
	// study_qa
	DirectAgent *string `json:"directAgent,omitempty" xml:"directAgent,omitempty"`
	// 可选布尔值，所选 Agent 已开放时控制图文混排输出。网关保留并下传；缺省行为与支持的卡片类型按 Agent 契约，不假定统一默认。公开消息和卡片仍按 mimeType/metaData 解析。
	//
	// example:
	//
	// true
	EnableTextImageMixed *bool `json:"enableTextImageMixed,omitempty" xml:"enableTextImageMixed,omitempty"`
	// 可选，支持情况、范围、缺省和组合约束由所选 Agent 决定；网关不虚构统一默认。
	//
	// example:
	//
	// 1024
	MaxTokens *int32 `json:"maxTokens,omitempty" xml:"maxTokens,omitempty"`
	// 可选。开通语音输出后，传布尔值 true 朗读回答。传 false 或省略时不请求音频。
	//
	// example:
	//
	// false
	OutputAudio *bool `json:"outputAudio,omitempty" xml:"outputAudio,omitempty"`
	// 建议显式填写 JSON 布尔值。false 返回完整 JSON，true 返回 SSE。省略时，若服务收到的 Accept 包含 text/event-stream 或 X-DashScope-SSE 为 enable，则返回 SSE，否则返回完整 JSON。
	//
	// example:
	//
	// false
	ResponseStreaming *bool `json:"responseStreaming,omitempty" xml:"responseStreaming,omitempty"`
	// 可选，支持情况、范围、缺省和组合约束由所选 Agent 决定；网关不虚构统一默认。
	//
	// example:
	//
	// 0.7
	Temperature *float32 `json:"temperature,omitempty" xml:"temperature,omitempty"`
	// 可选，支持情况、范围、缺省和组合约束由所选 Agent 决定；网关不虚构统一默认。
	//
	// example:
	//
	// 0.8
	TopP *float32 `json:"topP,omitempty" xml:"topP,omitempty"`
}

func (s ChatRequest) String() string {
	return dara.Prettify(s)
}

func (s ChatRequest) GoString() string {
	return s.String()
}

func (s *ChatRequest) GetAppId() *string {
	return s.AppId
}

func (s *ChatRequest) GetAppScene() *string {
	return s.AppScene
}

func (s *ChatRequest) GetHistoryOwner() *string {
	return s.HistoryOwner
}

func (s *ChatRequest) GetRequestId() *string {
	return s.RequestId
}

func (s *ChatRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *ChatRequest) GetUserInfo() *ChatRequestUserInfo {
	return s.UserInfo
}

func (s *ChatRequest) GetMessages() []*ChatRequestMessages {
	return s.Messages
}

func (s *ChatRequest) GetDebug() interface{} {
	return s.Debug
}

func (s *ChatRequest) GetDeepthink() *string {
	return s.Deepthink
}

func (s *ChatRequest) GetDirectAgent() *string {
	return s.DirectAgent
}

func (s *ChatRequest) GetEnableTextImageMixed() *bool {
	return s.EnableTextImageMixed
}

func (s *ChatRequest) GetMaxTokens() *int32 {
	return s.MaxTokens
}

func (s *ChatRequest) GetOutputAudio() *bool {
	return s.OutputAudio
}

func (s *ChatRequest) GetResponseStreaming() *bool {
	return s.ResponseStreaming
}

func (s *ChatRequest) GetTemperature() *float32 {
	return s.Temperature
}

func (s *ChatRequest) GetTopP() *float32 {
	return s.TopP
}

func (s *ChatRequest) SetAppId(v string) *ChatRequest {
	s.AppId = &v
	return s
}

func (s *ChatRequest) SetAppScene(v string) *ChatRequest {
	s.AppScene = &v
	return s
}

func (s *ChatRequest) SetHistoryOwner(v string) *ChatRequest {
	s.HistoryOwner = &v
	return s
}

func (s *ChatRequest) SetRequestId(v string) *ChatRequest {
	s.RequestId = &v
	return s
}

func (s *ChatRequest) SetSessionId(v string) *ChatRequest {
	s.SessionId = &v
	return s
}

func (s *ChatRequest) SetUserInfo(v *ChatRequestUserInfo) *ChatRequest {
	s.UserInfo = v
	return s
}

func (s *ChatRequest) SetMessages(v []*ChatRequestMessages) *ChatRequest {
	s.Messages = v
	return s
}

func (s *ChatRequest) SetDebug(v interface{}) *ChatRequest {
	s.Debug = v
	return s
}

func (s *ChatRequest) SetDeepthink(v string) *ChatRequest {
	s.Deepthink = &v
	return s
}

func (s *ChatRequest) SetDirectAgent(v string) *ChatRequest {
	s.DirectAgent = &v
	return s
}

func (s *ChatRequest) SetEnableTextImageMixed(v bool) *ChatRequest {
	s.EnableTextImageMixed = &v
	return s
}

func (s *ChatRequest) SetMaxTokens(v int32) *ChatRequest {
	s.MaxTokens = &v
	return s
}

func (s *ChatRequest) SetOutputAudio(v bool) *ChatRequest {
	s.OutputAudio = &v
	return s
}

func (s *ChatRequest) SetResponseStreaming(v bool) *ChatRequest {
	s.ResponseStreaming = &v
	return s
}

func (s *ChatRequest) SetTemperature(v float32) *ChatRequest {
	s.Temperature = &v
	return s
}

func (s *ChatRequest) SetTopP(v float32) *ChatRequest {
	s.TopP = &v
	return s
}

func (s *ChatRequest) Validate() error {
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

type ChatRequestUserInfo struct {
	// 可选字符串，最多 256 个 UTF-16 代码单元，不接受 null。纯文本请求传空字符串可通过网关校验。如果本轮或历史消息包含媒体，提供时须为非空白且不含控制字符的字符串。不使用时省略。例 device-001。
	//
	// example:
	//
	// device-001
	DeviceId *string `json:"deviceId,omitempty" xml:"deviceId,omitempty"`
	// 始终可省略，省略保持匿名且不启用用户记忆；不因配置了用户映射自动变成必填。显式提供按业务凭据的用户绑定/委托规则校验。不是阿里云 UID；非空、最长256字符、无首尾空白或控制字符。例 user-001。
	//
	// example:
	//
	// user-001
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// 可选字符串，省略不补值；客户声明的业务用户 IP，不用于替代网关识别的可信来源 IP。允许空串，不接受 null。例 192.0.2.10。
	//
	// example:
	//
	// 192.0.2.10
	UserIp *string `json:"userIp,omitempty" xml:"userIp,omitempty"`
	// 可选字符串，省略不补值；允许空串，不接受 null。例 示例用户。
	//
	// example:
	//
	// 示例用户
	UserName *string `json:"userName,omitempty" xml:"userName,omitempty"`
}

func (s ChatRequestUserInfo) String() string {
	return dara.Prettify(s)
}

func (s ChatRequestUserInfo) GoString() string {
	return s.String()
}

func (s *ChatRequestUserInfo) GetDeviceId() *string {
	return s.DeviceId
}

func (s *ChatRequestUserInfo) GetUserId() *string {
	return s.UserId
}

func (s *ChatRequestUserInfo) GetUserIp() *string {
	return s.UserIp
}

func (s *ChatRequestUserInfo) GetUserName() *string {
	return s.UserName
}

func (s *ChatRequestUserInfo) SetDeviceId(v string) *ChatRequestUserInfo {
	s.DeviceId = &v
	return s
}

func (s *ChatRequestUserInfo) SetUserId(v string) *ChatRequestUserInfo {
	s.UserId = &v
	return s
}

func (s *ChatRequestUserInfo) SetUserIp(v string) *ChatRequestUserInfo {
	s.UserIp = &v
	return s
}

func (s *ChatRequestUserInfo) SetUserName(v string) *ChatRequestUserInfo {
	s.UserName = &v
	return s
}

func (s *ChatRequestUserInfo) Validate() error {
	return dara.Validate(s)
}

type ChatRequestMessages struct {
	// 必填。文本可直接传字符串，也可使用 type=text 的内容块并填写 text。已开通图片输入时，使用 type=image_url 的内容块并填写 imageUrl。图片引用可用非空字符串或仅含 url 的对象，取值为服务可访问的 HTTPS 图片地址或完整 Base64 Data URL。兼容 type=image 和同名 image 字段。每块只填写 type 和对应的内容字段，assistant 历史仅接受文本。已确认所用 Agent 开通文件输入时，按该 Agent 的接入约定提供文件 URL。图片示例见附录 A。
	//
	// This parameter is required.
	//
	// example:
	//
	// 你好，请介绍一下今天的科技新闻。
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// 必填，仅 user 或 assistant，区分大小写。两种托管模式都以本轮 user 结尾；不接受 system、tool、未知角色或连续两条 user。assistant 只能是文本历史。
	//
	// This parameter is required.
	//
	// example:
	//
	// user
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
}

func (s ChatRequestMessages) String() string {
	return dara.Prettify(s)
}

func (s ChatRequestMessages) GoString() string {
	return s.String()
}

func (s *ChatRequestMessages) GetContent() interface{} {
	return s.Content
}

func (s *ChatRequestMessages) GetRole() *string {
	return s.Role
}

func (s *ChatRequestMessages) SetContent(v interface{}) *ChatRequestMessages {
	s.Content = v
	return s
}

func (s *ChatRequestMessages) SetRole(v string) *ChatRequestMessages {
	s.Role = &v
	return s
}

func (s *ChatRequestMessages) Validate() error {
	return dara.Validate(s)
}
