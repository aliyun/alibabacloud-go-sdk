// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRolesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListRolesRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *ListRolesRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListRolesRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ListRolesRequest
	GetTenantId() *string
}

type ListRolesRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). You must specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). You must specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, explicitly pass this parameter by using --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListRolesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListRolesRequest) GoString() string {
	return s.String()
}

func (s *ListRolesRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListRolesRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListRolesRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListRolesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListRolesRequest) SetAppToken(v string) *ListRolesRequest {
	s.AppToken = &v
	return s
}

func (s *ListRolesRequest) SetOpsUserCode(v string) *ListRolesRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListRolesRequest) SetOpsUserId(v string) *ListRolesRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListRolesRequest) SetTenantId(v string) *ListRolesRequest {
	s.TenantId = &v
	return s
}

func (s *ListRolesRequest) Validate() error {
	return dara.Validate(s)
}
