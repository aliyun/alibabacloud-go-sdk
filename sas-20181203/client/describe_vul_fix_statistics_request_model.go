// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVulFixStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeVulFixStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeVulFixStatisticsRequest struct {
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeVulFixStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulFixStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeVulFixStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeVulFixStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeVulFixStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeVulFixStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
