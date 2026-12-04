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
	// 应用代理用户调用时使用的应用令牌。使用签发给当前应用的令牌，并按应用配置提供对应的代理用户标识。示例已脱敏。
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// 已绑定 IM 群的 Winnexo 会话 ID，长度为 1–128 个字符，不含空白。
	//
	// This parameter is required.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// 将同一会话上一页返回的 nextCursor 原样传入，以读取更早一页。只传 cursor 时每页最多返回 50 个时间线条目。
	//
	// example:
	//
	// eyJ2IjoxLCJzZXEiOjEwMH0
	Cursor *string `json:"cursor,omitempty" xml:"cursor,omitempty"`
	// 每页时间线条目数，范围为 1–100。一组问答计为一个条目。只传 limit 时从最新一页开始读取。
	//
	// example:
	//
	// 50
	Limit *int64 `json:"limit,omitempty" xml:"limit,omitempty"`
	// 应用配置为来源用户标识时，填写该租户内被代理用户的唯一编码。与 opsUserId 二选一。
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// 应用配置为 Winnexo 用户 ID 时填写被代理用户的十进制 ID。与 opsUserCode 二选一。
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// 目标业务租户 ID。省略时由当前调用身份解析。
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
