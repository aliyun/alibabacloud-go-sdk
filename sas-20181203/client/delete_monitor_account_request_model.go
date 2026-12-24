// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMonitorAccountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountId(v string) *DeleteMonitorAccountRequest
	GetAccountId() *string
	SetResourceDirectoryAccountId(v int64) *DeleteMonitorAccountRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteMonitorAccountRequest struct {
	// The ID of the member account that you want to delete from the Security Center monitoring account list.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the list of member accounts IDs that are managed by Security Center.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1840517068******
	AccountId                  *string `json:"AccountId,omitempty" xml:"AccountId,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteMonitorAccountRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteMonitorAccountRequest) GoString() string {
	return s.String()
}

func (s *DeleteMonitorAccountRequest) GetAccountId() *string {
	return s.AccountId
}

func (s *DeleteMonitorAccountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteMonitorAccountRequest) SetAccountId(v string) *DeleteMonitorAccountRequest {
	s.AccountId = &v
	return s
}

func (s *DeleteMonitorAccountRequest) SetResourceDirectoryAccountId(v int64) *DeleteMonitorAccountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteMonitorAccountRequest) Validate() error {
	return dara.Validate(s)
}
