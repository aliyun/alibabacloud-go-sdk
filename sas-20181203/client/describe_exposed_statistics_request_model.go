// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeExposedStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeExposedStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeExposedStatisticsRequest struct {
	// The ID of the member account in the resource directory, which is an Alibaba Cloud account. You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeExposedStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeExposedStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeExposedStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeExposedStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeExposedStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeExposedStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
