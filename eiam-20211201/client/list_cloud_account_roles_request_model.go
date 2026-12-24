// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCloudAccountRolesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCloudAccountId(v string) *ListCloudAccountRolesRequest
	GetCloudAccountId() *string
	SetCloudAccountRoleHealth(v string) *ListCloudAccountRolesRequest
	GetCloudAccountRoleHealth() *string
	SetCloudAccountRoleNameStartsWith(v string) *ListCloudAccountRolesRequest
	GetCloudAccountRoleNameStartsWith() *string
	SetFilter(v []*ListCloudAccountRolesRequestFilter) *ListCloudAccountRolesRequest
	GetFilter() []*ListCloudAccountRolesRequestFilter
	SetInstanceId(v string) *ListCloudAccountRolesRequest
	GetInstanceId() *string
	SetMaxResults(v int32) *ListCloudAccountRolesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListCloudAccountRolesRequest
	GetNextToken() *string
	SetStatus(v string) *ListCloudAccountRolesRequest
	GetStatus() *string
}

type ListCloudAccountRolesRequest struct {
	// The cloud account ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ca_01kmegjc11qa1txxxxx
	CloudAccountId *string `json:"CloudAccountId,omitempty" xml:"CloudAccountId,omitempty"`
	// The health status of the cloud role. Valid values: healthy, unhealthy, and unknown. If omitted, this condition is not applied and is intersected with other conditions.
	//
	// example:
	//
	// healthy
	CloudAccountRoleHealth *string `json:"CloudAccountRoleHealth,omitempty" xml:"CloudAccountRoleHealth,omitempty"`
	// The prefix of the cloud role name. Matches by name prefix. Wildcards are treated as literal characters. If omitted, this condition is not applied and is intersected with other conditions.
	//
	// example:
	//
	// prod
	CloudAccountRoleNameStartsWith *string `json:"CloudAccountRoleNameStartsWith,omitempty" xml:"CloudAccountRoleNameStartsWith,omitempty"`
	// The filter conditions.
	Filter []*ListCloudAccountRolesRequestFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Repeated"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// idaas_ue2jvisn35ea5lmthk267xxxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The maximum number of entries to return per page.
	//
	// - If you do not specify this parameter, the default value is 20.
	//
	// - The maximum value is 100.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token that specifies the starting position of the next page.
	//
	// - If you do not specify this parameter, the query starts from the first page by default.
	//
	// example:
	//
	// NTxxxxxexample
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The status of the cloud role. Valid values: enabled and disabled. If omitted, this condition is not applied and is intersected with other conditions.
	//
	// example:
	//
	// enabled
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListCloudAccountRolesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCloudAccountRolesRequest) GoString() string {
	return s.String()
}

func (s *ListCloudAccountRolesRequest) GetCloudAccountId() *string {
	return s.CloudAccountId
}

func (s *ListCloudAccountRolesRequest) GetCloudAccountRoleHealth() *string {
	return s.CloudAccountRoleHealth
}

func (s *ListCloudAccountRolesRequest) GetCloudAccountRoleNameStartsWith() *string {
	return s.CloudAccountRoleNameStartsWith
}

func (s *ListCloudAccountRolesRequest) GetFilter() []*ListCloudAccountRolesRequestFilter {
	return s.Filter
}

func (s *ListCloudAccountRolesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListCloudAccountRolesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListCloudAccountRolesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListCloudAccountRolesRequest) GetStatus() *string {
	return s.Status
}

func (s *ListCloudAccountRolesRequest) SetCloudAccountId(v string) *ListCloudAccountRolesRequest {
	s.CloudAccountId = &v
	return s
}

func (s *ListCloudAccountRolesRequest) SetCloudAccountRoleHealth(v string) *ListCloudAccountRolesRequest {
	s.CloudAccountRoleHealth = &v
	return s
}

func (s *ListCloudAccountRolesRequest) SetCloudAccountRoleNameStartsWith(v string) *ListCloudAccountRolesRequest {
	s.CloudAccountRoleNameStartsWith = &v
	return s
}

func (s *ListCloudAccountRolesRequest) SetFilter(v []*ListCloudAccountRolesRequestFilter) *ListCloudAccountRolesRequest {
	s.Filter = v
	return s
}

func (s *ListCloudAccountRolesRequest) SetInstanceId(v string) *ListCloudAccountRolesRequest {
	s.InstanceId = &v
	return s
}

func (s *ListCloudAccountRolesRequest) SetMaxResults(v int32) *ListCloudAccountRolesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListCloudAccountRolesRequest) SetNextToken(v string) *ListCloudAccountRolesRequest {
	s.NextToken = &v
	return s
}

func (s *ListCloudAccountRolesRequest) SetStatus(v string) *ListCloudAccountRolesRequest {
	s.Status = &v
	return s
}

func (s *ListCloudAccountRolesRequest) Validate() error {
	if s.Filter != nil {
		for _, item := range s.Filter {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListCloudAccountRolesRequestFilter struct {
	// The name of the filter field. Valid values:
	//
	// - CloudAccountRoleId: the cloud role ID.
	//
	// - CloudAccountRoleName: the cloud role name.
	//
	// - CloudAccountRoleExternalId: the business identifier of the cloud role.
	//
	// - CloudAccountRoleUsageType: the usage type of the cloud role.
	//
	// example:
	//
	// CloudAccountRoleId
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The list of filter field values.
	Value []*string `json:"Value,omitempty" xml:"Value,omitempty" type:"Repeated"`
}

func (s ListCloudAccountRolesRequestFilter) String() string {
	return dara.Prettify(s)
}

func (s ListCloudAccountRolesRequestFilter) GoString() string {
	return s.String()
}

func (s *ListCloudAccountRolesRequestFilter) GetName() *string {
	return s.Name
}

func (s *ListCloudAccountRolesRequestFilter) GetValue() []*string {
	return s.Value
}

func (s *ListCloudAccountRolesRequestFilter) SetName(v string) *ListCloudAccountRolesRequestFilter {
	s.Name = &v
	return s
}

func (s *ListCloudAccountRolesRequestFilter) SetValue(v []*string) *ListCloudAccountRolesRequestFilter {
	s.Value = v
	return s
}

func (s *ListCloudAccountRolesRequestFilter) Validate() error {
	return dara.Validate(s)
}
