// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMessagesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*GetMessagesResponseBodyData) *GetMessagesResponseBody
	GetData() []*GetMessagesResponseBodyData
	SetHasMore(v bool) *GetMessagesResponseBody
	GetHasMore() *bool
	SetLimit(v int64) *GetMessagesResponseBody
	GetLimit() *int64
	SetRequestId(v string) *GetMessagesResponseBody
	GetRequestId() *string
}

type GetMessagesResponseBody struct {
	// The query results.
	Data []*GetMessagesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// Indicates whether there is a next page.
	//
	// example:
	//
	// true
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// The maximum number of query results.
	//
	// example:
	//
	// 100
	Limit *int64 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The request ID.
	//
	// example:
	//
	// FE9C65D7-930F-57A5-A207-8C396329****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetMessagesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMessagesResponseBody) GoString() string {
	return s.String()
}

func (s *GetMessagesResponseBody) GetData() []*GetMessagesResponseBodyData {
	return s.Data
}

func (s *GetMessagesResponseBody) GetHasMore() *bool {
	return s.HasMore
}

func (s *GetMessagesResponseBody) GetLimit() *int64 {
	return s.Limit
}

func (s *GetMessagesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMessagesResponseBody) SetData(v []*GetMessagesResponseBodyData) *GetMessagesResponseBody {
	s.Data = v
	return s
}

func (s *GetMessagesResponseBody) SetHasMore(v bool) *GetMessagesResponseBody {
	s.HasMore = &v
	return s
}

func (s *GetMessagesResponseBody) SetLimit(v int64) *GetMessagesResponseBody {
	s.Limit = &v
	return s
}

func (s *GetMessagesResponseBody) SetRequestId(v string) *GetMessagesResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMessagesResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetMessagesResponseBodyData struct {
	// The reply.
	//
	// example:
	//
	// The disk usage of instance rm-bp14as9914vd3***	- is 23%, so no expansion is required at this time. If you need to view the detailed configuration or performance monitoring of a specific instance, or perform other operations, let me know
	Answer *string `json:"Answer,omitempty" xml:"Answer,omitempty"`
	// The conversation ID.
	//
	// example:
	//
	// 9cbbe885-b240-4803-9d15-6781a3fd****
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	// The time when the message was created. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1763986004
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The list of events.
	Events []*GetMessagesResponseBodyDataEvents `json:"Events,omitempty" xml:"Events,omitempty" type:"Repeated"`
	// The feedback.
	//
	// example:
	//
	// like
	Feedback *string `json:"Feedback,omitempty" xml:"Feedback,omitempty"`
	// The time when the message generation was completed. The value is a UNIX timestamp in seconds. This field is empty if the generation is not complete.
	//
	// example:
	//
	// 1767323076
	GenerationFinishedAt *string `json:"GenerationFinishedAt,omitempty" xml:"GenerationFinishedAt,omitempty"`
	// The time when the message started to be generated. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1767323045
	GenerationStartedAt *string `json:"GenerationStartedAt,omitempty" xml:"GenerationStartedAt,omitempty"`
	// The message generation status. For example, completed indicates that the generation is complete.
	//
	// example:
	//
	// completed
	GenerationStatus *string `json:"GenerationStatus,omitempty" xml:"GenerationStatus,omitempty"`
	// The message ID.
	//
	// example:
	//
	// 84dc9f9b-424a-404d-9c36-35e9d000****
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the last sent streaming event. You can use this ID to identify the output progress.
	//
	// example:
	//
	// 5561345587003-4
	LastSentEntryId *string `json:"LastSentEntryId,omitempty" xml:"LastSentEntryId,omitempty"`
	// The list of attachments associated with this message.
	MessageFiles []*GetMessagesResponseBodyDataMessageFiles `json:"MessageFiles,omitempty" xml:"MessageFiles,omitempty" type:"Repeated"`
	// The query statement.
	//
	// example:
	//
	// What is the disk usage of instance rm-bp14as9914vd3****, and does it need to be expanded?
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The retrieved resources.
	RetrieverResources []interface{} `json:"RetrieverResources,omitempty" xml:"RetrieverResources,omitempty" type:"Repeated"`
	// The streaming output ID used during message generation. This field can be empty.
	//
	// example:
	//
	// xa:stream:msg:7f4a9b2c-63de-4e81-9a27-5cb8d103e6f2
	StreamKey *string `json:"StreamKey,omitempty" xml:"StreamKey,omitempty"`
}

func (s GetMessagesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMessagesResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMessagesResponseBodyData) GetAnswer() *string {
	return s.Answer
}

func (s *GetMessagesResponseBodyData) GetConversationId() *string {
	return s.ConversationId
}

func (s *GetMessagesResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetMessagesResponseBodyData) GetEvents() []*GetMessagesResponseBodyDataEvents {
	return s.Events
}

func (s *GetMessagesResponseBodyData) GetFeedback() *string {
	return s.Feedback
}

func (s *GetMessagesResponseBodyData) GetGenerationFinishedAt() *string {
	return s.GenerationFinishedAt
}

func (s *GetMessagesResponseBodyData) GetGenerationStartedAt() *string {
	return s.GenerationStartedAt
}

func (s *GetMessagesResponseBodyData) GetGenerationStatus() *string {
	return s.GenerationStatus
}

func (s *GetMessagesResponseBodyData) GetId() *string {
	return s.Id
}

func (s *GetMessagesResponseBodyData) GetLastSentEntryId() *string {
	return s.LastSentEntryId
}

func (s *GetMessagesResponseBodyData) GetMessageFiles() []*GetMessagesResponseBodyDataMessageFiles {
	return s.MessageFiles
}

func (s *GetMessagesResponseBodyData) GetQuery() *string {
	return s.Query
}

func (s *GetMessagesResponseBodyData) GetRetrieverResources() []interface{} {
	return s.RetrieverResources
}

func (s *GetMessagesResponseBodyData) GetStreamKey() *string {
	return s.StreamKey
}

func (s *GetMessagesResponseBodyData) SetAnswer(v string) *GetMessagesResponseBodyData {
	s.Answer = &v
	return s
}

func (s *GetMessagesResponseBodyData) SetConversationId(v string) *GetMessagesResponseBodyData {
	s.ConversationId = &v
	return s
}

func (s *GetMessagesResponseBodyData) SetCreatedAt(v string) *GetMessagesResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetMessagesResponseBodyData) SetEvents(v []*GetMessagesResponseBodyDataEvents) *GetMessagesResponseBodyData {
	s.Events = v
	return s
}

func (s *GetMessagesResponseBodyData) SetFeedback(v string) *GetMessagesResponseBodyData {
	s.Feedback = &v
	return s
}

func (s *GetMessagesResponseBodyData) SetGenerationFinishedAt(v string) *GetMessagesResponseBodyData {
	s.GenerationFinishedAt = &v
	return s
}

func (s *GetMessagesResponseBodyData) SetGenerationStartedAt(v string) *GetMessagesResponseBodyData {
	s.GenerationStartedAt = &v
	return s
}

func (s *GetMessagesResponseBodyData) SetGenerationStatus(v string) *GetMessagesResponseBodyData {
	s.GenerationStatus = &v
	return s
}

func (s *GetMessagesResponseBodyData) SetId(v string) *GetMessagesResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetMessagesResponseBodyData) SetLastSentEntryId(v string) *GetMessagesResponseBodyData {
	s.LastSentEntryId = &v
	return s
}

func (s *GetMessagesResponseBodyData) SetMessageFiles(v []*GetMessagesResponseBodyDataMessageFiles) *GetMessagesResponseBodyData {
	s.MessageFiles = v
	return s
}

func (s *GetMessagesResponseBodyData) SetQuery(v string) *GetMessagesResponseBodyData {
	s.Query = &v
	return s
}

func (s *GetMessagesResponseBodyData) SetRetrieverResources(v []interface{}) *GetMessagesResponseBodyData {
	s.RetrieverResources = v
	return s
}

func (s *GetMessagesResponseBodyData) SetStreamKey(v string) *GetMessagesResponseBodyData {
	s.StreamKey = &v
	return s
}

func (s *GetMessagesResponseBodyData) Validate() error {
	if s.Events != nil {
		for _, item := range s.Events {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.MessageFiles != nil {
		for _, item := range s.MessageFiles {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetMessagesResponseBodyDataEvents struct {
	// The tool invocation approval status.
	//
	// example:
	//
	// pending
	ApprovalStatus *string `json:"ApprovalStatus,omitempty" xml:"ApprovalStatus,omitempty"`
	// The tool invocation ID.
	//
	// example:
	//
	// call-example
	CallId *string `json:"CallId,omitempty" xml:"CallId,omitempty"`
	// The conversation ID.
	//
	// example:
	//
	// conversation-example
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	// The tool invocation description.
	//
	// example:
	//
	// Search ContextDB records
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The message ID.
	//
	// example:
	//
	// message-example
	MessageId *string `json:"MessageId,omitempty" xml:"MessageId,omitempty"`
	// The tool approval round ID.
	//
	// example:
	//
	// round-example
	RoundId *string `json:"RoundId,omitempty" xml:"RoundId,omitempty"`
	// The tool invocation parameters.
	//
	// example:
	//
	// {"query": "实例磁盘使用率"}
	ToolArguments map[string]interface{} `json:"ToolArguments,omitempty" xml:"ToolArguments,omitempty"`
	// The tool name.
	//
	// example:
	//
	// contextdb.search
	ToolName *string `json:"ToolName,omitempty" xml:"ToolName,omitempty"`
	// The content carried by the event. The content varies based on the event type.
	//
	// example:
	//
	// The user asks about the storage expansion method for instance pgm-example12345678 (PostgreSQL, cn-hangzhou). First retrieve relevant documents, then query the instance configuration.
	//
	// The current session is in read-only mode, providing only operation instructions without executing changes
	Answer *string `json:"answer,omitempty" xml:"answer,omitempty"`
	// The event type. For example, thinking indicates a thinking event.
	//
	// example:
	//
	// thinking
	Event *string `json:"event,omitempty" xml:"event,omitempty"`
}

func (s GetMessagesResponseBodyDataEvents) String() string {
	return dara.Prettify(s)
}

func (s GetMessagesResponseBodyDataEvents) GoString() string {
	return s.String()
}

func (s *GetMessagesResponseBodyDataEvents) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *GetMessagesResponseBodyDataEvents) GetCallId() *string {
	return s.CallId
}

func (s *GetMessagesResponseBodyDataEvents) GetConversationId() *string {
	return s.ConversationId
}

func (s *GetMessagesResponseBodyDataEvents) GetDescription() *string {
	return s.Description
}

func (s *GetMessagesResponseBodyDataEvents) GetMessageId() *string {
	return s.MessageId
}

func (s *GetMessagesResponseBodyDataEvents) GetRoundId() *string {
	return s.RoundId
}

func (s *GetMessagesResponseBodyDataEvents) GetToolArguments() map[string]interface{} {
	return s.ToolArguments
}

func (s *GetMessagesResponseBodyDataEvents) GetToolName() *string {
	return s.ToolName
}

func (s *GetMessagesResponseBodyDataEvents) GetAnswer() *string {
	return s.Answer
}

func (s *GetMessagesResponseBodyDataEvents) GetEvent() *string {
	return s.Event
}

func (s *GetMessagesResponseBodyDataEvents) SetApprovalStatus(v string) *GetMessagesResponseBodyDataEvents {
	s.ApprovalStatus = &v
	return s
}

func (s *GetMessagesResponseBodyDataEvents) SetCallId(v string) *GetMessagesResponseBodyDataEvents {
	s.CallId = &v
	return s
}

func (s *GetMessagesResponseBodyDataEvents) SetConversationId(v string) *GetMessagesResponseBodyDataEvents {
	s.ConversationId = &v
	return s
}

func (s *GetMessagesResponseBodyDataEvents) SetDescription(v string) *GetMessagesResponseBodyDataEvents {
	s.Description = &v
	return s
}

func (s *GetMessagesResponseBodyDataEvents) SetMessageId(v string) *GetMessagesResponseBodyDataEvents {
	s.MessageId = &v
	return s
}

func (s *GetMessagesResponseBodyDataEvents) SetRoundId(v string) *GetMessagesResponseBodyDataEvents {
	s.RoundId = &v
	return s
}

func (s *GetMessagesResponseBodyDataEvents) SetToolArguments(v map[string]interface{}) *GetMessagesResponseBodyDataEvents {
	s.ToolArguments = v
	return s
}

func (s *GetMessagesResponseBodyDataEvents) SetToolName(v string) *GetMessagesResponseBodyDataEvents {
	s.ToolName = &v
	return s
}

func (s *GetMessagesResponseBodyDataEvents) SetAnswer(v string) *GetMessagesResponseBodyDataEvents {
	s.Answer = &v
	return s
}

func (s *GetMessagesResponseBodyDataEvents) SetEvent(v string) *GetMessagesResponseBodyDataEvents {
	s.Event = &v
	return s
}

func (s *GetMessagesResponseBodyDataEvents) Validate() error {
	return dara.Validate(s)
}

type GetMessagesResponseBodyDataMessageFiles struct {
	// The ID of the message attachment record.
	//
	// example:
	//
	// ac6bff58-75b7-43b2-8149-7dcc1c57cf11
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The link used to preview the attachment.
	//
	// example:
	//
	// https://example.com/3493759g.png?x-oss-date=20260102T030405Z&x-oss-expires=723&x-oss-signature-version=OSS4********A256&x-oss-credential=PC******zb&x-oss-signature=
	PreviewUrl *string `json:"PreviewUrl,omitempty" xml:"PreviewUrl,omitempty"`
	// The attachment type. For example, image indicates an image.
	//
	// example:
	//
	// image
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The uploaded file ID.
	//
	// example:
	//
	// file-example
	UploadFileId *string `json:"UploadFileId,omitempty" xml:"UploadFileId,omitempty"`
}

func (s GetMessagesResponseBodyDataMessageFiles) String() string {
	return dara.Prettify(s)
}

func (s GetMessagesResponseBodyDataMessageFiles) GoString() string {
	return s.String()
}

func (s *GetMessagesResponseBodyDataMessageFiles) GetId() *string {
	return s.Id
}

func (s *GetMessagesResponseBodyDataMessageFiles) GetPreviewUrl() *string {
	return s.PreviewUrl
}

func (s *GetMessagesResponseBodyDataMessageFiles) GetType() *string {
	return s.Type
}

func (s *GetMessagesResponseBodyDataMessageFiles) GetUploadFileId() *string {
	return s.UploadFileId
}

func (s *GetMessagesResponseBodyDataMessageFiles) SetId(v string) *GetMessagesResponseBodyDataMessageFiles {
	s.Id = &v
	return s
}

func (s *GetMessagesResponseBodyDataMessageFiles) SetPreviewUrl(v string) *GetMessagesResponseBodyDataMessageFiles {
	s.PreviewUrl = &v
	return s
}

func (s *GetMessagesResponseBodyDataMessageFiles) SetType(v string) *GetMessagesResponseBodyDataMessageFiles {
	s.Type = &v
	return s
}

func (s *GetMessagesResponseBodyDataMessageFiles) SetUploadFileId(v string) *GetMessagesResponseBodyDataMessageFiles {
	s.UploadFileId = &v
	return s
}

func (s *GetMessagesResponseBodyDataMessageFiles) Validate() error {
	return dara.Validate(s)
}
