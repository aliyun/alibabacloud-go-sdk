// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLoginBaseConfigsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeLoginBaseConfigsRequest
	GetCurrentPage() *int32
	SetPageSize(v int32) *DescribeLoginBaseConfigsRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeLoginBaseConfigsRequest
	GetResourceDirectoryAccountId() *int64
	SetTarget(v string) *DescribeLoginBaseConfigsRequest
	GetTarget() *string
	SetType(v string) *DescribeLoginBaseConfigsRequest
	GetType() *string
}

type DescribeLoginBaseConfigsRequest struct {
	// The page number of the page to return. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The Settings for the number of logon configurations to return on each page during paging in a paged query. Default value: **5**, which indicates that 5 logon configurations are displayed on each page.
	//
	// example:
	//
	// 5
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the Resource Directory folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The selection mode of the assets to which the policy applies. This parameter is in JSON format and contains the following fields:
	//
	// - **Target**: the UUID of the server to add or remove, or the ID of the server group to which the server belongs.
	//
	// > If the targetType parameter is set to uuid, set this parameter to the UUID of the server. If the targetType parameter is set to groupId, set this parameter to the ID of the server group. If the targetType parameter is set to global, set this parameter to a hyphen (-).
	//
	// - **targetType**: the selection mode of the assets to which the policy applies. Valid values:
	//
	//     - **uuid**: Queries by server.
	//
	//     - **groupId**: Queries by server group.
	//
	//     - **global**: Queries all servers.
	//
	// example:
	//
	// [ {"target": "inet-7c676676-06fa-442e-90fb-b802e5d6****", "targetType": "uuid" } ]
	Target *string `json:"Target,omitempty" xml:"Target,omitempty"`
	// The type of the logon configuration to query. Valid values:
	//
	// - **login_common_location**: Common logon location.
	//
	// - **login_common_ip**: Common logon IP address.
	//
	// - **login_common_time**: Common logon time.
	//
	// - **login_common_account**: Common logon account.
	//
	// This parameter is required.
	//
	// example:
	//
	// login_common_location
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeLoginBaseConfigsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeLoginBaseConfigsRequest) GoString() string {
	return s.String()
}

func (s *DescribeLoginBaseConfigsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeLoginBaseConfigsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeLoginBaseConfigsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeLoginBaseConfigsRequest) GetTarget() *string {
	return s.Target
}

func (s *DescribeLoginBaseConfigsRequest) GetType() *string {
	return s.Type
}

func (s *DescribeLoginBaseConfigsRequest) SetCurrentPage(v int32) *DescribeLoginBaseConfigsRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeLoginBaseConfigsRequest) SetPageSize(v int32) *DescribeLoginBaseConfigsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeLoginBaseConfigsRequest) SetResourceDirectoryAccountId(v int64) *DescribeLoginBaseConfigsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeLoginBaseConfigsRequest) SetTarget(v string) *DescribeLoginBaseConfigsRequest {
	s.Target = &v
	return s
}

func (s *DescribeLoginBaseConfigsRequest) SetType(v string) *DescribeLoginBaseConfigsRequest {
	s.Type = &v
	return s
}

func (s *DescribeLoginBaseConfigsRequest) Validate() error {
	return dara.Validate(s)
}
