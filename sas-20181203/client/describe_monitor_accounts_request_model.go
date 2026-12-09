// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMonitorAccountsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeMonitorAccountsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeMonitorAccountsRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeMonitorAccountsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeMonitorAccountsRequest) GoString() string {
	return s.String()
}

func (s *DescribeMonitorAccountsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeMonitorAccountsRequest) SetResourceDirectoryAccountId(v int64) *DescribeMonitorAccountsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeMonitorAccountsRequest) Validate() error {
	return dara.Validate(s)
}
