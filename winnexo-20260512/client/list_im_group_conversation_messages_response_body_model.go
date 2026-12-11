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
	// The business error code returned when the call fails.
	//
	// example:
	//
	// ERR.Robject.Chat.ConversationNotFound
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The ID of the Winnexo conversation queried in this request.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// Returned during pagination. A value of true indicates that an older page exists. You can continue to paginate even if the message array on the current page is empty.
	//
	// example:
	//
	// true
	HasMore *bool `json:"hasMore,omitempty" xml:"hasMore,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// Conversation not found
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The visible message history. If no pagination parameters are passed, the complete visible history is returned. If pagination is used, the current page is returned, with entries sorted in chronological order. Even if the visible messages on the current page are empty, older data may still exist. Refer to the hasMore field to determine whether more data exists.
	//
	// example:
	//
	// []
	Messages []*ListImGroupConversationMessagesResponseBodyMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
	// Returned during pagination. Pass this value as the cursor in the next query to read the older page of the same conversation. This field is empty on the last page.
	//
	// example:
	//
	// eyJ2IjoxLCJzZXEiOjEwMH0
	NextCursor *string `json:"nextCursor,omitempty" xml:"nextCursor,omitempty"`
	// The ID of the API request. Used to troubleshoot call issues.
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
	// The original in-site message body. For assistant messages, this may be a JSON string containing the data querying procedure, tool invocation, and final answer.
	//
	// example:
	//
	// Sales query completed
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// Specifies whether the model conversation context was cleared after this message.
	//
	// example:
	//
	// false
	ContextCleared *bool `json:"contextCleared,omitempty" xml:"contextCleared,omitempty"`
	// The segment marker for intelligent troubleshooting conversations. A value of carried_context indicates the historical context carried over from the original conversation, and diagnosis indicates the messages generated during this troubleshooting session.
	//
	// example:
	//
	// diagnosis
	DiagnosisSegment *string `json:"diagnosisSegment,omitempty" xml:"diagnosisSegment,omitempty"`
	// The direct source of the inherited history for the current conversation.
	//
	// example:
	//
	// {"type":"conversation","id":"00000000-0000-4000-8000-000000000002","title":"Daily Sales Analysis","available":true}
	ForkSource *ListImGroupConversationMessagesResponseBodyMessagesForkSource `json:"forkSource,omitempty" xml:"forkSource,omitempty" type:"Struct"`
	// Specifies whether the message is a historical message copied when continuing a shared conversation.
	//
	// example:
	//
	// false
	FromShare *bool `json:"fromShare,omitempty" xml:"fromShare,omitempty"`
	// The message ID.
	//
	// example:
	//
	// msg_sales_reply_01
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// Specifies whether this message is the last message in the inherited history.
	//
	// example:
	//
	// false
	IsForkBoundary *bool `json:"isForkBoundary,omitempty" xml:"isForkBoundary,omitempty"`
	// The extended information of the message. The segments and context_items fields of user messages can carry references and annotations for history display.
	//
	// example:
	//
	// {"segments":[],"context_items":[]}
	Metadata map[string]interface{} `json:"metadata,omitempty" xml:"metadata,omitempty"`
	// The message object type.
	//
	// example:
	//
	// chat.completion
	Object *string `json:"object,omitempty" xml:"object,omitempty"`
	// The role of the message in the conversation.
	//
	// example:
	//
	// assistant
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// The usage summary for the corresponding assistant turn.
	//
	// example:
	//
	// {"status":"ready","totalCreditCost":"1.20","usedModels":["standard"]}
	RoundUsage *ListImGroupConversationMessagesResponseBodyMessagesRoundUsage `json:"roundUsage,omitempty" xml:"roundUsage,omitempty" type:"Struct"`
	// The avatar URL of the message sender. Empty if no avatar is available.
	//
	// example:
	//
	// https://example.com/avatars/sales-assistant.png
	SenderAvatar *string `json:"senderAvatar,omitempty" xml:"senderAvatar,omitempty"`
	// The identifier of the message sender.
	//
	// example:
	//
	// sales-assistant
	SenderId *string `json:"senderId,omitempty" xml:"senderId,omitempty"`
	// The display name of the message sender.
	//
	// example:
	//
	// Sales Assistant
	SenderName *string `json:"senderName,omitempty" xml:"senderName,omitempty"`
	// The sender type. A value of user indicates a user, assistant indicates an assistant, system indicates the system, and unknown indicates an unknown sender.
	//
	// example:
	//
	// assistant
	SenderType *string `json:"senderType,omitempty" xml:"senderType,omitempty"`
	// The display name of the user who shared the conversation.
	//
	// example:
	//
	// Sales Analyst
	ShareUserName *string `json:"shareUserName,omitempty" xml:"shareUserName,omitempty"`
	// The processing status of the message. A value of completed indicates that the message has been processed.
	//
	// example:
	//
	// completed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The trace ID of the message processing pipeline. Empty if not recorded.
	//
	// example:
	//
	// exampleTraceId
	TraceId *string `json:"traceId,omitempty" xml:"traceId,omitempty"`
	// The update time of the message. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1795670400
	UpdateAt *int64 `json:"updateAt,omitempty" xml:"updateAt,omitempty"`
	// The feedback type of the current user on the message. A value of LIKE indicates a thumbs-up, DISLIKE indicates a thumbs-down, and CANCEL indicates canceled feedback.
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
	// Specifies whether the source object still exists and is accessible to the current caller.
	//
	// example:
	//
	// true
	Available *bool `json:"available,omitempty" xml:"available,omitempty"`
	// The ID of the inheritance source object.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000002
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The title of the inheritance source object. Empty if not recorded.
	//
	// example:
	//
	// Daily Sales Analysis
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The type of the inheritance source, which can be a conversation, task execution, or skill output.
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
	// The usage statistics status. A value of pending indicates that statistics are being calculated, ready indicates that statistics are ready, and unavailable indicates that statistics are unavailable.
	//
	// example:
	//
	// ready
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The number of credits consumed in this turn, returned as a decimal string.
	//
	// example:
	//
	// 1.20
	TotalCreditCost *string `json:"totalCreditCost,omitempty" xml:"totalCreditCost,omitempty"`
	// The list of model identifiers used in this turn.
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
