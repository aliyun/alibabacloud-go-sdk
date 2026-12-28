// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDataAgentUserPermissionsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDatabaseScopesShrink(v string) *DescribeDataAgentUserPermissionsShrinkRequest
	GetDatabaseScopesShrink() *string
	SetUserKey(v string) *DescribeDataAgentUserPermissionsShrinkRequest
	GetUserKey() *string
	SetWorkspaceId(v string) *DescribeDataAgentUserPermissionsShrinkRequest
	GetWorkspaceId() *string
}

type DescribeDataAgentUserPermissionsShrinkRequest struct {
	// The query scope specified by database and table pairs. If not specified, the entire workspace is queried. You can specify up to 1,000 database and table pairs, and the total number of table names across all pairs cannot exceed 1,000.
	DatabaseScopesShrink *string `json:"DatabaseScopes,omitempty" xml:"DatabaseScopes,omitempty"`
	// The UID of the account to query or the principal identifier of the role, up to 128 characters in length. Example account identifier: `209074723538726xxx`. Example role identifier: `209074723538726xxx:rolexxx`. Full name rules override role wildcard rules.
	//
	// example:
	//
	// 209074723538726xxx:rolexxx
	UserKey *string `json:"UserKey,omitempty" xml:"UserKey,omitempty"`
	// The public workspace ID. The maximum length is 64 characters.
	//
	// example:
	//
	// b5pvepooxfvcowb9gnpwfxxx
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s DescribeDataAgentUserPermissionsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDataAgentUserPermissionsShrinkRequest) GoString() string {
	return s.String()
}

func (s *DescribeDataAgentUserPermissionsShrinkRequest) GetDatabaseScopesShrink() *string {
	return s.DatabaseScopesShrink
}

func (s *DescribeDataAgentUserPermissionsShrinkRequest) GetUserKey() *string {
	return s.UserKey
}

func (s *DescribeDataAgentUserPermissionsShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *DescribeDataAgentUserPermissionsShrinkRequest) SetDatabaseScopesShrink(v string) *DescribeDataAgentUserPermissionsShrinkRequest {
	s.DatabaseScopesShrink = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsShrinkRequest) SetUserKey(v string) *DescribeDataAgentUserPermissionsShrinkRequest {
	s.UserKey = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsShrinkRequest) SetWorkspaceId(v string) *DescribeDataAgentUserPermissionsShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
