// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetUserInfoRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *GetUserInfoRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetUserInfoRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetUserInfoRequest
	GetTenantId() *string
}

type GetUserInfoRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is executed as the user specified by opsUserId or opsUserCode.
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
	// The effective tenant ID.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetUserInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetUserInfoRequest) GoString() string {
	return s.String()
}

func (s *GetUserInfoRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetUserInfoRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetUserInfoRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetUserInfoRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetUserInfoRequest) SetAppToken(v string) *GetUserInfoRequest {
	s.AppToken = &v
	return s
}

func (s *GetUserInfoRequest) SetOpsUserCode(v string) *GetUserInfoRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetUserInfoRequest) SetOpsUserId(v string) *GetUserInfoRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetUserInfoRequest) SetTenantId(v string) *GetUserInfoRequest {
	s.TenantId = &v
	return s
}

func (s *GetUserInfoRequest) Validate() error {
	return dara.Validate(s)
}
