// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateApplicationAssignmentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *CreateApplicationAssignmentRequest
	GetAppId() *string
	SetPrincipalName(v string) *CreateApplicationAssignmentRequest
	GetPrincipalName() *string
	SetPrincipalType(v string) *CreateApplicationAssignmentRequest
	GetPrincipalType() *string
}

type CreateApplicationAssignmentRequest struct {
	// The application ID.
	//
	// Before calling this operation, the assignment type (`AssignmentType`) of the target application must be set to `OnDemand` (on-demand assignment). Valid values of the assignment type:
	//
	// - `AllowAll`: No assignment is required. All RAM users and roles are allowed to access the application.
	//
	// - `OnDemand`: On-demand assignment. RAM users and roles can access the application only after it is assigned to them.
	//
	// If the current assignment type of the target application is `AllowAll`, you must first call `SetApplicationAssignmentType` to switch it to `OnDemand`, and then call this operation to assign the application to the specified principal. You can call `GetApplicationProvisionInfo` or `ListApplicationProvisionInfos` to query the current assignment type of the target application.
	//
	// This parameter is required.
	//
	// example:
	//
	// 472457090344041****
	AppId *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	// The principal name of the RAM user or the role name.
	//
	// - User principal name: The format is `<username>@<account-id>.onaliyun.com`. You can obtain it by calling the `GetUser` or `ListUsers` operation.
	//
	// - Role name: You can obtain it by calling the RAM `ListRoles` operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// user@example.onaliyun.com
	PrincipalName *string `json:"PrincipalName,omitempty" xml:"PrincipalName,omitempty"`
	// The type of the principal to which the application is assigned.
	//
	// - user: The principal is a RAM user. In this case, PrincipalName must be the user principal name.
	//
	// - role: The principal is a RAM role. In this case, PrincipalName must be the role name.
	//
	// This parameter is required.
	//
	// example:
	//
	// user
	PrincipalType *string `json:"PrincipalType,omitempty" xml:"PrincipalType,omitempty"`
}

func (s CreateApplicationAssignmentRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateApplicationAssignmentRequest) GoString() string {
	return s.String()
}

func (s *CreateApplicationAssignmentRequest) GetAppId() *string {
	return s.AppId
}

func (s *CreateApplicationAssignmentRequest) GetPrincipalName() *string {
	return s.PrincipalName
}

func (s *CreateApplicationAssignmentRequest) GetPrincipalType() *string {
	return s.PrincipalType
}

func (s *CreateApplicationAssignmentRequest) SetAppId(v string) *CreateApplicationAssignmentRequest {
	s.AppId = &v
	return s
}

func (s *CreateApplicationAssignmentRequest) SetPrincipalName(v string) *CreateApplicationAssignmentRequest {
	s.PrincipalName = &v
	return s
}

func (s *CreateApplicationAssignmentRequest) SetPrincipalType(v string) *CreateApplicationAssignmentRequest {
	s.PrincipalType = &v
	return s
}

func (s *CreateApplicationAssignmentRequest) Validate() error {
	return dara.Validate(s)
}
