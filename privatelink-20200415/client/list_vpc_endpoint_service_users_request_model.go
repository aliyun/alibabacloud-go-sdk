// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVpcEndpointServiceUsersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListVpcEndpointServiceUsersRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListVpcEndpointServiceUsersRequest
	GetNextToken() *string
	SetRegionId(v string) *ListVpcEndpointServiceUsersRequest
	GetRegionId() *string
	SetServiceId(v string) *ListVpcEndpointServiceUsersRequest
	GetServiceId() *string
	SetUserARN(v string) *ListVpcEndpointServiceUsersRequest
	GetUserARN() *string
	SetUserId(v int64) *ListVpcEndpointServiceUsersRequest
	GetUserId() *int64
	SetUserListType(v string) *ListVpcEndpointServiceUsersRequest
	GetUserListType() *string
}

type ListVpcEndpointServiceUsersRequest struct {
	// The number of entries per page. Valid values: **1*	- to **1000**. Default value: **50**.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next query. Valid values:
	//
	// - If this is the first query or no next query is required, leave this parameter empty.
	//
	// - If a next query is required, set this parameter to the **NextToken*	- value returned by the previous API call.
	//
	// example:
	//
	// caeba0bbb2be03f84eb48b699f0a4883
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The region ID of the endpoint service to query. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/120468.html) operation to obtain the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-huhehaote
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the endpoint service.
	//
	// This parameter is required.
	//
	// example:
	//
	// epsrv-hp3vpx8yqxblby3i****
	ServiceId *string `json:"ServiceId,omitempty" xml:"ServiceId,omitempty"`
	// Retrieves the service whitelist by Alibaba Cloud account ARN. This parameter takes effect only when UserListType is set to UserARNs. If you do not specify this parameter, all service whitelist entries in the UserARN format are returned. Valid values:
	//
	// - *
	//
	// - acs:ram:*:<Alibaba Cloud account UID>:*
	//
	// Note: If you enter an Alibaba Cloud account UID for UserARN, the system automatically converts it to the ARN format. For example, if you enter 1234567890, the system automatically converts it to acs:ram:*:1234567890:*.
	//
	// example:
	//
	// acs:ram:*:1234567890:*
	UserARN *string `json:"UserARN,omitempty" xml:"UserARN,omitempty"`
	// Retrieves the service whitelist by Alibaba Cloud account UID. This parameter takes effect only when UserListType is set to Users. If you do not specify this parameter, all service whitelist entries in the UID format are returned.
	//
	// example:
	//
	// 1234567890
	UserId *int64 `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The type of the service whitelist. We recommend that you use UserARNs. Valid values:
	//
	// - Users: Filters by user ID and returns the Users list. This is the default value.
	//
	// - UserARNs: Filters by user ARN and returns the UserARNs list.
	//
	// example:
	//
	// UserARNs
	UserListType *string `json:"UserListType,omitempty" xml:"UserListType,omitempty"`
}

func (s ListVpcEndpointServiceUsersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListVpcEndpointServiceUsersRequest) GoString() string {
	return s.String()
}

func (s *ListVpcEndpointServiceUsersRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListVpcEndpointServiceUsersRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListVpcEndpointServiceUsersRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListVpcEndpointServiceUsersRequest) GetServiceId() *string {
	return s.ServiceId
}

func (s *ListVpcEndpointServiceUsersRequest) GetUserARN() *string {
	return s.UserARN
}

func (s *ListVpcEndpointServiceUsersRequest) GetUserId() *int64 {
	return s.UserId
}

func (s *ListVpcEndpointServiceUsersRequest) GetUserListType() *string {
	return s.UserListType
}

func (s *ListVpcEndpointServiceUsersRequest) SetMaxResults(v int32) *ListVpcEndpointServiceUsersRequest {
	s.MaxResults = &v
	return s
}

func (s *ListVpcEndpointServiceUsersRequest) SetNextToken(v string) *ListVpcEndpointServiceUsersRequest {
	s.NextToken = &v
	return s
}

func (s *ListVpcEndpointServiceUsersRequest) SetRegionId(v string) *ListVpcEndpointServiceUsersRequest {
	s.RegionId = &v
	return s
}

func (s *ListVpcEndpointServiceUsersRequest) SetServiceId(v string) *ListVpcEndpointServiceUsersRequest {
	s.ServiceId = &v
	return s
}

func (s *ListVpcEndpointServiceUsersRequest) SetUserARN(v string) *ListVpcEndpointServiceUsersRequest {
	s.UserARN = &v
	return s
}

func (s *ListVpcEndpointServiceUsersRequest) SetUserId(v int64) *ListVpcEndpointServiceUsersRequest {
	s.UserId = &v
	return s
}

func (s *ListVpcEndpointServiceUsersRequest) SetUserListType(v string) *ListVpcEndpointServiceUsersRequest {
	s.UserListType = &v
	return s
}

func (s *ListVpcEndpointServiceUsersRequest) Validate() error {
	return dara.Validate(s)
}
