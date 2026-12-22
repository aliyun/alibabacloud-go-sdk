// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProjectMembersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListProjectMembersResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ListProjectMembersResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListProjectMembersResponseBody
	GetMessage() *string
	SetPageResult(v *ListProjectMembersResponseBodyPageResult) *ListProjectMembersResponseBody
	GetPageResult() *ListProjectMembersResponseBodyPageResult
	SetRequestId(v string) *ListProjectMembersResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListProjectMembersResponseBody
	GetSuccess() *bool
}

type ListProjectMembersResponseBody struct {
	// The error code. OK indicates that the request is successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The HTTP status code returned by the backend.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The paging query result.
	PageResult *ListProjectMembersResponseBodyPageResult `json:"PageResult,omitempty" xml:"PageResult,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListProjectMembersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListProjectMembersResponseBody) GoString() string {
	return s.String()
}

func (s *ListProjectMembersResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListProjectMembersResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListProjectMembersResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListProjectMembersResponseBody) GetPageResult() *ListProjectMembersResponseBodyPageResult {
	return s.PageResult
}

func (s *ListProjectMembersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListProjectMembersResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListProjectMembersResponseBody) SetCode(v string) *ListProjectMembersResponseBody {
	s.Code = &v
	return s
}

func (s *ListProjectMembersResponseBody) SetHttpStatusCode(v int32) *ListProjectMembersResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListProjectMembersResponseBody) SetMessage(v string) *ListProjectMembersResponseBody {
	s.Message = &v
	return s
}

func (s *ListProjectMembersResponseBody) SetPageResult(v *ListProjectMembersResponseBodyPageResult) *ListProjectMembersResponseBody {
	s.PageResult = v
	return s
}

func (s *ListProjectMembersResponseBody) SetRequestId(v string) *ListProjectMembersResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListProjectMembersResponseBody) SetSuccess(v bool) *ListProjectMembersResponseBody {
	s.Success = &v
	return s
}

func (s *ListProjectMembersResponseBody) Validate() error {
	if s.PageResult != nil {
		if err := s.PageResult.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListProjectMembersResponseBodyPageResult struct {
	// The list of project members.
	ProjectMemberList []*ListProjectMembersResponseBodyPageResultProjectMemberList `json:"ProjectMemberList,omitempty" xml:"ProjectMemberList,omitempty" type:"Repeated"`
	// The total number of project members.
	//
	// example:
	//
	// 101
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListProjectMembersResponseBodyPageResult) String() string {
	return dara.Prettify(s)
}

func (s ListProjectMembersResponseBodyPageResult) GoString() string {
	return s.String()
}

func (s *ListProjectMembersResponseBodyPageResult) GetProjectMemberList() []*ListProjectMembersResponseBodyPageResultProjectMemberList {
	return s.ProjectMemberList
}

func (s *ListProjectMembersResponseBodyPageResult) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListProjectMembersResponseBodyPageResult) SetProjectMemberList(v []*ListProjectMembersResponseBodyPageResultProjectMemberList) *ListProjectMembersResponseBodyPageResult {
	s.ProjectMemberList = v
	return s
}

func (s *ListProjectMembersResponseBodyPageResult) SetTotalCount(v int32) *ListProjectMembersResponseBodyPageResult {
	s.TotalCount = &v
	return s
}

func (s *ListProjectMembersResponseBodyPageResult) Validate() error {
	if s.ProjectMemberList != nil {
		for _, item := range s.ProjectMemberList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListProjectMembersResponseBodyPageResultProjectMemberList struct {
	// The creation timestamp.
	//
	// example:
	//
	// 1702692675000
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The update timestamp.
	//
	// example:
	//
	// 1721720955000
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The project ID.
	//
	// example:
	//
	// 12356
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the last editor.
	//
	// example:
	//
	// 101111
	LastModifier *string `json:"LastModifier,omitempty" xml:"LastModifier,omitempty"`
	// The username of the last editor.
	//
	// example:
	//
	// Test user
	LastModifierName *string `json:"LastModifierName,omitempty" xml:"LastModifierName,omitempty"`
	// The list of role codes for the member. This list includes the codes of all system roles and custom project roles, which correspond to the RoleList[].RoleKey values returned by ListProjectRoles. You can use these role codes as the RoleCodeList input parameter for AddProjectMember or UpdateProjectMember. If the member has only custom roles, RoleIdList is an empty list. In this case, read this field to obtain the complete role information.
	RoleCodeList []*string `json:"RoleCodeList,omitempty" xml:"RoleCodeList,omitempty" type:"Repeated"`
	// The list of numeric IDs for system roles. This list returns only system roles that can be converted to numeric IDs and is used for backward compatibility. Custom roles are not mapped to numeric IDs. If the member has only custom roles, an empty list is returned. Read RoleCodeList to obtain the complete codes of system roles and custom roles.
	RoleIdList []*int32 `json:"RoleIdList,omitempty" xml:"RoleIdList,omitempty" type:"Repeated"`
	// The user ID of the member.
	//
	// example:
	//
	// 101111
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The username of the member.
	//
	// example:
	//
	// Test user
	UserName *string `json:"UserName,omitempty" xml:"UserName,omitempty"`
}

func (s ListProjectMembersResponseBodyPageResultProjectMemberList) String() string {
	return dara.Prettify(s)
}

func (s ListProjectMembersResponseBodyPageResultProjectMemberList) GoString() string {
	return s.String()
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) GetId() *int64 {
	return s.Id
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) GetLastModifier() *string {
	return s.LastModifier
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) GetLastModifierName() *string {
	return s.LastModifierName
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) GetRoleCodeList() []*string {
	return s.RoleCodeList
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) GetRoleIdList() []*int32 {
	return s.RoleIdList
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) GetUserId() *string {
	return s.UserId
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) GetUserName() *string {
	return s.UserName
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) SetGmtCreate(v string) *ListProjectMembersResponseBodyPageResultProjectMemberList {
	s.GmtCreate = &v
	return s
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) SetGmtModified(v string) *ListProjectMembersResponseBodyPageResultProjectMemberList {
	s.GmtModified = &v
	return s
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) SetId(v int64) *ListProjectMembersResponseBodyPageResultProjectMemberList {
	s.Id = &v
	return s
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) SetLastModifier(v string) *ListProjectMembersResponseBodyPageResultProjectMemberList {
	s.LastModifier = &v
	return s
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) SetLastModifierName(v string) *ListProjectMembersResponseBodyPageResultProjectMemberList {
	s.LastModifierName = &v
	return s
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) SetRoleCodeList(v []*string) *ListProjectMembersResponseBodyPageResultProjectMemberList {
	s.RoleCodeList = v
	return s
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) SetRoleIdList(v []*int32) *ListProjectMembersResponseBodyPageResultProjectMemberList {
	s.RoleIdList = v
	return s
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) SetUserId(v string) *ListProjectMembersResponseBodyPageResultProjectMemberList {
	s.UserId = &v
	return s
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) SetUserName(v string) *ListProjectMembersResponseBodyPageResultProjectMemberList {
	s.UserName = &v
	return s
}

func (s *ListProjectMembersResponseBodyPageResultProjectMemberList) Validate() error {
	return dara.Validate(s)
}
