// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListConversationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListConversationsResponseBodyData) *ListConversationsResponseBody
	GetData() *ListConversationsResponseBodyData
	SetErrorCode(v string) *ListConversationsResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListConversationsResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListConversationsResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListConversationsResponseBody
	GetRequestId() *string
}

type ListConversationsResponseBody struct {
	// The session list and pagination information.
	Data *ListConversationsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code. This field is not returned if the call is successful. If the call fails, a specific error code is returned to help identify the cause of the error.
	//
	// example:
	//
	// InvalidParameter
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This field is not returned if the call is successful. If the call fails, a human-readable error description is returned.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The business status code. This field is not returned if the call is successful. If the call fails, the corresponding HTTP error code is returned, such as 400, 403, 404, or 500.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID, which uniquely identifies the request. You can use this ID for troubleshooting and log correlation.
	//
	// example:
	//
	// A3F5B7C9-1D2E-4F6A-8B9C-0D1E2F3A4B5C
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListConversationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListConversationsResponseBody) GoString() string {
	return s.String()
}

func (s *ListConversationsResponseBody) GetData() *ListConversationsResponseBodyData {
	return s.Data
}

func (s *ListConversationsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListConversationsResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListConversationsResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListConversationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListConversationsResponseBody) SetData(v *ListConversationsResponseBodyData) *ListConversationsResponseBody {
	s.Data = v
	return s
}

func (s *ListConversationsResponseBody) SetErrorCode(v string) *ListConversationsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListConversationsResponseBody) SetErrorMsg(v string) *ListConversationsResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListConversationsResponseBody) SetHttpCode(v int32) *ListConversationsResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListConversationsResponseBody) SetRequestId(v string) *ListConversationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListConversationsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListConversationsResponseBodyData struct {
	// The list of sessions.
	Conversations []*ListConversationsResponseBodyDataConversations `json:"conversations,omitempty" xml:"conversations,omitempty" type:"Repeated"`
	// The maximum number of entries returned in the current request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. An empty string indicates that no more data is available.
	//
	// example:
	//
	// eyJvZmZzZXQiOjIwfQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListConversationsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListConversationsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListConversationsResponseBodyData) GetConversations() []*ListConversationsResponseBodyDataConversations {
	return s.Conversations
}

func (s *ListConversationsResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListConversationsResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListConversationsResponseBodyData) SetConversations(v []*ListConversationsResponseBodyDataConversations) *ListConversationsResponseBodyData {
	s.Conversations = v
	return s
}

func (s *ListConversationsResponseBodyData) SetMaxResults(v int32) *ListConversationsResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListConversationsResponseBodyData) SetNextToken(v string) *ListConversationsResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListConversationsResponseBodyData) Validate() error {
	if s.Conversations != nil {
		for _, item := range s.Conversations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListConversationsResponseBodyDataConversations struct {
	// The agent type to which the session belongs. Valid values: MaxAgent (MaxCompute intelligent assistant) and DataAgent (data analytics agent).
	//
	// example:
	//
	// DataAgent
	AgentType *string `json:"agentType,omitempty" xml:"agentType,omitempty"`
	// The session ID. You can use this ID to query message history and artifacts, or to initiate a conversation.
	//
	// example:
	//
	// 123456789012****#cn-shanghai#1ee04bea-0488-46b6-b85b-827e3cd37e55
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// The time when the session was created. The time is displayed in UTC and follows the RFC 3339 format, such as 2026-08-27T08:53:38.000Z.
	//
	// example:
	//
	// 2026-08-27T08:53:38.000Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The preview text of the most recent message.
	//
	// example:
	//
	// The sales trend analysis for the last 30 days is complete
	LastMessagePreview *string `json:"lastMessagePreview,omitempty" xml:"lastMessagePreview,omitempty"`
	// The total number of messages in the session.
	//
	// example:
	//
	// 6
	MessageCount *int32 `json:"messageCount,omitempty" xml:"messageCount,omitempty"`
	// The session metadata.
	Metadata *ListConversationsResponseBodyDataConversationsMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Struct"`
	// The session status. Valid values: active (active) and archived (archived).
	//
	// example:
	//
	// active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The session title.
	//
	// example:
	//
	// Sales trend analysis for the last 30 days
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The time when the session was last updated. The time is displayed in UTC and follows the RFC 3339 format, such as 2026-08-27T08:53:38.000Z.
	//
	// example:
	//
	// 2026-08-27T08:53:38.000Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s ListConversationsResponseBodyDataConversations) String() string {
	return dara.Prettify(s)
}

func (s ListConversationsResponseBodyDataConversations) GoString() string {
	return s.String()
}

func (s *ListConversationsResponseBodyDataConversations) GetAgentType() *string {
	return s.AgentType
}

func (s *ListConversationsResponseBodyDataConversations) GetConversationId() *string {
	return s.ConversationId
}

func (s *ListConversationsResponseBodyDataConversations) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListConversationsResponseBodyDataConversations) GetLastMessagePreview() *string {
	return s.LastMessagePreview
}

func (s *ListConversationsResponseBodyDataConversations) GetMessageCount() *int32 {
	return s.MessageCount
}

func (s *ListConversationsResponseBodyDataConversations) GetMetadata() *ListConversationsResponseBodyDataConversationsMetadata {
	return s.Metadata
}

func (s *ListConversationsResponseBodyDataConversations) GetStatus() *string {
	return s.Status
}

func (s *ListConversationsResponseBodyDataConversations) GetTitle() *string {
	return s.Title
}

func (s *ListConversationsResponseBodyDataConversations) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListConversationsResponseBodyDataConversations) SetAgentType(v string) *ListConversationsResponseBodyDataConversations {
	s.AgentType = &v
	return s
}

func (s *ListConversationsResponseBodyDataConversations) SetConversationId(v string) *ListConversationsResponseBodyDataConversations {
	s.ConversationId = &v
	return s
}

func (s *ListConversationsResponseBodyDataConversations) SetCreatedAt(v string) *ListConversationsResponseBodyDataConversations {
	s.CreatedAt = &v
	return s
}

func (s *ListConversationsResponseBodyDataConversations) SetLastMessagePreview(v string) *ListConversationsResponseBodyDataConversations {
	s.LastMessagePreview = &v
	return s
}

func (s *ListConversationsResponseBodyDataConversations) SetMessageCount(v int32) *ListConversationsResponseBodyDataConversations {
	s.MessageCount = &v
	return s
}

func (s *ListConversationsResponseBodyDataConversations) SetMetadata(v *ListConversationsResponseBodyDataConversationsMetadata) *ListConversationsResponseBodyDataConversations {
	s.Metadata = v
	return s
}

func (s *ListConversationsResponseBodyDataConversations) SetStatus(v string) *ListConversationsResponseBodyDataConversations {
	s.Status = &v
	return s
}

func (s *ListConversationsResponseBodyDataConversations) SetTitle(v string) *ListConversationsResponseBodyDataConversations {
	s.Title = &v
	return s
}

func (s *ListConversationsResponseBodyDataConversations) SetUpdatedAt(v string) *ListConversationsResponseBodyDataConversations {
	s.UpdatedAt = &v
	return s
}

func (s *ListConversationsResponseBodyDataConversations) Validate() error {
	if s.Metadata != nil {
		if err := s.Metadata.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListConversationsResponseBodyDataConversationsMetadata struct {
	// The name of the MaxCompute project associated with the session.
	//
	// example:
	//
	// odps_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
}

func (s ListConversationsResponseBodyDataConversationsMetadata) String() string {
	return dara.Prettify(s)
}

func (s ListConversationsResponseBodyDataConversationsMetadata) GoString() string {
	return s.String()
}

func (s *ListConversationsResponseBodyDataConversationsMetadata) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListConversationsResponseBodyDataConversationsMetadata) SetProjectName(v string) *ListConversationsResponseBodyDataConversationsMetadata {
	s.ProjectName = &v
	return s
}

func (s *ListConversationsResponseBodyDataConversationsMetadata) Validate() error {
	return dara.Validate(s)
}
