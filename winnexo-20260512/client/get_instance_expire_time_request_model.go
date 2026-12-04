// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInstanceExpireTimeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetInstanceExpireTimeRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *GetInstanceExpireTimeRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetInstanceExpireTimeRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetInstanceExpireTimeRequest
	GetTenantId() *string
}

type GetInstanceExpireTimeRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the request is executed as the user specified by opsUserId or opsUserCode.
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

func (s GetInstanceExpireTimeRequest) String() string {
	return dara.Prettify(s)
}

func (s GetInstanceExpireTimeRequest) GoString() string {
	return s.String()
}

func (s *GetInstanceExpireTimeRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetInstanceExpireTimeRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetInstanceExpireTimeRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetInstanceExpireTimeRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetInstanceExpireTimeRequest) SetAppToken(v string) *GetInstanceExpireTimeRequest {
	s.AppToken = &v
	return s
}

func (s *GetInstanceExpireTimeRequest) SetOpsUserCode(v string) *GetInstanceExpireTimeRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetInstanceExpireTimeRequest) SetOpsUserId(v string) *GetInstanceExpireTimeRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetInstanceExpireTimeRequest) SetTenantId(v string) *GetInstanceExpireTimeRequest {
	s.TenantId = &v
	return s
}

func (s *GetInstanceExpireTimeRequest) Validate() error {
	return dara.Validate(s)
}
