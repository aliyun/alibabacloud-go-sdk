// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUserSlsProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *DescribeUserSlsProjectRequest
	GetRegionId() *string
	SetSlsRegionId(v string) *DescribeUserSlsProjectRequest
	GetSlsRegionId() *string
}

type DescribeUserSlsProjectRequest struct {
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the Simple Log Service (SLS) region where the project to query is located.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	SlsRegionId *string `json:"SlsRegionId,omitempty" xml:"SlsRegionId,omitempty"`
}

func (s DescribeUserSlsProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeUserSlsProjectRequest) GoString() string {
	return s.String()
}

func (s *DescribeUserSlsProjectRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeUserSlsProjectRequest) GetSlsRegionId() *string {
	return s.SlsRegionId
}

func (s *DescribeUserSlsProjectRequest) SetRegionId(v string) *DescribeUserSlsProjectRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeUserSlsProjectRequest) SetSlsRegionId(v string) *DescribeUserSlsProjectRequest {
	s.SlsRegionId = &v
	return s
}

func (s *DescribeUserSlsProjectRequest) Validate() error {
	return dara.Validate(s)
}
