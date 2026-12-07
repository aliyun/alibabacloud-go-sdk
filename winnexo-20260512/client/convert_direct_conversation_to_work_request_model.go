// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConvertDirectConversationToWorkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ConvertDirectConversationToWorkRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *ConvertDirectConversationToWorkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ConvertDirectConversationToWorkRequest
	GetOpsUserId() *string
	SetSessionId(v string) *ConvertDirectConversationToWorkRequest
	GetSessionId() *string
	SetTenantId(v string) *ConvertDirectConversationToWorkRequest
	GetTenantId() *string
}

type ConvertDirectConversationToWorkRequest struct {
	// The platform application token issued by the console. If provided, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The source direct session ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleSourceSessionId
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ConvertDirectConversationToWorkRequest) String() string {
	return dara.Prettify(s)
}

func (s ConvertDirectConversationToWorkRequest) GoString() string {
	return s.String()
}

func (s *ConvertDirectConversationToWorkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ConvertDirectConversationToWorkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ConvertDirectConversationToWorkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ConvertDirectConversationToWorkRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *ConvertDirectConversationToWorkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ConvertDirectConversationToWorkRequest) SetAppToken(v string) *ConvertDirectConversationToWorkRequest {
	s.AppToken = &v
	return s
}

func (s *ConvertDirectConversationToWorkRequest) SetOpsUserCode(v string) *ConvertDirectConversationToWorkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ConvertDirectConversationToWorkRequest) SetOpsUserId(v string) *ConvertDirectConversationToWorkRequest {
	s.OpsUserId = &v
	return s
}

func (s *ConvertDirectConversationToWorkRequest) SetSessionId(v string) *ConvertDirectConversationToWorkRequest {
	s.SessionId = &v
	return s
}

func (s *ConvertDirectConversationToWorkRequest) SetTenantId(v string) *ConvertDirectConversationToWorkRequest {
	s.TenantId = &v
	return s
}

func (s *ConvertDirectConversationToWorkRequest) Validate() error {
	return dara.Validate(s)
}
