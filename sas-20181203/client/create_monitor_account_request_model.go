// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMonitorAccountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountIds(v string) *CreateMonitorAccountRequest
	GetAccountIds() *string
	SetResourceDirectoryAccountId(v int64) *CreateMonitorAccountRequest
	GetResourceDirectoryAccountId() *int64
}

type CreateMonitorAccountRequest struct {
	// The list of member account IDs in the resource directory.
	//
	// > You can call the [ListAccountsInResourceDirectory](~~ListAccountsInResourceDirectory~~) operation to obtain member account IDs. Separate multiple member account IDs with commas (,). The list of member accounts is fully replaced based on the specified list. If you do not specify this parameter, the existing list of member accounts is cleared.
	//
	// example:
	//
	// 1026780160******,1457515594******
	AccountIds *string `json:"AccountIds,omitempty" xml:"AccountIds,omitempty"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s CreateMonitorAccountRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateMonitorAccountRequest) GoString() string {
	return s.String()
}

func (s *CreateMonitorAccountRequest) GetAccountIds() *string {
	return s.AccountIds
}

func (s *CreateMonitorAccountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateMonitorAccountRequest) SetAccountIds(v string) *CreateMonitorAccountRequest {
	s.AccountIds = &v
	return s
}

func (s *CreateMonitorAccountRequest) SetResourceDirectoryAccountId(v int64) *CreateMonitorAccountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateMonitorAccountRequest) Validate() error {
	return dara.Validate(s)
}
