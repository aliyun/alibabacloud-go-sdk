// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeImageStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeImageStatisticsRequest struct {
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeImageStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
