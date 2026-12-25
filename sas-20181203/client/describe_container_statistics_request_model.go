// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeContainerStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *DescribeContainerStatisticsRequest
	GetClusterId() *string
	SetResourceDirectoryAccountId(v int64) *DescribeContainerStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeContainerStatisticsRequest struct {
	// The ID of the container cluster to query.
	//
	// > You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// Cccfd68c474454665ace07efce924****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The ID of the member accounts (Alibaba Cloud accounts) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeContainerStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeContainerStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeContainerStatisticsRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *DescribeContainerStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeContainerStatisticsRequest) SetClusterId(v string) *DescribeContainerStatisticsRequest {
	s.ClusterId = &v
	return s
}

func (s *DescribeContainerStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeContainerStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeContainerStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
