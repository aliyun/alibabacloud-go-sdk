// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRevokeMemberProjectRolesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProjectId(v int64) *RevokeMemberProjectRolesRequest
	GetProjectId() *int64
	SetRoleCodes(v []*string) *RevokeMemberProjectRolesRequest
	GetRoleCodes() []*string
	SetUserId(v string) *RevokeMemberProjectRolesRequest
	GetUserId() *string
}

type RevokeMemberProjectRolesRequest struct {
	// The ID of the DataWorks workspace. You can log on to the [DataWorks console](https://dataworks.console.aliyun.com/workspace/list) and go to the workspace configuration page to obtain the workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 105149
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The list of workspace role codes to revoke. Specify 1 to 10 role codes. You can view the roles granted to the member from the `ProjectMember.Roles[].Code` field in the response of the [GetProjectMember](https://api.aliyun.com/document/dataworks-public/2024-05-18/GetProjectMember) operation.
	//
	// This parameter is required.
	RoleCodes []*string `json:"RoleCodes,omitempty" xml:"RoleCodes,omitempty" type:"Repeated"`
	// The account ID of the existing workspace member whose roles you want to revoke. You can obtain the ID from the `PagingInfo.ProjectMembers[].UserId` field in the response of the [ListProjectMembers](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListProjectMembers) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123422344899
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s RevokeMemberProjectRolesRequest) String() string {
	return dara.Prettify(s)
}

func (s RevokeMemberProjectRolesRequest) GoString() string {
	return s.String()
}

func (s *RevokeMemberProjectRolesRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *RevokeMemberProjectRolesRequest) GetRoleCodes() []*string {
	return s.RoleCodes
}

func (s *RevokeMemberProjectRolesRequest) GetUserId() *string {
	return s.UserId
}

func (s *RevokeMemberProjectRolesRequest) SetProjectId(v int64) *RevokeMemberProjectRolesRequest {
	s.ProjectId = &v
	return s
}

func (s *RevokeMemberProjectRolesRequest) SetRoleCodes(v []*string) *RevokeMemberProjectRolesRequest {
	s.RoleCodes = v
	return s
}

func (s *RevokeMemberProjectRolesRequest) SetUserId(v string) *RevokeMemberProjectRolesRequest {
	s.UserId = &v
	return s
}

func (s *RevokeMemberProjectRolesRequest) Validate() error {
	return dara.Validate(s)
}
