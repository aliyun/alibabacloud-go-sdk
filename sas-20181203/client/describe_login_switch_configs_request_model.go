// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLoginSwitchConfigsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeLoginSwitchConfigsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeLoginSwitchConfigsRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeLoginSwitchConfigsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeLoginSwitchConfigsRequest) GoString() string {
	return s.String()
}

func (s *DescribeLoginSwitchConfigsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeLoginSwitchConfigsRequest) SetResourceDirectoryAccountId(v int64) *DescribeLoginSwitchConfigsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeLoginSwitchConfigsRequest) Validate() error {
	return dara.Validate(s)
}
