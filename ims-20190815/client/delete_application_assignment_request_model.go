// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteApplicationAssignmentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *DeleteApplicationAssignmentRequest
	GetAppId() *string
	SetPrincipalName(v string) *DeleteApplicationAssignmentRequest
	GetPrincipalName() *string
	SetPrincipalType(v string) *DeleteApplicationAssignmentRequest
	GetPrincipalType() *string
}

type DeleteApplicationAssignmentRequest struct {
	// The application ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 472457090344041****
	AppId *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	// The RAM user principal name or role name.
	//
	// + User principal name: The format is `<username>@<account-id>.onaliyun.com`. You can query it by calling the `GetUser` or `ListUsers` API.
	//
	// + Role name: You can query it by calling the RAM `ListRoles` API.
	//
	// This parameter is required.
	//
	// example:
	//
	// user@example.onaliyun.com
	PrincipalName *string `json:"PrincipalName,omitempty" xml:"PrincipalName,omitempty"`
	// The type of the target principal for the application assignment. Valid values:
	//
	// - user: The principal type is RAM user. In this case, PrincipalName must be the user principal name.
	//
	// - role: The principal type is RAM role. In this case, PrincipalName must be the role name.
	//
	// This parameter is required.
	//
	// example:
	//
	// user
	PrincipalType *string `json:"PrincipalType,omitempty" xml:"PrincipalType,omitempty"`
}

func (s DeleteApplicationAssignmentRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteApplicationAssignmentRequest) GoString() string {
	return s.String()
}

func (s *DeleteApplicationAssignmentRequest) GetAppId() *string {
	return s.AppId
}

func (s *DeleteApplicationAssignmentRequest) GetPrincipalName() *string {
	return s.PrincipalName
}

func (s *DeleteApplicationAssignmentRequest) GetPrincipalType() *string {
	return s.PrincipalType
}

func (s *DeleteApplicationAssignmentRequest) SetAppId(v string) *DeleteApplicationAssignmentRequest {
	s.AppId = &v
	return s
}

func (s *DeleteApplicationAssignmentRequest) SetPrincipalName(v string) *DeleteApplicationAssignmentRequest {
	s.PrincipalName = &v
	return s
}

func (s *DeleteApplicationAssignmentRequest) SetPrincipalType(v string) *DeleteApplicationAssignmentRequest {
	s.PrincipalType = &v
	return s
}

func (s *DeleteApplicationAssignmentRequest) Validate() error {
	return dara.Validate(s)
}
