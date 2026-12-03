// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeEndUserApplyCoordinateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *DescribeEndUserApplyCoordinateRequest
	GetRegionId() *string
}

type DescribeEndUserApplyCoordinateRequest struct {
	// The region ID. You can call the [DescribeRegions](https://next.api.aliyun.com/document/ecd/2020-09-30/DescribeRegions) operation to query the list of regions supported by WUYING Workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeEndUserApplyCoordinateRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeEndUserApplyCoordinateRequest) GoString() string {
	return s.String()
}

func (s *DescribeEndUserApplyCoordinateRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeEndUserApplyCoordinateRequest) SetRegionId(v string) *DescribeEndUserApplyCoordinateRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeEndUserApplyCoordinateRequest) Validate() error {
	return dara.Validate(s)
}
