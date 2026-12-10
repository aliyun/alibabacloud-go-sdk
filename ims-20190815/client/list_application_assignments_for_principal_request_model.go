// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListApplicationAssignmentsForPrincipalRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListApplicationAssignmentsForPrincipalRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListApplicationAssignmentsForPrincipalRequest
	GetNextToken() *string
	SetPrincipalName(v string) *ListApplicationAssignmentsForPrincipalRequest
	GetPrincipalName() *string
	SetPrincipalType(v string) *ListApplicationAssignmentsForPrincipalRequest
	GetPrincipalType() *string
}

type ListApplicationAssignmentsForPrincipalRequest struct {
	// The maximum number of results per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token used to retrieve the next page of results. This parameter is not required for the first call.
	//
	// example:
	//
	// caeba0bbb2be03f84eb48b699f0a****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The principal name of the RAM user or the name of the RAM role.
	//
	// - User principal name: The format is `<username>@<account-id>.onaliyun.com`. You can obtain it by calling the GetUser or ListUsers API operation.
	//
	// - Role name: You can obtain it by calling the RAM ListRoles API operation.
	//
	// This parameter is required. If you do not specify this parameter, the call fails and the error code `MissingPrincipalName` (400) is returned.
	//
	// example:
	//
	// user@example.onaliyun.com
	PrincipalName *string `json:"PrincipalName,omitempty" xml:"PrincipalName,omitempty"`
	// The type of the target principal for the application assignment.
	//
	// - user: The principal type is RAM user. In this case, PrincipalName must be a user principal name.
	//
	// - role: The principal type is RAM role. In this case, PrincipalName must be a role name.
	//
	// example:
	//
	// user
	PrincipalType *string `json:"PrincipalType,omitempty" xml:"PrincipalType,omitempty"`
}

func (s ListApplicationAssignmentsForPrincipalRequest) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationAssignmentsForPrincipalRequest) GoString() string {
	return s.String()
}

func (s *ListApplicationAssignmentsForPrincipalRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListApplicationAssignmentsForPrincipalRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListApplicationAssignmentsForPrincipalRequest) GetPrincipalName() *string {
	return s.PrincipalName
}

func (s *ListApplicationAssignmentsForPrincipalRequest) GetPrincipalType() *string {
	return s.PrincipalType
}

func (s *ListApplicationAssignmentsForPrincipalRequest) SetMaxResults(v int32) *ListApplicationAssignmentsForPrincipalRequest {
	s.MaxResults = &v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalRequest) SetNextToken(v string) *ListApplicationAssignmentsForPrincipalRequest {
	s.NextToken = &v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalRequest) SetPrincipalName(v string) *ListApplicationAssignmentsForPrincipalRequest {
	s.PrincipalName = &v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalRequest) SetPrincipalType(v string) *ListApplicationAssignmentsForPrincipalRequest {
	s.PrincipalType = &v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalRequest) Validate() error {
	return dara.Validate(s)
}
