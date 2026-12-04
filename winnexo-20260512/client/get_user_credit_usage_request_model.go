// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserCreditUsageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetUserCreditUsageRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *GetUserCreditUsageRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetUserCreditUsageRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetUserCreditUsageRequest
	GetTenantId() *string
}

type GetUserCreditUsageRequest struct {
	// The platform application token issued by the console. If specified, the request is executed as the user identified by opsUserId or opsUserCode.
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
	// The ID of the tenant to which the task belongs.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetUserCreditUsageRequest) String() string {
	return dara.Prettify(s)
}

func (s GetUserCreditUsageRequest) GoString() string {
	return s.String()
}

func (s *GetUserCreditUsageRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetUserCreditUsageRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetUserCreditUsageRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetUserCreditUsageRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetUserCreditUsageRequest) SetAppToken(v string) *GetUserCreditUsageRequest {
	s.AppToken = &v
	return s
}

func (s *GetUserCreditUsageRequest) SetOpsUserCode(v string) *GetUserCreditUsageRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetUserCreditUsageRequest) SetOpsUserId(v string) *GetUserCreditUsageRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetUserCreditUsageRequest) SetTenantId(v string) *GetUserCreditUsageRequest {
	s.TenantId = &v
	return s
}

func (s *GetUserCreditUsageRequest) Validate() error {
	return dara.Validate(s)
}
