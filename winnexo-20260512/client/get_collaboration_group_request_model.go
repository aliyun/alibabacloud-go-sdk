// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCollaborationGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetCollaborationGroupRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *GetCollaborationGroupRequest
	GetCollaborationGroupId() *string
	SetOpsUserCode(v string) *GetCollaborationGroupRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetCollaborationGroupRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetCollaborationGroupRequest
	GetTenantId() *string
}

type GetCollaborationGroupRequest struct {
	// The platform application token issued by the console. When using the application proxy identity, specify the proxied user through opsUserId or opsUserCode based on the application configuration.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the collaboration workspace, such as cg_123456.
	//
	// This parameter is required.
	//
	// example:
	//
	// cg_123456
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The user code of the proxied user within the tenant. This parameter is used only when the application is configured to proxy by external user code.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The WinNexo platform user ID of the proxied user. This parameter is used only when the application is configured to proxy by platform user ID.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the target tenant. The caller must have access permissions for the target tenant. If omitted, a valid tenant is resolved based on existing identity rules.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetCollaborationGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupRequest) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetCollaborationGroupRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *GetCollaborationGroupRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetCollaborationGroupRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetCollaborationGroupRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetCollaborationGroupRequest) SetAppToken(v string) *GetCollaborationGroupRequest {
	s.AppToken = &v
	return s
}

func (s *GetCollaborationGroupRequest) SetCollaborationGroupId(v string) *GetCollaborationGroupRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *GetCollaborationGroupRequest) SetOpsUserCode(v string) *GetCollaborationGroupRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetCollaborationGroupRequest) SetOpsUserId(v string) *GetCollaborationGroupRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetCollaborationGroupRequest) SetTenantId(v string) *GetCollaborationGroupRequest {
	s.TenantId = &v
	return s
}

func (s *GetCollaborationGroupRequest) Validate() error {
	return dara.Validate(s)
}
