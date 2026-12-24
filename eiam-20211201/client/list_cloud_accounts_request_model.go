// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCloudAccountsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCloudAccountHealth(v string) *ListCloudAccountsRequest
	GetCloudAccountHealth() *string
	SetCloudAccountNameStartsWith(v string) *ListCloudAccountsRequest
	GetCloudAccountNameStartsWith() *string
	SetFilter(v []*ListCloudAccountsRequestFilter) *ListCloudAccountsRequest
	GetFilter() []*ListCloudAccountsRequestFilter
	SetInstanceId(v string) *ListCloudAccountsRequest
	GetInstanceId() *string
	SetMaxResults(v int32) *ListCloudAccountsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListCloudAccountsRequest
	GetNextToken() *string
	SetPrivilegeStatus(v string) *ListCloudAccountsRequest
	GetPrivilegeStatus() *string
}

type ListCloudAccountsRequest struct {
	// The health status of the cloud account. Valid values: healthy, unhealthy, and unknown. If omitted, this condition is not applied and is intersected with other conditions.
	//
	// example:
	//
	// healthy
	CloudAccountHealth *string `json:"CloudAccountHealth,omitempty" xml:"CloudAccountHealth,omitempty"`
	// The prefix of the cloud account name. Matches by name prefix. Wildcards are treated as literal characters. If omitted, this condition is not applied and is intersected with other conditions.
	//
	// example:
	//
	// prod
	CloudAccountNameStartsWith *string `json:"CloudAccountNameStartsWith,omitempty" xml:"CloudAccountNameStartsWith,omitempty"`
	// The filter conditions.
	Filter []*ListCloudAccountsRequestFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Repeated"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// idaas_ue2jvisn35ea5lmthk267xxxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The maximum number of entries per page.
	//
	// - If this parameter is not specified, the default value is 20.
	//
	// - The maximum value is 100.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token that specifies the starting position of the next page.
	//
	// - If this parameter is not specified, the query starts from the first page by default.
	//
	// example:
	//
	// NTxxxxxexample
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The privilege status. Valid values: enabled and disabled. If omitted, this condition is not applied and is intersected with other conditions.
	//
	// example:
	//
	// enabled
	PrivilegeStatus *string `json:"PrivilegeStatus,omitempty" xml:"PrivilegeStatus,omitempty"`
}

func (s ListCloudAccountsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCloudAccountsRequest) GoString() string {
	return s.String()
}

func (s *ListCloudAccountsRequest) GetCloudAccountHealth() *string {
	return s.CloudAccountHealth
}

func (s *ListCloudAccountsRequest) GetCloudAccountNameStartsWith() *string {
	return s.CloudAccountNameStartsWith
}

func (s *ListCloudAccountsRequest) GetFilter() []*ListCloudAccountsRequestFilter {
	return s.Filter
}

func (s *ListCloudAccountsRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListCloudAccountsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListCloudAccountsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListCloudAccountsRequest) GetPrivilegeStatus() *string {
	return s.PrivilegeStatus
}

func (s *ListCloudAccountsRequest) SetCloudAccountHealth(v string) *ListCloudAccountsRequest {
	s.CloudAccountHealth = &v
	return s
}

func (s *ListCloudAccountsRequest) SetCloudAccountNameStartsWith(v string) *ListCloudAccountsRequest {
	s.CloudAccountNameStartsWith = &v
	return s
}

func (s *ListCloudAccountsRequest) SetFilter(v []*ListCloudAccountsRequestFilter) *ListCloudAccountsRequest {
	s.Filter = v
	return s
}

func (s *ListCloudAccountsRequest) SetInstanceId(v string) *ListCloudAccountsRequest {
	s.InstanceId = &v
	return s
}

func (s *ListCloudAccountsRequest) SetMaxResults(v int32) *ListCloudAccountsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListCloudAccountsRequest) SetNextToken(v string) *ListCloudAccountsRequest {
	s.NextToken = &v
	return s
}

func (s *ListCloudAccountsRequest) SetPrivilegeStatus(v string) *ListCloudAccountsRequest {
	s.PrivilegeStatus = &v
	return s
}

func (s *ListCloudAccountsRequest) Validate() error {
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

type ListCloudAccountsRequestFilter struct {
	// The name of the filter field. Valid values:
	//
	// - CloudAccountId: the ID of the cloud account.
	//
	// - CloudAccountExternalId: the external unique identifier of the cloud account.
	//
	// - CloudAccountVendorType: the type of the cloud account.
	//
	// example:
	//
	// CloudAccountId
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The list of values for the filter field.
	Value []*string `json:"Value,omitempty" xml:"Value,omitempty" type:"Repeated"`
}

func (s ListCloudAccountsRequestFilter) String() string {
	return dara.Prettify(s)
}

func (s ListCloudAccountsRequestFilter) GoString() string {
	return s.String()
}

func (s *ListCloudAccountsRequestFilter) GetName() *string {
	return s.Name
}

func (s *ListCloudAccountsRequestFilter) GetValue() []*string {
	return s.Value
}

func (s *ListCloudAccountsRequestFilter) SetName(v string) *ListCloudAccountsRequestFilter {
	s.Name = &v
	return s
}

func (s *ListCloudAccountsRequestFilter) SetValue(v []*string) *ListCloudAccountsRequestFilter {
	s.Value = v
	return s
}

func (s *ListCloudAccountsRequestFilter) Validate() error {
	return dara.Validate(s)
}
