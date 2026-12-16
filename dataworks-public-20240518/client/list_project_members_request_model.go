// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProjectMembersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListProjectMembersRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListProjectMembersRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListProjectMembersRequest
	GetProjectId() *int64
	SetRoleCodes(v []*string) *ListProjectMembersRequest
	GetRoleCodes() []*string
	SetUserIds(v []*string) *ListProjectMembersRequest
	GetUserIds() []*string
}

type ListProjectMembersRequest struct {
	// The page number of the requested data.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 100.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the DataWorks workspace. You can log on to the [DataWorks console](https://workbench.data.aliyun.com/console) and go to the Workspace Management page to obtain the ID.
	//
	// This parameter specifies the DataWorks workspace used to invoke the current API operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 62136
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Filters members by workspace role codes. A member matches if they have any of the roles in the list. You can obtain the role codes from the `PagingInfo.ProjectRoles[].Code` parameter returned by the [ListProjectRoles](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListProjectRoles) operation.
	RoleCodes []*string `json:"RoleCodes,omitempty" xml:"RoleCodes,omitempty" type:"Repeated"`
	// Filters workspace members by a list of DataWorks account IDs. You can obtain the account IDs on the Tenant Members and Roles page in the Management Center.
	UserIds []*string `json:"UserIds,omitempty" xml:"UserIds,omitempty" type:"Repeated"`
}

func (s ListProjectMembersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListProjectMembersRequest) GoString() string {
	return s.String()
}

func (s *ListProjectMembersRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListProjectMembersRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListProjectMembersRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListProjectMembersRequest) GetRoleCodes() []*string {
	return s.RoleCodes
}

func (s *ListProjectMembersRequest) GetUserIds() []*string {
	return s.UserIds
}

func (s *ListProjectMembersRequest) SetPageNumber(v int32) *ListProjectMembersRequest {
	s.PageNumber = &v
	return s
}

func (s *ListProjectMembersRequest) SetPageSize(v int32) *ListProjectMembersRequest {
	s.PageSize = &v
	return s
}

func (s *ListProjectMembersRequest) SetProjectId(v int64) *ListProjectMembersRequest {
	s.ProjectId = &v
	return s
}

func (s *ListProjectMembersRequest) SetRoleCodes(v []*string) *ListProjectMembersRequest {
	s.RoleCodes = v
	return s
}

func (s *ListProjectMembersRequest) SetUserIds(v []*string) *ListProjectMembersRequest {
	s.UserIds = v
	return s
}

func (s *ListProjectMembersRequest) Validate() error {
	return dara.Validate(s)
}
