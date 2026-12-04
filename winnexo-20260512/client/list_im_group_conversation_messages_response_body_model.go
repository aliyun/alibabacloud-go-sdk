// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListImGroupConversationMessagesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListImGroupConversationMessagesResponseBody
	GetCode() *string
	SetConversationId(v string) *ListImGroupConversationMessagesResponseBody
	GetConversationId() *string
	SetHasMore(v bool) *ListImGroupConversationMessagesResponseBody
	GetHasMore() *bool
	SetMessage(v string) *ListImGroupConversationMessagesResponseBody
	GetMessage() *string
	SetMessages(v []*ListImGroupConversationMessagesResponseBodyMessages) *ListImGroupConversationMessagesResponseBody
	GetMessages() []*ListImGroupConversationMessagesResponseBodyMessages
	SetNextCursor(v string) *ListImGroupConversationMessagesResponseBody
	GetNextCursor() *string
	SetRequestId(v string) *ListImGroupConversationMessagesResponseBody
	GetRequestId() *string
}

type ListImGroupConversationMessagesResponseBody struct {
	// 调用失败时返回的业务错误码。
	//
	// example:
	//
	// ERR.Robject.Chat.ConversationNotFound
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 本次查询的 Winnexo 会话 ID。
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// 分页时返回。true 表示还有更早一页，即使当前页消息数组为空也可继续翻页。
	//
	// example:
	//
	// true
	HasMore *bool `json:"hasMore,omitempty" xml:"hasMore,omitempty"`
	// 调用失败时返回的错误说明。
	//
	// example:
	//
	// 对话未找到
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// 不传分页参数时返回完整可见历史。分页时返回当前页，页内按时间线正序排列。当页可见消息为空时仍可能有更早的数据，请以 hasMore 为准。
	//
	// example:
	//
	// []
	Messages []*ListImGroupConversationMessagesResponseBodyMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
	// 分页时返回。将该值作为下一次查询的 cursor，以读取同一会话更早一页。最后一页为空。
	//
	// example:
	//
	// eyJ2IjoxLCJzZXEiOjEwMH0
	NextCursor *string `json:"nextCursor,omitempty" xml:"nextCursor,omitempty"`
	// 本次 API 请求的标识，用于排查调用问题。
	//
	// example:
	//
	// 59D96E2A-9E21-4DF2-839D-20E57B1B4F77
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListImGroupConversationMessagesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListImGroupConversationMessagesResponseBody) GoString() string {
	return s.String()
}

func (s *ListImGroupConversationMessagesResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListImGroupConversationMessagesResponseBody) GetConversationId() *string {
	return s.ConversationId
}

func (s *ListImGroupConversationMessagesResponseBody) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListImGroupConversationMessagesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListImGroupConversationMessagesResponseBody) GetMessages() []*ListImGroupConversationMessagesResponseBodyMessages {
	return s.Messages
}

func (s *ListImGroupConversationMessagesResponseBody) GetNextCursor() *string {
	return s.NextCursor
}

func (s *ListImGroupConversationMessagesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListImGroupConversationMessagesResponseBody) SetCode(v string) *ListImGroupConversationMessagesResponseBody {
	s.Code = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBody) SetConversationId(v string) *ListImGroupConversationMessagesResponseBody {
	s.ConversationId = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBody) SetHasMore(v bool) *ListImGroupConversationMessagesResponseBody {
	s.HasMore = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBody) SetMessage(v string) *ListImGroupConversationMessagesResponseBody {
	s.Message = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBody) SetMessages(v []*ListImGroupConversationMessagesResponseBodyMessages) *ListImGroupConversationMessagesResponseBody {
	s.Messages = v
	return s
}

func (s *ListImGroupConversationMessagesResponseBody) SetNextCursor(v string) *ListImGroupConversationMessagesResponseBody {
	s.NextCursor = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBody) SetRequestId(v string) *ListImGroupConversationMessagesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBody) Validate() error {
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

type ListImGroupConversationMessagesResponseBodyMessages struct {
	// 站内原始消息正文。助手消息可能是包含问数过程、工具调用和最终回答的 JSON 字符串。
	//
	// example:
	//
	// 已完成销售额查询。
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// 是否在此消息之后清空过模型会话上下文。
	//
	// example:
	//
	// false
	ContextCleared *bool `json:"contextCleared,omitempty" xml:"contextCleared,omitempty"`
	// 智能排查会话的分段标记。carried_context 表示从原会话带入的历史上下文，diagnosis 表示本次排查产生的消息。
	//
	// example:
	//
	// diagnosis
	DiagnosisSegment *string `json:"diagnosisSegment,omitempty" xml:"diagnosisSegment,omitempty"`
	// 当前会话继承历史的直接来源。
	//
	// example:
	//
	// {"type":"conversation","id":"00000000-0000-4000-8000-000000000002","title":"每日销售分析","available":true}
	ForkSource *ListImGroupConversationMessagesResponseBodyMessagesForkSource `json:"forkSource,omitempty" xml:"forkSource,omitempty" type:"Struct"`
	// 是否为分享续聊时复制的历史消息。
	//
	// example:
	//
	// false
	FromShare *bool `json:"fromShare,omitempty" xml:"fromShare,omitempty"`
	// 消息 ID。
	//
	// example:
	//
	// msg_sales_reply_01
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// 此消息是否为继承历史中的最后一条消息。
	//
	// example:
	//
	// false
	IsForkBoundary *bool `json:"isForkBoundary,omitempty" xml:"isForkBoundary,omitempty"`
	// 消息扩展信息。用户消息的 segments 和 context_items 可携带用于历史回显的引用与批注。
	//
	// example:
	//
	// {"segments":[],"context_items":[]}
	Metadata map[string]interface{} `json:"metadata,omitempty" xml:"metadata,omitempty"`
	// 消息对象类型。
	//
	// example:
	//
	// chat.completion
	Object *string `json:"object,omitempty" xml:"object,omitempty"`
	// 消息在会话中的角色。
	//
	// example:
	//
	// assistant
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// 对应助手轮次的用量摘要。
	//
	// example:
	//
	// {"status":"ready","totalCreditCost":"1.20","usedModels":["standard"]}
	RoundUsage *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage `json:"roundUsage,omitempty" xml:"roundUsage,omitempty" type:"Struct"`
	// 消息发送者的头像地址。没有头像时为空。
	//
	// example:
	//
	// https://example.com/avatars/sales-assistant.png
	SenderAvatar *string `json:"senderAvatar,omitempty" xml:"senderAvatar,omitempty"`
	// 消息发送者的标识。
	//
	// example:
	//
	// sales-assistant
	SenderId *string `json:"senderId,omitempty" xml:"senderId,omitempty"`
	// 消息发送者的展示名。
	//
	// example:
	//
	// 销售助手
	SenderName *string `json:"senderName,omitempty" xml:"senderName,omitempty"`
	// 发送者类别。user 表示用户，assistant 表示助手，system 表示系统，unknown 表示未知。
	//
	// example:
	//
	// assistant
	SenderType *string `json:"senderType,omitempty" xml:"senderType,omitempty"`
	// 分享来源用户的展示名。
	//
	// example:
	//
	// 销售分析员
	ShareUserName *string `json:"shareUserName,omitempty" xml:"shareUserName,omitempty"`
	// 消息处理状态。completed 表示消息已处理完成。
	//
	// example:
	//
	// completed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 消息处理链路的追踪 ID。未记录时为空。
	//
	// example:
	//
	// exampleTraceId
	TraceId *string `json:"traceId,omitempty" xml:"traceId,omitempty"`
	// 消息更新时间，使用 Unix 时间戳，单位为秒。
	//
	// example:
	//
	// 1795670400
	UpdateAt *int64 `json:"updateAt,omitempty" xml:"updateAt,omitempty"`
	// 当前用户对消息的反馈类型。LIKE 表示点赞，DISLIKE 表示点踩，CANCEL 表示取消反馈。
	//
	// example:
	//
	// LIKE
	UserFeedback *string `json:"userFeedback,omitempty" xml:"userFeedback,omitempty"`
}

func (s ListImGroupConversationMessagesResponseBodyMessages) String() string {
	return dara.Prettify(s)
}

func (s ListImGroupConversationMessagesResponseBodyMessages) GoString() string {
	return s.String()
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetContent() *string {
	return s.Content
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetContextCleared() *bool {
	return s.ContextCleared
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetDiagnosisSegment() *string {
	return s.DiagnosisSegment
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetForkSource() *ListImGroupConversationMessagesResponseBodyMessagesForkSource {
	return s.ForkSource
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetFromShare() *bool {
	return s.FromShare
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetId() *string {
	return s.Id
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetIsForkBoundary() *bool {
	return s.IsForkBoundary
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetMetadata() map[string]interface{} {
	return s.Metadata
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetObject() *string {
	return s.Object
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetRole() *string {
	return s.Role
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetRoundUsage() *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage {
	return s.RoundUsage
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetSenderAvatar() *string {
	return s.SenderAvatar
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetSenderId() *string {
	return s.SenderId
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetSenderName() *string {
	return s.SenderName
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetSenderType() *string {
	return s.SenderType
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetShareUserName() *string {
	return s.ShareUserName
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetStatus() *string {
	return s.Status
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetTraceId() *string {
	return s.TraceId
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetUpdateAt() *int64 {
	return s.UpdateAt
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) GetUserFeedback() *string {
	return s.UserFeedback
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetContent(v string) *ListImGroupConversationMessagesResponseBodyMessages {
	s.Content = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetContextCleared(v bool) *ListImGroupConversationMessagesResponseBodyMessages {
	s.ContextCleared = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetDiagnosisSegment(v string) *ListImGroupConversationMessagesResponseBodyMessages {
	s.DiagnosisSegment = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetForkSource(v *ListImGroupConversationMessagesResponseBodyMessagesForkSource) *ListImGroupConversationMessagesResponseBodyMessages {
	s.ForkSource = v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetFromShare(v bool) *ListImGroupConversationMessagesResponseBodyMessages {
	s.FromShare = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetId(v string) *ListImGroupConversationMessagesResponseBodyMessages {
	s.Id = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetIsForkBoundary(v bool) *ListImGroupConversationMessagesResponseBodyMessages {
	s.IsForkBoundary = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetMetadata(v map[string]interface{}) *ListImGroupConversationMessagesResponseBodyMessages {
	s.Metadata = v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetObject(v string) *ListImGroupConversationMessagesResponseBodyMessages {
	s.Object = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetRole(v string) *ListImGroupConversationMessagesResponseBodyMessages {
	s.Role = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetRoundUsage(v *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage) *ListImGroupConversationMessagesResponseBodyMessages {
	s.RoundUsage = v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetSenderAvatar(v string) *ListImGroupConversationMessagesResponseBodyMessages {
	s.SenderAvatar = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetSenderId(v string) *ListImGroupConversationMessagesResponseBodyMessages {
	s.SenderId = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetSenderName(v string) *ListImGroupConversationMessagesResponseBodyMessages {
	s.SenderName = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetSenderType(v string) *ListImGroupConversationMessagesResponseBodyMessages {
	s.SenderType = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetShareUserName(v string) *ListImGroupConversationMessagesResponseBodyMessages {
	s.ShareUserName = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetStatus(v string) *ListImGroupConversationMessagesResponseBodyMessages {
	s.Status = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetTraceId(v string) *ListImGroupConversationMessagesResponseBodyMessages {
	s.TraceId = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetUpdateAt(v int64) *ListImGroupConversationMessagesResponseBodyMessages {
	s.UpdateAt = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) SetUserFeedback(v string) *ListImGroupConversationMessagesResponseBodyMessages {
	s.UserFeedback = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessages) Validate() error {
	if s.ForkSource != nil {
		if err := s.ForkSource.Validate(); err != nil {
			return err
		}
	}
	if s.RoundUsage != nil {
		if err := s.RoundUsage.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListImGroupConversationMessagesResponseBodyMessagesForkSource struct {
	// 来源对象是否仍存在且可被当前调用方访问。
	//
	// example:
	//
	// true
	Available *bool `json:"available,omitempty" xml:"available,omitempty"`
	// 继承来源对象的 ID。
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000002
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// 继承来源对象的标题。未记录时为空。
	//
	// example:
	//
	// 每日销售分析
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// 继承来源类型，可为会话、任务执行或技能输出。
	//
	// example:
	//
	// conversation
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListImGroupConversationMessagesResponseBodyMessagesForkSource) String() string {
	return dara.Prettify(s)
}

func (s ListImGroupConversationMessagesResponseBodyMessagesForkSource) GoString() string {
	return s.String()
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesForkSource) GetAvailable() *bool {
	return s.Available
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesForkSource) GetId() *string {
	return s.Id
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesForkSource) GetTitle() *string {
	return s.Title
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesForkSource) GetType() *string {
	return s.Type
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesForkSource) SetAvailable(v bool) *ListImGroupConversationMessagesResponseBodyMessagesForkSource {
	s.Available = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesForkSource) SetId(v string) *ListImGroupConversationMessagesResponseBodyMessagesForkSource {
	s.Id = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesForkSource) SetTitle(v string) *ListImGroupConversationMessagesResponseBodyMessagesForkSource {
	s.Title = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesForkSource) SetType(v string) *ListImGroupConversationMessagesResponseBodyMessagesForkSource {
	s.Type = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesForkSource) Validate() error {
	return dara.Validate(s)
}

type ListImGroupConversationMessagesResponseBodyMessagesRoundUsage struct {
	// 用量统计状态。pending 表示统计中，ready 表示已就绪，unavailable 表示不可用。
	//
	// example:
	//
	// ready
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 本轮消耗的 Credit 数量，以十进制字符串返回。
	//
	// example:
	//
	// 1.20
	TotalCreditCost *string `json:"totalCreditCost,omitempty" xml:"totalCreditCost,omitempty"`
	// 本轮使用的模型标识列表。
	//
	// example:
	//
	// ["standard"]
	UsedModels []*string `json:"usedModels,omitempty" xml:"usedModels,omitempty" type:"Repeated"`
}

func (s ListImGroupConversationMessagesResponseBodyMessagesRoundUsage) String() string {
	return dara.Prettify(s)
}

func (s ListImGroupConversationMessagesResponseBodyMessagesRoundUsage) GoString() string {
	return s.String()
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage) GetStatus() *string {
	return s.Status
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage) GetTotalCreditCost() *string {
	return s.TotalCreditCost
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage) GetUsedModels() []*string {
	return s.UsedModels
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage) SetStatus(v string) *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage {
	s.Status = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage) SetTotalCreditCost(v string) *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage {
	s.TotalCreditCost = &v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage) SetUsedModels(v []*string) *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage {
	s.UsedModels = v
	return s
}

func (s *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage) Validate() error {
	return dara.Validate(s)
}
