// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUdmSnapshotsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDiskId(v string) *DescribeUdmSnapshotsShrinkRequest
	GetDiskId() *string
	SetEndTime(v int64) *DescribeUdmSnapshotsShrinkRequest
	GetEndTime() *int64
	SetInstanceId(v string) *DescribeUdmSnapshotsShrinkRequest
	GetInstanceId() *string
	SetJobId(v string) *DescribeUdmSnapshotsShrinkRequest
	GetJobId() *string
	SetSnapshotIdsShrink(v string) *DescribeUdmSnapshotsShrinkRequest
	GetSnapshotIdsShrink() *string
	SetSourceType(v string) *DescribeUdmSnapshotsShrinkRequest
	GetSourceType() *string
	SetStartTime(v int64) *DescribeUdmSnapshotsShrinkRequest
	GetStartTime() *int64
	SetUdmRegionId(v string) *DescribeUdmSnapshotsShrinkRequest
	GetUdmRegionId() *string
}

type DescribeUdmSnapshotsShrinkRequest struct {
	// The ID of the cloud disk.
	//
	// example:
	//
	// d-bp1560750pclffpzxy70
	DiskId *string `json:"DiskId,omitempty" xml:"DiskId,omitempty"`
	// The end time of the query. The value is a UNIX timestamp in seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1643092168
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The ECS instance ID.
	//
	// example:
	//
	// i-bp18x2k7sw925ir7ofh8
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The ID of the backup job.
	//
	// example:
	//
	// job-*********************
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// Deprecated
	//
	// The list of snapshot IDs. This parameter takes effect as a list of strings. Pass it in JSON array format, such as ["s-xxx1","s-xxx2"]. Passing it in object format returns a BadRequest error. Use JobId or InstanceId to filter and query snapshots.
	//
	// example:
	//
	// ["s-0xi5wj5*****v3j3bh2gj5","s-0xi5wj5*****v3j3bh2gj6"]
	SnapshotIdsShrink *string `json:"SnapshotIds,omitempty" xml:"SnapshotIds,omitempty"`
	// The data source type. Valid values:
	//
	// - **UDM_ECS**: Instance backup.
	//
	// - **UDM_ECS_DISK**: Cloud disk subtask for instance backup.
	//
	// - **UDM_DISK**: Cloud disk backup.
	//
	// This parameter is required.
	//
	// example:
	//
	// UDM_ECS
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The start time of the query. The value is a UNIX timestamp in seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1642057551
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The region ID of the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	UdmRegionId *string `json:"UdmRegionId,omitempty" xml:"UdmRegionId,omitempty"`
}

func (s DescribeUdmSnapshotsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeUdmSnapshotsShrinkRequest) GoString() string {
	return s.String()
}

func (s *DescribeUdmSnapshotsShrinkRequest) GetDiskId() *string {
	return s.DiskId
}

func (s *DescribeUdmSnapshotsShrinkRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeUdmSnapshotsShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeUdmSnapshotsShrinkRequest) GetJobId() *string {
	return s.JobId
}

func (s *DescribeUdmSnapshotsShrinkRequest) GetSnapshotIdsShrink() *string {
	return s.SnapshotIdsShrink
}

func (s *DescribeUdmSnapshotsShrinkRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *DescribeUdmSnapshotsShrinkRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeUdmSnapshotsShrinkRequest) GetUdmRegionId() *string {
	return s.UdmRegionId
}

func (s *DescribeUdmSnapshotsShrinkRequest) SetDiskId(v string) *DescribeUdmSnapshotsShrinkRequest {
	s.DiskId = &v
	return s
}

func (s *DescribeUdmSnapshotsShrinkRequest) SetEndTime(v int64) *DescribeUdmSnapshotsShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeUdmSnapshotsShrinkRequest) SetInstanceId(v string) *DescribeUdmSnapshotsShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeUdmSnapshotsShrinkRequest) SetJobId(v string) *DescribeUdmSnapshotsShrinkRequest {
	s.JobId = &v
	return s
}

func (s *DescribeUdmSnapshotsShrinkRequest) SetSnapshotIdsShrink(v string) *DescribeUdmSnapshotsShrinkRequest {
	s.SnapshotIdsShrink = &v
	return s
}

func (s *DescribeUdmSnapshotsShrinkRequest) SetSourceType(v string) *DescribeUdmSnapshotsShrinkRequest {
	s.SourceType = &v
	return s
}

func (s *DescribeUdmSnapshotsShrinkRequest) SetStartTime(v int64) *DescribeUdmSnapshotsShrinkRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeUdmSnapshotsShrinkRequest) SetUdmRegionId(v string) *DescribeUdmSnapshotsShrinkRequest {
	s.UdmRegionId = &v
	return s
}

func (s *DescribeUdmSnapshotsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
