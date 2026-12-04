// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplaceKnowledgeBaseAdminsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest
	GetAppToken() *string
	SetDirectoryId(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest
	GetDirectoryId() *string
	SetOpsUserCode(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest
	GetTenantId() *string
	SetUserGroupIdsShrink(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest
	GetUserGroupIdsShrink() *string
	SetUserIdsShrink(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest
	GetUserIdsShrink() *string
}

type ReplaceKnowledgeBaseAdminsShrinkRequest struct {
	// token
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The folder ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// kb_001
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The code of the operator.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The ID of the operator.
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
	// The list of user groups.
	//
	// example:
	//
	// ["group-1"]
	UserGroupIdsShrink *string `json:"userGroupIds,omitempty" xml:"userGroupIds,omitempty"`
	// The list of users.
	//
	// example:
	//
	// [10001]
	UserIdsShrink *string `json:"userIds,omitempty" xml:"userIds,omitempty"`
}

func (s ReplaceKnowledgeBaseAdminsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ReplaceKnowledgeBaseAdminsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) GetUserGroupIdsShrink() *string {
	return s.UserGroupIdsShrink
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) GetUserIdsShrink() *string {
	return s.UserIdsShrink
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) SetAppToken(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) SetDirectoryId(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest {
	s.DirectoryId = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) SetOpsUserCode(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) SetOpsUserId(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) SetTenantId(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) SetUserGroupIdsShrink(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest {
	s.UserGroupIdsShrink = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) SetUserIdsShrink(v string) *ReplaceKnowledgeBaseAdminsShrinkRequest {
	s.UserIdsShrink = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
