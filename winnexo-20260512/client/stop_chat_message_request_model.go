// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopChatMessageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *StopChatMessageRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *StopChatMessageRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *StopChatMessageRequest
	GetOpsUserId() *string
	SetSessionId(v string) *StopChatMessageRequest
	GetSessionId() *string
	SetTenantId(v string) *StopChatMessageRequest
	GetTenantId() *string
}

type StopChatMessageRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID, which is the WINNEXO platform user ID. This parameter is used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The session ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleSessionId
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The ID of the effective tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s StopChatMessageRequest) String() string {
	return dara.Prettify(s)
}

func (s StopChatMessageRequest) GoString() string {
	return s.String()
}

func (s *StopChatMessageRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *StopChatMessageRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *StopChatMessageRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *StopChatMessageRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *StopChatMessageRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *StopChatMessageRequest) SetAppToken(v string) *StopChatMessageRequest {
	s.AppToken = &v
	return s
}

func (s *StopChatMessageRequest) SetOpsUserCode(v string) *StopChatMessageRequest {
	s.OpsUserCode = &v
	return s
}

func (s *StopChatMessageRequest) SetOpsUserId(v string) *StopChatMessageRequest {
	s.OpsUserId = &v
	return s
}

func (s *StopChatMessageRequest) SetSessionId(v string) *StopChatMessageRequest {
	s.SessionId = &v
	return s
}

func (s *StopChatMessageRequest) SetTenantId(v string) *StopChatMessageRequest {
	s.TenantId = &v
	return s
}

func (s *StopChatMessageRequest) Validate() error {
	return dara.Validate(s)
}
