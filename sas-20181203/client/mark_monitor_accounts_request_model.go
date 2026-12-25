// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMarkMonitorAccountsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountIds(v string) *MarkMonitorAccountsRequest
	GetAccountIds() *string
	SetResourceDirectoryAccountId(v int64) *MarkMonitorAccountsRequest
	GetResourceDirectoryAccountId() *int64
}

type MarkMonitorAccountsRequest struct {
	// The IDs of the member accounts.
	//
	// This parameter is required.
	//
	// example:
	//
	// 131331822340XXXX,140649175187XXXX
	AccountIds *string `json:"AccountIds,omitempty" xml:"AccountIds,omitempty"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s MarkMonitorAccountsRequest) String() string {
	return dara.Prettify(s)
}

func (s MarkMonitorAccountsRequest) GoString() string {
	return s.String()
}

func (s *MarkMonitorAccountsRequest) GetAccountIds() *string {
	return s.AccountIds
}

func (s *MarkMonitorAccountsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *MarkMonitorAccountsRequest) SetAccountIds(v string) *MarkMonitorAccountsRequest {
	s.AccountIds = &v
	return s
}

func (s *MarkMonitorAccountsRequest) SetResourceDirectoryAccountId(v int64) *MarkMonitorAccountsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *MarkMonitorAccountsRequest) Validate() error {
	return dara.Validate(s)
}
