// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplaceKnowledgeBaseAdminsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ReplaceKnowledgeBaseAdminsRequest
	GetAppToken() *string
	SetDirectoryId(v string) *ReplaceKnowledgeBaseAdminsRequest
	GetDirectoryId() *string
	SetOpsUserCode(v string) *ReplaceKnowledgeBaseAdminsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ReplaceKnowledgeBaseAdminsRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ReplaceKnowledgeBaseAdminsRequest
	GetTenantId() *string
	SetUserGroupIds(v []*string) *ReplaceKnowledgeBaseAdminsRequest
	GetUserGroupIds() []*string
	SetUserIds(v []*int64) *ReplaceKnowledgeBaseAdminsRequest
	GetUserIds() []*int64
}

type ReplaceKnowledgeBaseAdminsRequest struct {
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
	UserGroupIds []*string `json:"userGroupIds,omitempty" xml:"userGroupIds,omitempty" type:"Repeated"`
	// The list of users.
	//
	// example:
	//
	// [10001]
	UserIds []*int64 `json:"userIds,omitempty" xml:"userIds,omitempty" type:"Repeated"`
}

func (s ReplaceKnowledgeBaseAdminsRequest) String() string {
	return dara.Prettify(s)
}

func (s ReplaceKnowledgeBaseAdminsRequest) GoString() string {
	return s.String()
}

func (s *ReplaceKnowledgeBaseAdminsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ReplaceKnowledgeBaseAdminsRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *ReplaceKnowledgeBaseAdminsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ReplaceKnowledgeBaseAdminsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ReplaceKnowledgeBaseAdminsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ReplaceKnowledgeBaseAdminsRequest) GetUserGroupIds() []*string {
	return s.UserGroupIds
}

func (s *ReplaceKnowledgeBaseAdminsRequest) GetUserIds() []*int64 {
	return s.UserIds
}

func (s *ReplaceKnowledgeBaseAdminsRequest) SetAppToken(v string) *ReplaceKnowledgeBaseAdminsRequest {
	s.AppToken = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsRequest) SetDirectoryId(v string) *ReplaceKnowledgeBaseAdminsRequest {
	s.DirectoryId = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsRequest) SetOpsUserCode(v string) *ReplaceKnowledgeBaseAdminsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsRequest) SetOpsUserId(v string) *ReplaceKnowledgeBaseAdminsRequest {
	s.OpsUserId = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsRequest) SetTenantId(v string) *ReplaceKnowledgeBaseAdminsRequest {
	s.TenantId = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsRequest) SetUserGroupIds(v []*string) *ReplaceKnowledgeBaseAdminsRequest {
	s.UserGroupIds = v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsRequest) SetUserIds(v []*int64) *ReplaceKnowledgeBaseAdminsRequest {
	s.UserIds = v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsRequest) Validate() error {
	return dara.Validate(s)
}
