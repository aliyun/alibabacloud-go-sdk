// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListImGroupConversationMessagesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListImGroupConversationMessagesRequest
	GetAppToken() *string
	SetConversationId(v string) *ListImGroupConversationMessagesRequest
	GetConversationId() *string
	SetCursor(v string) *ListImGroupConversationMessagesRequest
	GetCursor() *string
	SetLimit(v int64) *ListImGroupConversationMessagesRequest
	GetLimit() *int64
	SetOpsUserCode(v string) *ListImGroupConversationMessagesRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListImGroupConversationMessagesRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ListImGroupConversationMessagesRequest
	GetTenantId() *string
}

type ListImGroupConversationMessagesRequest struct {
	// The application token used when the application calls on behalf of a user. Use the token issued to the current application and provide the corresponding proxy user identifier based on the application configuration. The example is desensitized.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the Winnexo conversation bound to the IM group. The value is 1 to 128 characters in length and cannot contain whitespace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// The cursor returned in the nextCursor field from the previous page of the same conversation. Pass this value as is to read the older page. If only cursor is specified, a maximum of 50 timeline entries are returned per page.
	//
	// example:
	//
	// eyJ2IjoxLCJzZXEiOjEwMH0
	Cursor *string `json:"cursor,omitempty" xml:"cursor,omitempty"`
	// The number of timeline entries per page. Valid values: 1 to 100. A question-and-answer pair counts as one entry. If only limit is specified, reading starts from the latest page.
	//
	// example:
	//
	// 50
	Limit *int64 `json:"limit,omitempty" xml:"limit,omitempty"`
	// The unique code of the proxied user within the tenant. Required when the application is configured to use source user identifiers. Mutually exclusive with opsUserId.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The decimal ID of the proxied user. Required when the application is configured to use Winnexo user IDs. Mutually exclusive with opsUserCode.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the target business tenant. If omitted, it is resolved from the current caller identity.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListImGroupConversationMessagesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListImGroupConversationMessagesRequest) GoString() string {
	return s.String()
}

func (s *ListImGroupConversationMessagesRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListImGroupConversationMessagesRequest) GetConversationId() *string {
	return s.ConversationId
}

func (s *ListImGroupConversationMessagesRequest) GetCursor() *string {
	return s.Cursor
}

func (s *ListImGroupConversationMessagesRequest) GetLimit() *int64 {
	return s.Limit
}

func (s *ListImGroupConversationMessagesRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListImGroupConversationMessagesRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListImGroupConversationMessagesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListImGroupConversationMessagesRequest) SetAppToken(v string) *ListImGroupConversationMessagesRequest {
	s.AppToken = &v
	return s
}

func (s *ListImGroupConversationMessagesRequest) SetConversationId(v string) *ListImGroupConversationMessagesRequest {
	s.ConversationId = &v
	return s
}

func (s *ListImGroupConversationMessagesRequest) SetCursor(v string) *ListImGroupConversationMessagesRequest {
	s.Cursor = &v
	return s
}

func (s *ListImGroupConversationMessagesRequest) SetLimit(v int64) *ListImGroupConversationMessagesRequest {
	s.Limit = &v
	return s
}

func (s *ListImGroupConversationMessagesRequest) SetOpsUserCode(v string) *ListImGroupConversationMessagesRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListImGroupConversationMessagesRequest) SetOpsUserId(v string) *ListImGroupConversationMessagesRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListImGroupConversationMessagesRequest) SetTenantId(v string) *ListImGroupConversationMessagesRequest {
	s.TenantId = &v
	return s
}

func (s *ListImGroupConversationMessagesRequest) Validate() error {
	return dara.Validate(s)
}
