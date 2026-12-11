// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGraphsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListGraphsRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *ListGraphsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListGraphsRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ListGraphsRequest
	GetTenantId() *string
}

type ListGraphsRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the tenant.
	//
	// This parameter is required.
	//
	// example:
	//
	// 21577
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListGraphsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListGraphsRequest) GoString() string {
	return s.String()
}

func (s *ListGraphsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListGraphsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListGraphsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListGraphsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListGraphsRequest) SetAppToken(v string) *ListGraphsRequest {
	s.AppToken = &v
	return s
}

func (s *ListGraphsRequest) SetOpsUserCode(v string) *ListGraphsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListGraphsRequest) SetOpsUserId(v string) *ListGraphsRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListGraphsRequest) SetTenantId(v string) *ListGraphsRequest {
	s.TenantId = &v
	return s
}

func (s *ListGraphsRequest) Validate() error {
	return dara.Validate(s)
}
