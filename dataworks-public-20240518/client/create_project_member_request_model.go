// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateProjectMemberRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProjectId(v int64) *CreateProjectMemberRequest
	GetProjectId() *int64
	SetRoleCodes(v []*string) *CreateProjectMemberRequest
	GetRoleCodes() []*string
	SetUserId(v string) *CreateProjectMemberRequest
	GetUserId() *string
}

type CreateProjectMemberRequest struct {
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
	RoleCodes []*string `json:"RoleCodes,omitempty" xml:"RoleCodes,omitempty" type:"Repeated"`
	// The ID of the DataWorks account to add to the workspace. The account must already be a member of the current DataWorks tenant. You can obtain the ID on the Tenant Members and Roles page in the Management Center.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123422344899
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s CreateProjectMemberRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateProjectMemberRequest) GoString() string {
	return s.String()
}

func (s *CreateProjectMemberRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateProjectMemberRequest) GetRoleCodes() []*string {
	return s.RoleCodes
}

func (s *CreateProjectMemberRequest) GetUserId() *string {
	return s.UserId
}

func (s *CreateProjectMemberRequest) SetProjectId(v int64) *CreateProjectMemberRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateProjectMemberRequest) SetRoleCodes(v []*string) *CreateProjectMemberRequest {
	s.RoleCodes = v
	return s
}

func (s *CreateProjectMemberRequest) SetUserId(v string) *CreateProjectMemberRequest {
	s.UserId = &v
	return s
}

func (s *CreateProjectMemberRequest) Validate() error {
	return dara.Validate(s)
}
