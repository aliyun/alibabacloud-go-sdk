// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryDedicatedBlockStorageClusterInventoryDataRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *QueryDedicatedBlockStorageClusterInventoryDataRequest
	GetClientToken() *string
	SetDbscId(v string) *QueryDedicatedBlockStorageClusterInventoryDataRequest
	GetDbscId() *string
	SetEndTime(v int64) *QueryDedicatedBlockStorageClusterInventoryDataRequest
	GetEndTime() *int64
	SetPeriod(v int32) *QueryDedicatedBlockStorageClusterInventoryDataRequest
	GetPeriod() *int32
	SetRegionId(v string) *QueryDedicatedBlockStorageClusterInventoryDataRequest
	GetRegionId() *string
	SetStartTime(v int64) *QueryDedicatedBlockStorageClusterInventoryDataRequest
	GetStartTime() *int64
}

type QueryDedicatedBlockStorageClusterInventoryDataRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must ensure that it is unique among different requests. The client token can contain only ASCII characters and cannot exceed 64 characters in length. For more information, see [How to ensure idempotence](https://help.aliyun.com/document_detail/25693.html).
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-42665544****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The ID of the dedicated block storage cluster.
	//
	// This ID is generated when you call the CreateDedicatedBlockStorageCluster operation to create a dedicated block storage cluster. You can call the DescribeDedicatedBlockStorageClusters operation to query the created clusters and their IDs.
	//
	// > A dedicated block storage cluster is a block storage service that is physically isolated from other public cloud block storage clusters. The owner has exclusive access to all resources in the cluster. You are billed based on the subscription duration when you create a cluster. The minimum capacity is 61,440 GiB (60 TiB), and the minimum subscription duration is six months. Plan your resources and costs in advance.
	//
	// This parameter is required.
	//
	// example:
	//
	// dbsc-xxx
	DbscId *string `json:"DbscId,omitempty" xml:"DbscId,omitempty"`
	// The end time of the query. The value is a UNIX timestamp in seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1606403800
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The interval between returned data points. Unit: seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 60
	Period *int32 `json:"Period,omitempty" xml:"Period,omitempty"`
	// The region ID of the dedicated block storage cluster. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/25609.html) operation to query the most recent region list.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shenzhen
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The start time of the query. The value is a UNIX timestamp in seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1606303800
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s QueryDedicatedBlockStorageClusterInventoryDataRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryDedicatedBlockStorageClusterInventoryDataRequest) GoString() string {
	return s.String()
}

func (s *QueryDedicatedBlockStorageClusterInventoryDataRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *QueryDedicatedBlockStorageClusterInventoryDataRequest) GetDbscId() *string {
	return s.DbscId
}

func (s *QueryDedicatedBlockStorageClusterInventoryDataRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *QueryDedicatedBlockStorageClusterInventoryDataRequest) GetPeriod() *int32 {
	return s.Period
}

func (s *QueryDedicatedBlockStorageClusterInventoryDataRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *QueryDedicatedBlockStorageClusterInventoryDataRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *QueryDedicatedBlockStorageClusterInventoryDataRequest) SetClientToken(v string) *QueryDedicatedBlockStorageClusterInventoryDataRequest {
	s.ClientToken = &v
	return s
}

func (s *QueryDedicatedBlockStorageClusterInventoryDataRequest) SetDbscId(v string) *QueryDedicatedBlockStorageClusterInventoryDataRequest {
	s.DbscId = &v
	return s
}

func (s *QueryDedicatedBlockStorageClusterInventoryDataRequest) SetEndTime(v int64) *QueryDedicatedBlockStorageClusterInventoryDataRequest {
	s.EndTime = &v
	return s
}

func (s *QueryDedicatedBlockStorageClusterInventoryDataRequest) SetPeriod(v int32) *QueryDedicatedBlockStorageClusterInventoryDataRequest {
	s.Period = &v
	return s
}

func (s *QueryDedicatedBlockStorageClusterInventoryDataRequest) SetRegionId(v string) *QueryDedicatedBlockStorageClusterInventoryDataRequest {
	s.RegionId = &v
	return s
}

func (s *QueryDedicatedBlockStorageClusterInventoryDataRequest) SetStartTime(v int64) *QueryDedicatedBlockStorageClusterInventoryDataRequest {
	s.StartTime = &v
	return s
}

func (s *QueryDedicatedBlockStorageClusterInventoryDataRequest) Validate() error {
	return dara.Validate(s)
}
