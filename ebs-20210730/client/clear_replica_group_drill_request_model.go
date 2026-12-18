// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iClearReplicaGroupDrillRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDrillId(v string) *ClearReplicaGroupDrillRequest
	GetDrillId() *string
	SetGroupId(v string) *ClearReplicaGroupDrillRequest
	GetGroupId() *string
	SetRegionId(v string) *ClearReplicaGroupDrillRequest
	GetRegionId() *string
}

type ClearReplicaGroupDrillRequest struct {
	// The drill ID. You can call the [DescribeReplicaGroupDrills](https://help.aliyun.com/document_detail/2584481.html) operation to query the disaster recovery drills of replication pairs in the current region. A drill is created by calling the StartReplicaGroupDrill operation, which returns the drill ID in the response.
	//
	// This parameter is required.
	//
	// example:
	//
	// pg-drill-xxxx
	DrillId *string `json:"DrillId,omitempty" xml:"DrillId,omitempty"`
	// The replication group ID. You can call the [DescribeDiskReplicaGroups](https://help.aliyun.com/document_detail/426614.html) operation to query the list of asynchronous replication groups and obtain the replication group ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// pg-xxxx
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The region ID. You can call [DescribeRegions](https://help.aliyun.com/document_detail/354276.html) to query the regions that support asynchronous replication.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ClearReplicaGroupDrillRequest) String() string {
	return dara.Prettify(s)
}

func (s ClearReplicaGroupDrillRequest) GoString() string {
	return s.String()
}

func (s *ClearReplicaGroupDrillRequest) GetDrillId() *string {
	return s.DrillId
}

func (s *ClearReplicaGroupDrillRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *ClearReplicaGroupDrillRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ClearReplicaGroupDrillRequest) SetDrillId(v string) *ClearReplicaGroupDrillRequest {
	s.DrillId = &v
	return s
}

func (s *ClearReplicaGroupDrillRequest) SetGroupId(v string) *ClearReplicaGroupDrillRequest {
	s.GroupId = &v
	return s
}

func (s *ClearReplicaGroupDrillRequest) SetRegionId(v string) *ClearReplicaGroupDrillRequest {
	s.RegionId = &v
	return s
}

func (s *ClearReplicaGroupDrillRequest) Validate() error {
	return dara.Validate(s)
}
