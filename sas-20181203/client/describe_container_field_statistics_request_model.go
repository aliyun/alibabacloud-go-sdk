// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeContainerFieldStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeContainerFieldStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeContainerFieldStatisticsRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeContainerFieldStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeContainerFieldStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeContainerFieldStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeContainerFieldStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeContainerFieldStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeContainerFieldStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
