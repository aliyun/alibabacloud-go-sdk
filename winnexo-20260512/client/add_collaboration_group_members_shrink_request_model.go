// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddCollaborationGroupMembersShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *AddCollaborationGroupMembersShrinkRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *AddCollaborationGroupMembersShrinkRequest
	GetCollaborationGroupId() *string
	SetMemberUserIdsShrink(v string) *AddCollaborationGroupMembersShrinkRequest
	GetMemberUserIdsShrink() *string
	SetOpsUserCode(v string) *AddCollaborationGroupMembersShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *AddCollaborationGroupMembersShrinkRequest
	GetOpsUserId() *string
	SetTenantId(v string) *AddCollaborationGroupMembersShrinkRequest
	GetTenantId() *string
}

type AddCollaborationGroupMembersShrinkRequest struct {
	// The platform application token issued by the console. When using the application proxy identity, specify the proxied user by using opsUserId or opsUserCode based on the application configuration.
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
	// The platform user IDs of real members. You can specify 1 to 1,000 IDs in a single request.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["10101","10102"]
	MemberUserIdsShrink *string `json:"memberUserIds,omitempty" xml:"memberUserIds,omitempty"`
	// The user code of the proxied user in the tenant. This parameter is used only when the application is configured to proxy by external user code.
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
	// The ID of the target tenant. The caller must have access permissions for the target tenant. If this parameter is omitted, the valid tenant is resolved based on the existing identity rules.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s AddCollaborationGroupMembersShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s AddCollaborationGroupMembersShrinkRequest) GoString() string {
	return s.String()
}

func (s *AddCollaborationGroupMembersShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *AddCollaborationGroupMembersShrinkRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *AddCollaborationGroupMembersShrinkRequest) GetMemberUserIdsShrink() *string {
	return s.MemberUserIdsShrink
}

func (s *AddCollaborationGroupMembersShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *AddCollaborationGroupMembersShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *AddCollaborationGroupMembersShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *AddCollaborationGroupMembersShrinkRequest) SetAppToken(v string) *AddCollaborationGroupMembersShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *AddCollaborationGroupMembersShrinkRequest) SetCollaborationGroupId(v string) *AddCollaborationGroupMembersShrinkRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *AddCollaborationGroupMembersShrinkRequest) SetMemberUserIdsShrink(v string) *AddCollaborationGroupMembersShrinkRequest {
	s.MemberUserIdsShrink = &v
	return s
}

func (s *AddCollaborationGroupMembersShrinkRequest) SetOpsUserCode(v string) *AddCollaborationGroupMembersShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *AddCollaborationGroupMembersShrinkRequest) SetOpsUserId(v string) *AddCollaborationGroupMembersShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *AddCollaborationGroupMembersShrinkRequest) SetTenantId(v string) *AddCollaborationGroupMembersShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *AddCollaborationGroupMembersShrinkRequest) Validate() error {
	return dara.Validate(s)
}
