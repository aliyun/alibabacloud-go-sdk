// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGrantMemberProjectRolesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProjectId(v int64) *GrantMemberProjectRolesRequest
	GetProjectId() *int64
	SetRoleCodes(v []*string) *GrantMemberProjectRolesRequest
	GetRoleCodes() []*string
	SetUserId(v string) *GrantMemberProjectRolesRequest
	GetUserId() *string
}

type GrantMemberProjectRolesRequest struct {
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
	RoleCodes []*string `json:"RoleCodes,omitempty" xml:"RoleCodes,omitempty" type:"Repeated"`
	// The account ID of the existing workspace member to whom you want to grant the roles. You can obtain the ID from the `PagingInfo.ProjectMembers[].UserId` parameter returned by the [ListProjectMembers](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListProjectMembers) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123422344899
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s GrantMemberProjectRolesRequest) String() string {
	return dara.Prettify(s)
}

func (s GrantMemberProjectRolesRequest) GoString() string {
	return s.String()
}

func (s *GrantMemberProjectRolesRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GrantMemberProjectRolesRequest) GetRoleCodes() []*string {
	return s.RoleCodes
}

func (s *GrantMemberProjectRolesRequest) GetUserId() *string {
	return s.UserId
}

func (s *GrantMemberProjectRolesRequest) SetProjectId(v int64) *GrantMemberProjectRolesRequest {
	s.ProjectId = &v
	return s
}

func (s *GrantMemberProjectRolesRequest) SetRoleCodes(v []*string) *GrantMemberProjectRolesRequest {
	s.RoleCodes = v
	return s
}

func (s *GrantMemberProjectRolesRequest) SetUserId(v string) *GrantMemberProjectRolesRequest {
	s.UserId = &v
	return s
}

func (s *GrantMemberProjectRolesRequest) Validate() error {
	return dara.Validate(s)
}
