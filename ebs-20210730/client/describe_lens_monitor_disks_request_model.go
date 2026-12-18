// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLensMonitorDisksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDiskCategory(v string) *DescribeLensMonitorDisksRequest
	GetDiskCategory() *string
	SetDiskIdPattern(v string) *DescribeLensMonitorDisksRequest
	GetDiskIdPattern() *string
	SetDiskIds(v []*string) *DescribeLensMonitorDisksRequest
	GetDiskIds() []*string
	SetEcsInstanceId(v string) *DescribeLensMonitorDisksRequest
	GetEcsInstanceId() *string
	SetLensTags(v []*string) *DescribeLensMonitorDisksRequest
	GetLensTags() []*string
	SetMaxResults(v int32) *DescribeLensMonitorDisksRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeLensMonitorDisksRequest
	GetNextToken() *string
	SetRegionId(v string) *DescribeLensMonitorDisksRequest
	GetRegionId() *string
}

type DescribeLensMonitorDisksRequest struct {
	// The cloud disk category. Valid values:
	//
	// - cloud: Basic cloud disk.
	//
	// - cloud_efficiency: Ultra disk.
	//
	// - cloud_ssd: Standard SSD.
	//
	// - cloud_essd: ESSD.
	//
	// - cloud_auto: ESSD AutoPL.
	//
	// - cloud_essd_entry: ESSD Entry.
	//
	// example:
	//
	// cloud_auto
	DiskCategory *string `json:"DiskCategory,omitempty" xml:"DiskCategory,omitempty"`
	// The regular expression used to fuzzy match and filter cloud disk IDs.
	//
	// example:
	//
	// d-cd40hxfu0v*
	DiskIdPattern *string `json:"DiskIdPattern,omitempty" xml:"DiskIdPattern,omitempty"`
	// The IDs of the cloud disks.
	//
	// example:
	//
	// ["d-cd40hxfu0v*****"]
	DiskIds []*string `json:"DiskIds,omitempty" xml:"DiskIds,omitempty" type:"Repeated"`
	// The ECS instance ID.
	//
	// example:
	//
	// i-2zedroc0yv8z19ubnyos
	EcsInstanceId *string `json:"EcsInstanceId,omitempty" xml:"EcsInstanceId,omitempty"`
	// The list of cloud disk event tags, which are used to filter cloud disks that have experienced these event types within the last 24 hours. Valid values:
	//
	// - NoSnapshot: Data protection.
	//
	// - BurstIOTriggered: I/O burst.
	//
	// - CostOptimizationNeeded: Cost optimization.
	//
	// - DiskSpecNotMatchedWithInstance: Mismatch between instance and cloud disk specifications.
	//
	// - DiskIONo4kAligned: Non-4K aligned I/O.
	//
	// - DiskIOHang: I/O hang.
	//
	// - InstanceIOPSExceedInstanceMaxLimit: Instance IOPS reached the upper limit.
	//
	// - InstanceBPSExceedInstanceMaxLimit: Instance BPS reached the upper limit.
	//
	// - DiskIOPSExceedInstanceMaxLimit: Cloud disk IOPS reached the instance upper limit.
	//
	// - DiskBPSExceedInstanceMaxLimit: Cloud disk BPS reached the instance upper limit.
	//
	// - DiskIOPSExceedDiskMaxLimit: Cloud disk IOPS reached the cloud disk upper limit.
	//
	// - DiskBPSExceedDiskMaxLimit: Cloud disk BPS reached the cloud disk upper limit.
	LensTags []*string `json:"LensTags,omitempty" xml:"LensTags,omitempty" type:"Repeated"`
	// The maximum number of entries per page for a paged query. Maximum value: 100.
	//
	// Default value:
	//
	// - 10.
	//
	// - 100 if the specified value is greater than 100.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. Set the value to the NextToken value returned from the previous API call.
	//
	// example:
	//
	// caeba0bbb2be03f84eb48b699f0a****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The region ID. You can call the DescribeRegions operation to query the list of regions supported by EBS Lens.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeLensMonitorDisksRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeLensMonitorDisksRequest) GoString() string {
	return s.String()
}

func (s *DescribeLensMonitorDisksRequest) GetDiskCategory() *string {
	return s.DiskCategory
}

func (s *DescribeLensMonitorDisksRequest) GetDiskIdPattern() *string {
	return s.DiskIdPattern
}

func (s *DescribeLensMonitorDisksRequest) GetDiskIds() []*string {
	return s.DiskIds
}

func (s *DescribeLensMonitorDisksRequest) GetEcsInstanceId() *string {
	return s.EcsInstanceId
}

func (s *DescribeLensMonitorDisksRequest) GetLensTags() []*string {
	return s.LensTags
}

func (s *DescribeLensMonitorDisksRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeLensMonitorDisksRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeLensMonitorDisksRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeLensMonitorDisksRequest) SetDiskCategory(v string) *DescribeLensMonitorDisksRequest {
	s.DiskCategory = &v
	return s
}

func (s *DescribeLensMonitorDisksRequest) SetDiskIdPattern(v string) *DescribeLensMonitorDisksRequest {
	s.DiskIdPattern = &v
	return s
}

func (s *DescribeLensMonitorDisksRequest) SetDiskIds(v []*string) *DescribeLensMonitorDisksRequest {
	s.DiskIds = v
	return s
}

func (s *DescribeLensMonitorDisksRequest) SetEcsInstanceId(v string) *DescribeLensMonitorDisksRequest {
	s.EcsInstanceId = &v
	return s
}

func (s *DescribeLensMonitorDisksRequest) SetLensTags(v []*string) *DescribeLensMonitorDisksRequest {
	s.LensTags = v
	return s
}

func (s *DescribeLensMonitorDisksRequest) SetMaxResults(v int32) *DescribeLensMonitorDisksRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeLensMonitorDisksRequest) SetNextToken(v string) *DescribeLensMonitorDisksRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeLensMonitorDisksRequest) SetRegionId(v string) *DescribeLensMonitorDisksRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeLensMonitorDisksRequest) Validate() error {
	return dara.Validate(s)
}
