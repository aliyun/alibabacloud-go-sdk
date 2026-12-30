// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssumableCloudAccountRolesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIncludePermissionTemplateRoles(v bool) *ListAssumableCloudAccountRolesRequest
	GetIncludePermissionTemplateRoles() *bool
	SetMaxResults(v int64) *ListAssumableCloudAccountRolesRequest
	GetMaxResults() *int64
	SetNextToken(v string) *ListAssumableCloudAccountRolesRequest
	GetNextToken() *string
}

type ListAssumableCloudAccountRolesRequest struct {
	// Specifies whether to also query roles authorized through permission templates. Default value: false, which means only directly authorized roles are queried. If set to true, the results of both authorization methods are merged, deduplicated by role ID, and paginated. The same setting must be used for each page turn.
	//
	// example:
	//
	// false
	IncludePermissionTemplateRoles *bool `json:"includePermissionTemplateRoles,omitempty" xml:"includePermissionTemplateRoles,omitempty"`
	// The maximum number of roles to return per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int64 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Do not pass this parameter in the first query. For subsequent requests, pass the nextToken returned from the previous page as is. Do not pass this parameter when switching the query mode.
	//
	// example:
	//
	// NTxxxxxexample
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListAssumableCloudAccountRolesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAssumableCloudAccountRolesRequest) GoString() string {
	return s.String()
}

func (s *ListAssumableCloudAccountRolesRequest) GetIncludePermissionTemplateRoles() *bool {
	return s.IncludePermissionTemplateRoles
}

func (s *ListAssumableCloudAccountRolesRequest) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *ListAssumableCloudAccountRolesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAssumableCloudAccountRolesRequest) SetIncludePermissionTemplateRoles(v bool) *ListAssumableCloudAccountRolesRequest {
	s.IncludePermissionTemplateRoles = &v
	return s
}

func (s *ListAssumableCloudAccountRolesRequest) SetMaxResults(v int64) *ListAssumableCloudAccountRolesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAssumableCloudAccountRolesRequest) SetNextToken(v string) *ListAssumableCloudAccountRolesRequest {
	s.NextToken = &v
	return s
}

func (s *ListAssumableCloudAccountRolesRequest) Validate() error {
	return dara.Validate(s)
}
