// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCollaborationGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *UpdateCollaborationGroupRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *UpdateCollaborationGroupRequest
	GetCollaborationGroupId() *string
	SetExpectedVersion(v int64) *UpdateCollaborationGroupRequest
	GetExpectedVersion() *int64
	SetGoal(v string) *UpdateCollaborationGroupRequest
	GetGoal() *string
	SetName(v string) *UpdateCollaborationGroupRequest
	GetName() *string
	SetOpsUserCode(v string) *UpdateCollaborationGroupRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *UpdateCollaborationGroupRequest
	GetOpsUserId() *string
	SetTenantId(v string) *UpdateCollaborationGroupRequest
	GetTenantId() *string
}

type UpdateCollaborationGroupRequest struct {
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
	// The workspace version in the management summary.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ExpectedVersion *int64 `json:"expectedVersion,omitempty" xml:"expectedVersion,omitempty"`
	// The new workspace goal. Pass an empty string to clear it. If omitted, the current value is retained.
	//
	// example:
	//
	// Follow up on key opportunities weekly
	Goal *string `json:"goal,omitempty" xml:"goal,omitempty"`
	// The new workspace name. If omitted, the current value is retained.
	//
	// example:
	//
	// Sales collaboration workspace
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The user code of the proxied user within the tenant. Used only when the application is configured for external user code proxy.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The WinNexo platform user ID of the proxied user. Used only when the application is configured for platform user ID proxy.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the target tenant. The caller must have access permissions for the target tenant. If omitted, the valid tenant is resolved based on existing identity rules.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s UpdateCollaborationGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCollaborationGroupRequest) GoString() string {
	return s.String()
}

func (s *UpdateCollaborationGroupRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *UpdateCollaborationGroupRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *UpdateCollaborationGroupRequest) GetExpectedVersion() *int64 {
	return s.ExpectedVersion
}

func (s *UpdateCollaborationGroupRequest) GetGoal() *string {
	return s.Goal
}

func (s *UpdateCollaborationGroupRequest) GetName() *string {
	return s.Name
}

func (s *UpdateCollaborationGroupRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *UpdateCollaborationGroupRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *UpdateCollaborationGroupRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateCollaborationGroupRequest) SetAppToken(v string) *UpdateCollaborationGroupRequest {
	s.AppToken = &v
	return s
}

func (s *UpdateCollaborationGroupRequest) SetCollaborationGroupId(v string) *UpdateCollaborationGroupRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *UpdateCollaborationGroupRequest) SetExpectedVersion(v int64) *UpdateCollaborationGroupRequest {
	s.ExpectedVersion = &v
	return s
}

func (s *UpdateCollaborationGroupRequest) SetGoal(v string) *UpdateCollaborationGroupRequest {
	s.Goal = &v
	return s
}

func (s *UpdateCollaborationGroupRequest) SetName(v string) *UpdateCollaborationGroupRequest {
	s.Name = &v
	return s
}

func (s *UpdateCollaborationGroupRequest) SetOpsUserCode(v string) *UpdateCollaborationGroupRequest {
	s.OpsUserCode = &v
	return s
}

func (s *UpdateCollaborationGroupRequest) SetOpsUserId(v string) *UpdateCollaborationGroupRequest {
	s.OpsUserId = &v
	return s
}

func (s *UpdateCollaborationGroupRequest) SetTenantId(v string) *UpdateCollaborationGroupRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateCollaborationGroupRequest) Validate() error {
	return dara.Validate(s)
}
