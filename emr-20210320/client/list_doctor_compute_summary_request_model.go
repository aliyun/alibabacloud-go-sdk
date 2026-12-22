// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDoctorComputeSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *ListDoctorComputeSummaryRequest
	GetClusterId() *string
	SetComponentTypes(v []*string) *ListDoctorComputeSummaryRequest
	GetComponentTypes() []*string
	SetDateTime(v string) *ListDoctorComputeSummaryRequest
	GetDateTime() *string
	SetMaxResults(v int32) *ListDoctorComputeSummaryRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListDoctorComputeSummaryRequest
	GetNextToken() *string
	SetOrderBy(v string) *ListDoctorComputeSummaryRequest
	GetOrderBy() *string
	SetOrderType(v string) *ListDoctorComputeSummaryRequest
	GetOrderType() *string
	SetRegionId(v string) *ListDoctorComputeSummaryRequest
	GetRegionId() *string
}

type ListDoctorComputeSummaryRequest struct {
	// The cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// c-b933c5aac8fe****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The type of resource to filter. Valid values:
	//
	// - engine: Filters results by engine type.
	//
	// - queue: Filters results by queue.
	//
	// - cluster: Displays results for the entire cluster.
	//
	// If you do not specify this parameter, the information about the entire cluster is displayed by default. Only a single resource type is supported. If you specify multiple resource types, only the first one takes effect.
	//
	// example:
	//
	// ["queue"]
	ComponentTypes []*string `json:"ComponentTypes,omitempty" xml:"ComponentTypes,omitempty" type:"Repeated"`
	// The date and time in ISO 8601 format. Example: 2023-01-01 represents January 1, 2023.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2023-01-01
	DateTime *string `json:"DateTime,omitempty" xml:"DateTime,omitempty"`
	// The maximum number of records to return in a single request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token that indicates the position from which to start reading.
	//
	// example:
	//
	// DD6B1B2A-5837-5237-ABE4-FF0C89568980
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The sort field. Valid values:
	//
	// 1. vcoreSeconds: The total CPU usage of the resource.
	//
	// 2. memSeconds: The total memory usage of the resource.
	//
	// 3. vcoreUtilization: The average CPU utilization of the resource. This is equivalent to %CPU in Linux Top.
	//
	// 4. memUtilization: The average memory utilization of the resource.
	//
	// 5. vcoreSecondsDayGrowthRatio: The day-over-day growth ratio of the total CPU usage of the resource.
	//
	// 6. memSecondsDayGrowthRatio: The day-over-day growth ratio of the total memory usage of the resource.
	//
	// 7. readSize: The total amount of data read from the file system by the resource.
	//
	// 8. writeSize: The total amount of data written to the file system by the resource.
	//
	// 9. healthyJobCount: The total number of healthy jobs.
	//
	// 10. subHealthyJobCount: The total number of sub-healthy jobs.
	//
	// 11. unhealthyJobCount: The total number of unhealthy jobs.
	//
	// 12. needAttentionJobCount: The total number of jobs that require attention.
	//
	// 13. score: The resource job score.
	//
	// 14. scoreDayGrowthRatio: The day-over-day growth ratio of the resource job score.
	//
	// example:
	//
	// score
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The sort order. Valid values:
	//
	// - ASC: ascending order
	//
	// - DESC: descending order
	//
	// example:
	//
	// ASC
	OrderType *string `json:"OrderType,omitempty" xml:"OrderType,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ListDoctorComputeSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDoctorComputeSummaryRequest) GoString() string {
	return s.String()
}

func (s *ListDoctorComputeSummaryRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *ListDoctorComputeSummaryRequest) GetComponentTypes() []*string {
	return s.ComponentTypes
}

func (s *ListDoctorComputeSummaryRequest) GetDateTime() *string {
	return s.DateTime
}

func (s *ListDoctorComputeSummaryRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDoctorComputeSummaryRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDoctorComputeSummaryRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListDoctorComputeSummaryRequest) GetOrderType() *string {
	return s.OrderType
}

func (s *ListDoctorComputeSummaryRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListDoctorComputeSummaryRequest) SetClusterId(v string) *ListDoctorComputeSummaryRequest {
	s.ClusterId = &v
	return s
}

func (s *ListDoctorComputeSummaryRequest) SetComponentTypes(v []*string) *ListDoctorComputeSummaryRequest {
	s.ComponentTypes = v
	return s
}

func (s *ListDoctorComputeSummaryRequest) SetDateTime(v string) *ListDoctorComputeSummaryRequest {
	s.DateTime = &v
	return s
}

func (s *ListDoctorComputeSummaryRequest) SetMaxResults(v int32) *ListDoctorComputeSummaryRequest {
	s.MaxResults = &v
	return s
}

func (s *ListDoctorComputeSummaryRequest) SetNextToken(v string) *ListDoctorComputeSummaryRequest {
	s.NextToken = &v
	return s
}

func (s *ListDoctorComputeSummaryRequest) SetOrderBy(v string) *ListDoctorComputeSummaryRequest {
	s.OrderBy = &v
	return s
}

func (s *ListDoctorComputeSummaryRequest) SetOrderType(v string) *ListDoctorComputeSummaryRequest {
	s.OrderType = &v
	return s
}

func (s *ListDoctorComputeSummaryRequest) SetRegionId(v string) *ListDoctorComputeSummaryRequest {
	s.RegionId = &v
	return s
}

func (s *ListDoctorComputeSummaryRequest) Validate() error {
	return dara.Validate(s)
}
