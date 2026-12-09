// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageRiskLevelStatisticRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeImageRiskLevelStatisticRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeImageRiskLevelStatisticRequest struct {
	// The ID of the resource folder member accounts (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeImageRiskLevelStatisticRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageRiskLevelStatisticRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageRiskLevelStatisticRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageRiskLevelStatisticRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageRiskLevelStatisticRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageRiskLevelStatisticRequest) Validate() error {
	return dara.Validate(s)
}
