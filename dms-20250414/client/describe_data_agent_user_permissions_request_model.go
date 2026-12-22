// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDataAgentUserPermissionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDatabaseScopes(v []*DescribeDataAgentUserPermissionsRequestDatabaseScopes) *DescribeDataAgentUserPermissionsRequest
	GetDatabaseScopes() []*DescribeDataAgentUserPermissionsRequestDatabaseScopes
	SetUserKey(v string) *DescribeDataAgentUserPermissionsRequest
	GetUserKey() *string
	SetWorkspaceId(v string) *DescribeDataAgentUserPermissionsRequest
	GetWorkspaceId() *string
}

type DescribeDataAgentUserPermissionsRequest struct {
	// The query scopes specified by database and table pairs. If this parameter is not specified, the entire workspace is queried. You can specify up to 1,000 database and table scopes, and the total number of table names across all scopes cannot exceed 1,000.
	DatabaseScopes []*DescribeDataAgentUserPermissionsRequestDatabaseScopes `json:"DatabaseScopes,omitempty" xml:"DatabaseScopes,omitempty" type:"Repeated"`
	// The UID of the account to be queried or the principal identifier of the role. The maximum length is 128 characters. Account identifier example: `209074723538726xxx`. Role identifier example: `209074723538726xxx:rolexxx`. Full name rules override role wildcard rules.
	//
	// example:
	//
	// 209074723538726xxx:rolexxx
	UserKey *string `json:"UserKey,omitempty" xml:"UserKey,omitempty"`
	// The ID of the public workspace. The maximum length is 64 characters.
	//
	// example:
	//
	// b5pvepooxfvcowb9gnpwfxxx
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s DescribeDataAgentUserPermissionsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDataAgentUserPermissionsRequest) GoString() string {
	return s.String()
}

func (s *DescribeDataAgentUserPermissionsRequest) GetDatabaseScopes() []*DescribeDataAgentUserPermissionsRequestDatabaseScopes {
	return s.DatabaseScopes
}

func (s *DescribeDataAgentUserPermissionsRequest) GetUserKey() *string {
	return s.UserKey
}

func (s *DescribeDataAgentUserPermissionsRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *DescribeDataAgentUserPermissionsRequest) SetDatabaseScopes(v []*DescribeDataAgentUserPermissionsRequestDatabaseScopes) *DescribeDataAgentUserPermissionsRequest {
	s.DatabaseScopes = v
	return s
}

func (s *DescribeDataAgentUserPermissionsRequest) SetUserKey(v string) *DescribeDataAgentUserPermissionsRequest {
	s.UserKey = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsRequest) SetWorkspaceId(v string) *DescribeDataAgentUserPermissionsRequest {
	s.WorkspaceId = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsRequest) Validate() error {
	if s.DatabaseScopes != nil {
		for _, item := range s.DatabaseScopes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDataAgentUserPermissionsRequestDatabaseScopes struct {
	// The database identifier for this query scope. Wildcard `*` is supported.
	//
	// example:
	//
	// test
	DatabaseKey *string `json:"DatabaseKey,omitempty" xml:"DatabaseKey,omitempty"`
	// The list of table names to query permissions for in this database. Wildcard `*` is supported. If this parameter is empty, tables are not filtered by name.
	TableNames []*string `json:"TableNames,omitempty" xml:"TableNames,omitempty" type:"Repeated"`
}

func (s DescribeDataAgentUserPermissionsRequestDatabaseScopes) String() string {
	return dara.Prettify(s)
}

func (s DescribeDataAgentUserPermissionsRequestDatabaseScopes) GoString() string {
	return s.String()
}

func (s *DescribeDataAgentUserPermissionsRequestDatabaseScopes) GetDatabaseKey() *string {
	return s.DatabaseKey
}

func (s *DescribeDataAgentUserPermissionsRequestDatabaseScopes) GetTableNames() []*string {
	return s.TableNames
}

func (s *DescribeDataAgentUserPermissionsRequestDatabaseScopes) SetDatabaseKey(v string) *DescribeDataAgentUserPermissionsRequestDatabaseScopes {
	s.DatabaseKey = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsRequestDatabaseScopes) SetTableNames(v []*string) *DescribeDataAgentUserPermissionsRequestDatabaseScopes {
	s.TableNames = v
	return s
}

func (s *DescribeDataAgentUserPermissionsRequestDatabaseScopes) Validate() error {
	return dara.Validate(s)
}
