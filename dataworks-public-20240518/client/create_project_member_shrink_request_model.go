// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateProjectMemberShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProjectId(v int64) *CreateProjectMemberShrinkRequest
	GetProjectId() *int64
	SetRoleCodesShrink(v string) *CreateProjectMemberShrinkRequest
	GetRoleCodesShrink() *string
	SetUserId(v string) *CreateProjectMemberShrinkRequest
	GetUserId() *string
}

type CreateProjectMemberShrinkRequest struct {
	// The ID of the DataWorks workspace. You can log on to the [DataWorks console](https://workbench.data.aliyun.com/console) and go to the Workspace Management page to obtain the ID. This parameter specifies the DataWorks workspace used to invoke the API.
	//
	// This parameter is required.
	//
	// example:
	//
	// 24054
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The list of workspace role codes to assign to the new member. Specify 1 to 10 items. You can obtain the codes from the PagingInfo.ProjectRoles[].Code parameter returned by the [ListProjectRoles](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListProjectRoles) operation.
	//
	// This parameter is required.
	RoleCodesShrink *string `json:"RoleCodes,omitempty" xml:"RoleCodes,omitempty"`
	// The ID of the DataWorks account to add to the workspace. The account must already be a member of the current DataWorks tenant. You can obtain the ID on the Tenant Members and Roles page in the Management Center.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123422344899
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s CreateProjectMemberShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateProjectMemberShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateProjectMemberShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateProjectMemberShrinkRequest) GetRoleCodesShrink() *string {
	return s.RoleCodesShrink
}

func (s *CreateProjectMemberShrinkRequest) GetUserId() *string {
	return s.UserId
}

func (s *CreateProjectMemberShrinkRequest) SetProjectId(v int64) *CreateProjectMemberShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateProjectMemberShrinkRequest) SetRoleCodesShrink(v string) *CreateProjectMemberShrinkRequest {
	s.RoleCodesShrink = &v
	return s
}

func (s *CreateProjectMemberShrinkRequest) SetUserId(v string) *CreateProjectMemberShrinkRequest {
	s.UserId = &v
	return s
}

func (s *CreateProjectMemberShrinkRequest) Validate() error {
	return dara.Validate(s)
}
