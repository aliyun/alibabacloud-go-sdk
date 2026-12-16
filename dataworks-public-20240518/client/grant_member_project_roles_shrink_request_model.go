// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGrantMemberProjectRolesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProjectId(v int64) *GrantMemberProjectRolesShrinkRequest
	GetProjectId() *int64
	SetRoleCodesShrink(v string) *GrantMemberProjectRolesShrinkRequest
	GetRoleCodesShrink() *string
	SetUserId(v string) *GrantMemberProjectRolesShrinkRequest
	GetUserId() *string
}

type GrantMemberProjectRolesShrinkRequest struct {
	// The ID of the DataWorks workspace. You can log on to the [DataWorks console](https://workbench.data.aliyun.com/console) and go to the Workspace Configuration page to obtain the workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 105149
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The codes of the new workspace roles to be granted. You can specify 1 to 10 role codes. You can obtain the codes from the `PagingInfo.ProjectRoles[].Code` parameter returned by the [ListProjectRoles](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListProjectRoles) operation.
	//
	// This parameter is required.
	RoleCodesShrink *string `json:"RoleCodes,omitempty" xml:"RoleCodes,omitempty"`
	// The account ID of the existing workspace member to whom you want to grant the roles. You can obtain the ID from the `PagingInfo.ProjectMembers[].UserId` parameter returned by the [ListProjectMembers](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListProjectMembers) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123422344899
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s GrantMemberProjectRolesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GrantMemberProjectRolesShrinkRequest) GoString() string {
	return s.String()
}

func (s *GrantMemberProjectRolesShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GrantMemberProjectRolesShrinkRequest) GetRoleCodesShrink() *string {
	return s.RoleCodesShrink
}

func (s *GrantMemberProjectRolesShrinkRequest) GetUserId() *string {
	return s.UserId
}

func (s *GrantMemberProjectRolesShrinkRequest) SetProjectId(v int64) *GrantMemberProjectRolesShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *GrantMemberProjectRolesShrinkRequest) SetRoleCodesShrink(v string) *GrantMemberProjectRolesShrinkRequest {
	s.RoleCodesShrink = &v
	return s
}

func (s *GrantMemberProjectRolesShrinkRequest) SetUserId(v string) *GrantMemberProjectRolesShrinkRequest {
	s.UserId = &v
	return s
}

func (s *GrantMemberProjectRolesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
