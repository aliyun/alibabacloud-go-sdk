// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnMarkMonitorAccountsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountIds(v string) *UnMarkMonitorAccountsRequest
	GetAccountIds() *string
	SetResourceDirectoryAccountId(v int64) *UnMarkMonitorAccountsRequest
	GetResourceDirectoryAccountId() *int64
}

type UnMarkMonitorAccountsRequest struct {
	// The list of IDs of member accounts.
	//
	// > You can invoke the [ListAccountsInResourceDirectory](~~ListAccountsInResourceDirectory~~) operation to obtain the IDs of member accounts.
	//
	// This parameter is required.
	//
	// example:
	//
	// 125267953644XXXX,125807832682XXXX
	AccountIds *string `json:"AccountIds,omitempty" xml:"AccountIds,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s UnMarkMonitorAccountsRequest) String() string {
	return dara.Prettify(s)
}

func (s UnMarkMonitorAccountsRequest) GoString() string {
	return s.String()
}

func (s *UnMarkMonitorAccountsRequest) GetAccountIds() *string {
	return s.AccountIds
}

func (s *UnMarkMonitorAccountsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UnMarkMonitorAccountsRequest) SetAccountIds(v string) *UnMarkMonitorAccountsRequest {
	s.AccountIds = &v
	return s
}

func (s *UnMarkMonitorAccountsRequest) SetResourceDirectoryAccountId(v int64) *UnMarkMonitorAccountsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UnMarkMonitorAccountsRequest) Validate() error {
	return dara.Validate(s)
}
