// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeOpenSearchTopologyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceName(v string) *DescribeOpenSearchTopologyRequest
	GetDBInstanceName() *string
	SetEndTime(v string) *DescribeOpenSearchTopologyRequest
	GetEndTime() *string
	SetRegionId(v string) *DescribeOpenSearchTopologyRequest
	GetRegionId() *string
	SetStartTime(v string) *DescribeOpenSearchTopologyRequest
	GetStartTime() *string
}

type DescribeOpenSearchTopologyRequest struct {
	// The ID of the Search instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// pxs-bjr1a2b3c4d5e6
	DBInstanceName *string `json:"DBInstanceName,omitempty" xml:"DBInstanceName,omitempty"`
	// The end time for the historical topology query. Specify this parameter together with StartTime, and ensure it is later than StartTime. Use UTC time in the yyyy-MM-ddTHH:mm:ssZ format. Seconds can be omitted.
	//
	// example:
	//
	// 2026-10-26T02:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The region ID of the Search instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The start time for the historical topology query. Specify this parameter together with EndTime, and ensure it is earlier than EndTime. Use UTC time in the yyyy-MM-ddTHH:mm:ssZ format. Seconds can be omitted.
	//
	// example:
	//
	// 2026-10-26T01:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeOpenSearchTopologyRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeOpenSearchTopologyRequest) GoString() string {
	return s.String()
}

func (s *DescribeOpenSearchTopologyRequest) GetDBInstanceName() *string {
	return s.DBInstanceName
}

func (s *DescribeOpenSearchTopologyRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeOpenSearchTopologyRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeOpenSearchTopologyRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeOpenSearchTopologyRequest) SetDBInstanceName(v string) *DescribeOpenSearchTopologyRequest {
	s.DBInstanceName = &v
	return s
}

func (s *DescribeOpenSearchTopologyRequest) SetEndTime(v string) *DescribeOpenSearchTopologyRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeOpenSearchTopologyRequest) SetRegionId(v string) *DescribeOpenSearchTopologyRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeOpenSearchTopologyRequest) SetStartTime(v string) *DescribeOpenSearchTopologyRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeOpenSearchTopologyRequest) Validate() error {
	return dara.Validate(s)
}
