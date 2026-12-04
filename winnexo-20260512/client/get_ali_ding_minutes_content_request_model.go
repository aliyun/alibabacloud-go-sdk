// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAliDingMinutesContentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetAliDingMinutesContentRequest
	GetAppToken() *string
	SetMinutesId(v string) *GetAliDingMinutesContentRequest
	GetMinutesId() *string
	SetOpsUserCode(v string) *GetAliDingMinutesContentRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetAliDingMinutesContentRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetAliDingMinutesContentRequest
	GetTenantId() *string
}

type GetAliDingMinutesContentRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The DingTalk meeting minutes ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 76327569643231383535353939365f3436383537393431335f32
	MinutesId *string `json:"minutesId,omitempty" xml:"minutesId,omitempty"`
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
	// The ID of the tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetAliDingMinutesContentRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAliDingMinutesContentRequest) GoString() string {
	return s.String()
}

func (s *GetAliDingMinutesContentRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetAliDingMinutesContentRequest) GetMinutesId() *string {
	return s.MinutesId
}

func (s *GetAliDingMinutesContentRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetAliDingMinutesContentRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetAliDingMinutesContentRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetAliDingMinutesContentRequest) SetAppToken(v string) *GetAliDingMinutesContentRequest {
	s.AppToken = &v
	return s
}

func (s *GetAliDingMinutesContentRequest) SetMinutesId(v string) *GetAliDingMinutesContentRequest {
	s.MinutesId = &v
	return s
}

func (s *GetAliDingMinutesContentRequest) SetOpsUserCode(v string) *GetAliDingMinutesContentRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetAliDingMinutesContentRequest) SetOpsUserId(v string) *GetAliDingMinutesContentRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetAliDingMinutesContentRequest) SetTenantId(v string) *GetAliDingMinutesContentRequest {
	s.TenantId = &v
	return s
}

func (s *GetAliDingMinutesContentRequest) Validate() error {
	return dara.Validate(s)
}
