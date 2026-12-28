// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVulTargetStatisticsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeVulTargetStatisticsResponseBody
	GetCurrentPage() *int32
	SetPageSize(v int32) *DescribeVulTargetStatisticsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeVulTargetStatisticsResponseBody
	GetRequestId() *string
	SetTargetStats(v []*DescribeVulTargetStatisticsResponseBodyTargetStats) *DescribeVulTargetStatisticsResponseBody
	GetTargetStats() []*DescribeVulTargetStatisticsResponseBodyTargetStats
	SetTotalCount(v int32) *DescribeVulTargetStatisticsResponseBody
	GetTotalCount() *int32
}

type DescribeVulTargetStatisticsResponseBody struct {
	// The page number of the current page in a paging query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The maximum number of entries returned per page in a paging query.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 23AD0BD2-8771-5647-819E-6BA51E212F80
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The statistical results of the vulnerability configurations.
	TargetStats []*DescribeVulTargetStatisticsResponseBodyTargetStats `json:"TargetStats,omitempty" xml:"TargetStats,omitempty" type:"Repeated"`
	// The total number of entries returned.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeVulTargetStatisticsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulTargetStatisticsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeVulTargetStatisticsResponseBody) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeVulTargetStatisticsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeVulTargetStatisticsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeVulTargetStatisticsResponseBody) GetTargetStats() []*DescribeVulTargetStatisticsResponseBodyTargetStats {
	return s.TargetStats
}

func (s *DescribeVulTargetStatisticsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeVulTargetStatisticsResponseBody) SetCurrentPage(v int32) *DescribeVulTargetStatisticsResponseBody {
	s.CurrentPage = &v
	return s
}

func (s *DescribeVulTargetStatisticsResponseBody) SetPageSize(v int32) *DescribeVulTargetStatisticsResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeVulTargetStatisticsResponseBody) SetRequestId(v string) *DescribeVulTargetStatisticsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeVulTargetStatisticsResponseBody) SetTargetStats(v []*DescribeVulTargetStatisticsResponseBodyTargetStats) *DescribeVulTargetStatisticsResponseBody {
	s.TargetStats = v
	return s
}

func (s *DescribeVulTargetStatisticsResponseBody) SetTotalCount(v int32) *DescribeVulTargetStatisticsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeVulTargetStatisticsResponseBody) Validate() error {
	if s.TargetStats != nil {
		for _, item := range s.TargetStats {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeVulTargetStatisticsResponseBodyTargetStats struct {
	// The list of target servers for the assets.
	Targets []*DescribeVulTargetStatisticsResponseBodyTargetStatsTargets `json:"Targets,omitempty" xml:"Targets,omitempty" type:"Repeated"`
	// The total number of queried assets.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The number of servers to which the configuration applies.
	//
	// example:
	//
	// 1
	UuidCount *int32 `json:"UuidCount,omitempty" xml:"UuidCount,omitempty"`
	// The type of the vulnerability to query. Valid values:
	//
	// - cve: Linux vulnerability
	//
	// - sys: Windows vulnerability
	//
	// - cms: Web-CMS vulnerability
	//
	// - emg: Emergency vulnerability
	//
	// example:
	//
	// cve
	VulType *string `json:"VulType,omitempty" xml:"VulType,omitempty"`
}

func (s DescribeVulTargetStatisticsResponseBodyTargetStats) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulTargetStatisticsResponseBodyTargetStats) GoString() string {
	return s.String()
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStats) GetTargets() []*DescribeVulTargetStatisticsResponseBodyTargetStatsTargets {
	return s.Targets
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStats) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStats) GetUuidCount() *int32 {
	return s.UuidCount
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStats) GetVulType() *string {
	return s.VulType
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStats) SetTargets(v []*DescribeVulTargetStatisticsResponseBodyTargetStatsTargets) *DescribeVulTargetStatisticsResponseBodyTargetStats {
	s.Targets = v
	return s
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStats) SetTotalCount(v int32) *DescribeVulTargetStatisticsResponseBodyTargetStats {
	s.TotalCount = &v
	return s
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStats) SetUuidCount(v int32) *DescribeVulTargetStatisticsResponseBodyTargetStats {
	s.UuidCount = &v
	return s
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStats) SetVulType(v string) *DescribeVulTargetStatisticsResponseBodyTargetStats {
	s.VulType = &v
	return s
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStats) Validate() error {
	if s.Targets != nil {
		for _, item := range s.Targets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeVulTargetStatisticsResponseBodyTargetStatsTargets struct {
	// The configuration application type. Valid values:
	//
	// - **add**: Applies to the server.
	//
	// - **del**: Does not apply to the server.
	//
	// example:
	//
	// add
	Flag *string `json:"Flag,omitempty" xml:"Flag,omitempty"`
	// The group ID or UUID of the asset to which the configuration applies.
	//
	// example:
	//
	// 0011ea53-738c-4bff-93be-ce6a1cc9****
	Target *string `json:"Target,omitempty" xml:"Target,omitempty"`
	// The target type. Valid values:
	//
	// - **uuid**: asset
	//
	// - **groupId**: server group
	//
	// example:
	//
	// uuid
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
}

func (s DescribeVulTargetStatisticsResponseBodyTargetStatsTargets) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulTargetStatisticsResponseBodyTargetStatsTargets) GoString() string {
	return s.String()
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStatsTargets) GetFlag() *string {
	return s.Flag
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStatsTargets) GetTarget() *string {
	return s.Target
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStatsTargets) GetTargetType() *string {
	return s.TargetType
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStatsTargets) SetFlag(v string) *DescribeVulTargetStatisticsResponseBodyTargetStatsTargets {
	s.Flag = &v
	return s
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStatsTargets) SetTarget(v string) *DescribeVulTargetStatisticsResponseBodyTargetStatsTargets {
	s.Target = &v
	return s
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStatsTargets) SetTargetType(v string) *DescribeVulTargetStatisticsResponseBodyTargetStatsTargets {
	s.TargetType = &v
	return s
}

func (s *DescribeVulTargetStatisticsResponseBodyTargetStatsTargets) Validate() error {
	return dara.Validate(s)
}
