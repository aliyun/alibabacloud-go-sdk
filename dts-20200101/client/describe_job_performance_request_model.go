// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeJobPerformanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDtsJobId(v string) *DescribeJobPerformanceRequest
	GetDtsJobId() *string
	SetEndTime(v int64) *DescribeJobPerformanceRequest
	GetEndTime() *int64
	SetFields(v string) *DescribeJobPerformanceRequest
	GetFields() *string
	SetJobId(v string) *DescribeJobPerformanceRequest
	GetJobId() *string
	SetRegionId(v string) *DescribeJobPerformanceRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeJobPerformanceRequest
	GetResourceGroupId() *string
	SetStartTime(v int64) *DescribeJobPerformanceRequest
	GetStartTime() *int64
	SetZeroEtlJob(v bool) *DescribeJobPerformanceRequest
	GetZeroEtlJob() *bool
}

type DescribeJobPerformanceRequest struct {
	// The ID of the data migration, data synchronization, or change tracking task.
	//
	// example:
	//
	// n99m9jx822k****
	DtsJobId *string `json:"DtsJobId,omitempty" xml:"DtsJobId,omitempty"`
	// The end time of the query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1741082583
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The metric scope.
	//
	// example:
	//
	// serverlessDu
	Fields *string `json:"Fields,omitempty" xml:"Fields,omitempty"`
	// The ID of the data migration, data synchronization, or change tracking task.
	//
	// This parameter is required.
	//
	// example:
	//
	// n99m9jx822k****
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The region ID. Specify this parameter to indicate the region where the instance resides. For more information, see the list of supported regions.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmzawhxxc****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The start time of the query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1741082583
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// Specifies whether the node is a seamless integration (Zero-ETL) node. Valid values:
	//
	// - true: Yes.
	//
	// - false: No.
	//
	// example:
	//
	// true
	ZeroEtlJob *bool `json:"ZeroEtlJob,omitempty" xml:"ZeroEtlJob,omitempty"`
}

func (s DescribeJobPerformanceRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeJobPerformanceRequest) GoString() string {
	return s.String()
}

func (s *DescribeJobPerformanceRequest) GetDtsJobId() *string {
	return s.DtsJobId
}

func (s *DescribeJobPerformanceRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeJobPerformanceRequest) GetFields() *string {
	return s.Fields
}

func (s *DescribeJobPerformanceRequest) GetJobId() *string {
	return s.JobId
}

func (s *DescribeJobPerformanceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeJobPerformanceRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeJobPerformanceRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeJobPerformanceRequest) GetZeroEtlJob() *bool {
	return s.ZeroEtlJob
}

func (s *DescribeJobPerformanceRequest) SetDtsJobId(v string) *DescribeJobPerformanceRequest {
	s.DtsJobId = &v
	return s
}

func (s *DescribeJobPerformanceRequest) SetEndTime(v int64) *DescribeJobPerformanceRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeJobPerformanceRequest) SetFields(v string) *DescribeJobPerformanceRequest {
	s.Fields = &v
	return s
}

func (s *DescribeJobPerformanceRequest) SetJobId(v string) *DescribeJobPerformanceRequest {
	s.JobId = &v
	return s
}

func (s *DescribeJobPerformanceRequest) SetRegionId(v string) *DescribeJobPerformanceRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeJobPerformanceRequest) SetResourceGroupId(v string) *DescribeJobPerformanceRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeJobPerformanceRequest) SetStartTime(v int64) *DescribeJobPerformanceRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeJobPerformanceRequest) SetZeroEtlJob(v bool) *DescribeJobPerformanceRequest {
	s.ZeroEtlJob = &v
	return s
}

func (s *DescribeJobPerformanceRequest) Validate() error {
	return dara.Validate(s)
}
