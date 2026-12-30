// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeComputeResourceUsageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DescribeComputeResourceUsageRequest
	GetDBClusterId() *string
	SetEndTime(v string) *DescribeComputeResourceUsageRequest
	GetEndTime() *string
	SetResourceGroupName(v string) *DescribeComputeResourceUsageRequest
	GetResourceGroupName() *string
	SetStartTime(v string) *DescribeComputeResourceUsageRequest
	GetStartTime() *string
}

type DescribeComputeResourceUsageRequest struct {
	// The cluster ID.
	//
	// > You can call the [DescribeDBClusters](https://help.aliyun.com/document_detail/129857.html) operation to query the details of all AnalyticDB for MySQL clusters in a specified region, including the cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// am-bp1xxxxxxxx47
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The end time of the query. Format: <i>yyyy-MM-ddTHH:mm:ssZ</i> (UTC time).
	//
	// This parameter is required.
	//
	// example:
	//
	// 2023-02-05T03:45:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The name of the resource group.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	ResourceGroupName *string `json:"ResourceGroupName,omitempty" xml:"ResourceGroupName,omitempty"`
	// The start time of the query. Format: yyyy-MM-ddTHH:mm:ssZ (UTC time).
	//
	// This parameter is required.
	//
	// example:
	//
	// 2023-02-04T03:45:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeComputeResourceUsageRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeComputeResourceUsageRequest) GoString() string {
	return s.String()
}

func (s *DescribeComputeResourceUsageRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribeComputeResourceUsageRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeComputeResourceUsageRequest) GetResourceGroupName() *string {
	return s.ResourceGroupName
}

func (s *DescribeComputeResourceUsageRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeComputeResourceUsageRequest) SetDBClusterId(v string) *DescribeComputeResourceUsageRequest {
	s.DBClusterId = &v
	return s
}

func (s *DescribeComputeResourceUsageRequest) SetEndTime(v string) *DescribeComputeResourceUsageRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeComputeResourceUsageRequest) SetResourceGroupName(v string) *DescribeComputeResourceUsageRequest {
	s.ResourceGroupName = &v
	return s
}

func (s *DescribeComputeResourceUsageRequest) SetStartTime(v string) *DescribeComputeResourceUsageRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeComputeResourceUsageRequest) Validate() error {
	return dara.Validate(s)
}
