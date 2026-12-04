// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetChatSessionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetChatSessionRequest
	GetAppToken() *string
	SetLimit(v int32) *GetChatSessionRequest
	GetLimit() *int32
	SetOpsUserCode(v string) *GetChatSessionRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetChatSessionRequest
	GetOpsUserId() *string
	SetSessionId(v string) *GetChatSessionRequest
	GetSessionId() *string
	SetTenantId(v string) *GetChatSessionRequest
	GetTenantId() *string
}

type GetChatSessionRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is executed as the user specified by `opsUserId` or `opsUserCode`.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The maximum number of resources to return. If this parameter is not specified, the default value is 20, and the maximum value is 100. The actual number of returned resources may be less than the specified value, but never exceeds it.
	//
	// example:
	//
	// 10
	Limit *int32 `json:"limit,omitempty" xml:"limit,omitempty"`
	// The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as `source_uid`.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID, which is the WINNEXO platform user ID. This parameter is used only when the application credential is configured as `winnexo_uid`.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The session ID used for filtering. If specified, the API returns all active and expired status information associated with this session.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleSessionId
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The ID of the tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetChatSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetChatSessionRequest) GoString() string {
	return s.String()
}

func (s *GetChatSessionRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetChatSessionRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *GetChatSessionRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetChatSessionRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetChatSessionRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *GetChatSessionRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetChatSessionRequest) SetAppToken(v string) *GetChatSessionRequest {
	s.AppToken = &v
	return s
}

func (s *GetChatSessionRequest) SetLimit(v int32) *GetChatSessionRequest {
	s.Limit = &v
	return s
}

func (s *GetChatSessionRequest) SetOpsUserCode(v string) *GetChatSessionRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetChatSessionRequest) SetOpsUserId(v string) *GetChatSessionRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetChatSessionRequest) SetSessionId(v string) *GetChatSessionRequest {
	s.SessionId = &v
	return s
}

func (s *GetChatSessionRequest) SetTenantId(v string) *GetChatSessionRequest {
	s.TenantId = &v
	return s
}

func (s *GetChatSessionRequest) Validate() error {
	return dara.Validate(s)
}
