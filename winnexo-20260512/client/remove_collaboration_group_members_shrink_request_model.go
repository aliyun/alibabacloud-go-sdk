// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveCollaborationGroupMembersShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *RemoveCollaborationGroupMembersShrinkRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *RemoveCollaborationGroupMembersShrinkRequest
	GetCollaborationGroupId() *string
	SetMemberUserIdsShrink(v string) *RemoveCollaborationGroupMembersShrinkRequest
	GetMemberUserIdsShrink() *string
	SetOpsUserCode(v string) *RemoveCollaborationGroupMembersShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RemoveCollaborationGroupMembersShrinkRequest
	GetOpsUserId() *string
	SetTenantId(v string) *RemoveCollaborationGroupMembersShrinkRequest
	GetTenantId() *string
}

type RemoveCollaborationGroupMembersShrinkRequest struct {
	// The platform application token issued by the console. When using an application proxy identity, specify the proxied user by using opsUserId or opsUserCode based on the application configuration.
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
	// The platform user IDs of the human members. You can specify 1 to 1,000 IDs per request.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["10101","10102"]
	MemberUserIdsShrink *string `json:"memberUserIds,omitempty" xml:"memberUserIds,omitempty"`
	// The user code of the proxied user within the tenant. This parameter is used only when the application is configured to use the external user code proxy.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The WinNexo platform user ID of the proxied user. This parameter is used only when the application is configured to use the platform user ID proxy.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the target tenant. The caller must have access permissions for the target tenant. If this parameter is omitted, a valid tenant is resolved based on existing identity rules.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RemoveCollaborationGroupMembersShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveCollaborationGroupMembersShrinkRequest) GoString() string {
	return s.String()
}

func (s *RemoveCollaborationGroupMembersShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RemoveCollaborationGroupMembersShrinkRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *RemoveCollaborationGroupMembersShrinkRequest) GetMemberUserIdsShrink() *string {
	return s.MemberUserIdsShrink
}

func (s *RemoveCollaborationGroupMembersShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RemoveCollaborationGroupMembersShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RemoveCollaborationGroupMembersShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RemoveCollaborationGroupMembersShrinkRequest) SetAppToken(v string) *RemoveCollaborationGroupMembersShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *RemoveCollaborationGroupMembersShrinkRequest) SetCollaborationGroupId(v string) *RemoveCollaborationGroupMembersShrinkRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *RemoveCollaborationGroupMembersShrinkRequest) SetMemberUserIdsShrink(v string) *RemoveCollaborationGroupMembersShrinkRequest {
	s.MemberUserIdsShrink = &v
	return s
}

func (s *RemoveCollaborationGroupMembersShrinkRequest) SetOpsUserCode(v string) *RemoveCollaborationGroupMembersShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RemoveCollaborationGroupMembersShrinkRequest) SetOpsUserId(v string) *RemoveCollaborationGroupMembersShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *RemoveCollaborationGroupMembersShrinkRequest) SetTenantId(v string) *RemoveCollaborationGroupMembersShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *RemoveCollaborationGroupMembersShrinkRequest) Validate() error {
	return dara.Validate(s)
}
