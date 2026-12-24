// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVulMetaCountStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeVulMetaCountStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeVulMetaCountStatisticsRequest struct {
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeVulMetaCountStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulMetaCountStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeVulMetaCountStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeVulMetaCountStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeVulMetaCountStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeVulMetaCountStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
