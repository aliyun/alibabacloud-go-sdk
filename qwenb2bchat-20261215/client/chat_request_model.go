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
	// 必填。填写 requestId、sessionId 和 historyOwner。未绑定固定应用时还要填写 appId。
	Communication *ChatRequestCommunication `json:"communication,omitempty" xml:"communication,omitempty" type:"Struct"`
	// 必填对象，仅接受 messages。没有默认值。
	Data *ChatRequestData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// 可选。建议显式填写布尔值 responseStreaming。enableThinking 控制深度思考。专业版普通对话可省略 medQa 和 studyQa，系统根据问题选择医疗问答或学习辅导。将对应开关设为 false 可关闭该能力。指定学习 Agent 需另获授权。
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
	// example:
	//
	// GATEWAY
	HistoryOwner *string `json:"historyOwner,omitempty" xml:"historyOwner,omitempty"`
	// 必填。与请求头 X-Request-Id 使用同一个值。限 1–128 位英文字母、数字、点、下划线和连字符，不含冒号。不能以 gw-ingress- 开头。
	//
	// example:
	//
	// chat-example-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 必填。首次调用自行生成，同一会话续聊时复用。限 1–128 位英文字母、数字、点、下划线和连字符，不含冒号。
	//
	// example:
	//
	// chat-session-001
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// 可选对象，省略用户身份保持匿名，不因配置用户映射而必填。显式用户值按凭据绑定/委托规则校验；其他字段是可选上下文。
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
	// 必填非空数组。GATEWAY 每轮只传本轮 user 消息。CLIENT 可先传成对的 user 和 assistant 历史消息，再附本轮 user 消息。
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
	// 必填。文本可直接传字符串，也可使用 type=text 的内容块并填写 text。已开通图片输入时，使用 type=image_url 的内容块并填写 imageUrl。图片引用可用非空字符串或仅含 url 的对象，取值为服务可访问的 HTTPS 图片地址或完整 Base64 Data URL。兼容 type=image 和同名 image 字段。每块只填写 type 和对应的内容字段，assistant 历史仅接受文本。已确认所用 Agent 开通文件输入时，按该 Agent 的接入约定提供文件 URL。图片示例见附录 A。
	//
	// example:
	//
	// 你好，请介绍一下今天的科技新闻。
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// 必填，仅 user 或 assistant，区分大小写。两种托管模式都以本轮 user 结尾；不接受 system、tool、未知角色或连续两条 user。assistant 只能是文本历史。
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
