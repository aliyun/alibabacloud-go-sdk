// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeClusterNetworkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v int64) *DescribeClusterNetworkRequest
	GetEndTime() *int64
	SetResourceDirectoryAccountId(v int64) *DescribeClusterNetworkRequest
	GetResourceDirectoryAccountId() *int64
	SetStartTime(v int64) *DescribeClusterNetworkRequest
	GetStartTime() *int64
}

type DescribeClusterNetworkRequest struct {
	// The end timestamp. Unit: milliseconds.
	//
	// > The difference between the start timestamp and end timestamp cannot exceed **7*	- days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1656038940435
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The ID of the member account in the resource folder (Alibaba Cloud account).
	//
	// >You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The start timestamp. Unit: milliseconds.
	//
	// > The difference between the start timestamp and end timestamp cannot exceed **7*	- days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1656038740435
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeClusterNetworkRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeClusterNetworkRequest) GoString() string {
	return s.String()
}

func (s *DescribeClusterNetworkRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeClusterNetworkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeClusterNetworkRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeClusterNetworkRequest) SetEndTime(v int64) *DescribeClusterNetworkRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeClusterNetworkRequest) SetResourceDirectoryAccountId(v int64) *DescribeClusterNetworkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeClusterNetworkRequest) SetStartTime(v int64) *DescribeClusterNetworkRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeClusterNetworkRequest) Validate() error {
	return dara.Validate(s)
}
