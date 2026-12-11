// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAliDingGroupMessagesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListAliDingGroupMessagesRequest
	GetAppToken() *string
	SetChatId(v string) *ListAliDingGroupMessagesRequest
	GetChatId() *string
	SetDirection(v string) *ListAliDingGroupMessagesRequest
	GetDirection() *string
	SetOpsUserCode(v string) *ListAliDingGroupMessagesRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListAliDingGroupMessagesRequest
	GetOpsUserId() *string
	SetPageSize(v int32) *ListAliDingGroupMessagesRequest
	GetPageSize() *int32
	SetTenantId(v string) *ListAliDingGroupMessagesRequest
	GetTenantId() *string
	SetTime(v string) *ListAliDingGroupMessagesRequest
	GetTime() *string
}

type ListAliDingGroupMessagesRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The conversation ID. This parameter is typically used for JSSDK.
	//
	// This parameter is required.
	//
	// example:
	//
	// cid-example
	ChatId *string `json:"chatId,omitempty" xml:"chatId,omitempty"`
	// The inbound or outbound direction. Valid values:
	//
	// - OutBound: Outbound.
	//
	// - InBound: Inbound.
	//
	// - Both: Both directions.
	//
	// example:
	//
	// newer
	Direction *string `json:"direction,omitempty" xml:"direction,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, explicitly pass this parameter by using `--tenant-id`.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The relationship information.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-09-08T09:00:00+08:00
	Time *string `json:"time,omitempty" xml:"time,omitempty"`
}

func (s ListAliDingGroupMessagesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAliDingGroupMessagesRequest) GoString() string {
	return s.String()
}

func (s *ListAliDingGroupMessagesRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListAliDingGroupMessagesRequest) GetChatId() *string {
	return s.ChatId
}

func (s *ListAliDingGroupMessagesRequest) GetDirection() *string {
	return s.Direction
}

func (s *ListAliDingGroupMessagesRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListAliDingGroupMessagesRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListAliDingGroupMessagesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAliDingGroupMessagesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListAliDingGroupMessagesRequest) GetTime() *string {
	return s.Time
}

func (s *ListAliDingGroupMessagesRequest) SetAppToken(v string) *ListAliDingGroupMessagesRequest {
	s.AppToken = &v
	return s
}

func (s *ListAliDingGroupMessagesRequest) SetChatId(v string) *ListAliDingGroupMessagesRequest {
	s.ChatId = &v
	return s
}

func (s *ListAliDingGroupMessagesRequest) SetDirection(v string) *ListAliDingGroupMessagesRequest {
	s.Direction = &v
	return s
}

func (s *ListAliDingGroupMessagesRequest) SetOpsUserCode(v string) *ListAliDingGroupMessagesRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListAliDingGroupMessagesRequest) SetOpsUserId(v string) *ListAliDingGroupMessagesRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListAliDingGroupMessagesRequest) SetPageSize(v int32) *ListAliDingGroupMessagesRequest {
	s.PageSize = &v
	return s
}

func (s *ListAliDingGroupMessagesRequest) SetTenantId(v string) *ListAliDingGroupMessagesRequest {
	s.TenantId = &v
	return s
}

func (s *ListAliDingGroupMessagesRequest) SetTime(v string) *ListAliDingGroupMessagesRequest {
	s.Time = &v
	return s
}

func (s *ListAliDingGroupMessagesRequest) Validate() error {
	return dara.Validate(s)
}
