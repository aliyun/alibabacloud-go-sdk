// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetUserRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *GetUserRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetUserRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetUserRequest
	GetTenantId() *string
	SetWnAccountId(v string) *GetUserRequest
	GetWnAccountId() *string
	SetWnUserId(v string) *GetUserRequest
	GetWnUserId() *string
}

type GetUserRequest struct {
	// The platform application token issued by the console. If you specify this parameter, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the tenant to which the task belongs.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The WINNEXO logon account. This is a unique identifier and cannot be empty.
	//
	// example:
	//
	// exampleAccountId
	WnAccountId *string `json:"wnAccountId,omitempty" xml:"wnAccountId,omitempty"`
	// The WINNEXO platform user ID. Specify either this parameter or accountId.
	//
	// example:
	//
	// 1
	WnUserId *string `json:"wnUserId,omitempty" xml:"wnUserId,omitempty"`
}

func (s GetUserRequest) String() string {
	return dara.Prettify(s)
}

func (s GetUserRequest) GoString() string {
	return s.String()
}

func (s *GetUserRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetUserRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetUserRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetUserRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetUserRequest) GetWnAccountId() *string {
	return s.WnAccountId
}

func (s *GetUserRequest) GetWnUserId() *string {
	return s.WnUserId
}

func (s *GetUserRequest) SetAppToken(v string) *GetUserRequest {
	s.AppToken = &v
	return s
}

func (s *GetUserRequest) SetOpsUserCode(v string) *GetUserRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetUserRequest) SetOpsUserId(v string) *GetUserRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetUserRequest) SetTenantId(v string) *GetUserRequest {
	s.TenantId = &v
	return s
}

func (s *GetUserRequest) SetWnAccountId(v string) *GetUserRequest {
	s.WnAccountId = &v
	return s
}

func (s *GetUserRequest) SetWnUserId(v string) *GetUserRequest {
	s.WnUserId = &v
	return s
}

func (s *GetUserRequest) Validate() error {
	return dara.Validate(s)
}
