// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDesktopStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDesktopId(v string) *DescribeDesktopStatusRequest
	GetDesktopId() *string
	SetRegionId(v string) *DescribeDesktopStatusRequest
	GetRegionId() *string
}

type DescribeDesktopStatusRequest struct {
	// The cloud desktop ID.
	//
	// example:
	//
	// ecd-gx2x1dhsmucyy****
	DesktopId *string `json:"DesktopId,omitempty" xml:"DesktopId,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeDesktopStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDesktopStatusRequest) GoString() string {
	return s.String()
}

func (s *DescribeDesktopStatusRequest) GetDesktopId() *string {
	return s.DesktopId
}

func (s *DescribeDesktopStatusRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeDesktopStatusRequest) SetDesktopId(v string) *DescribeDesktopStatusRequest {
	s.DesktopId = &v
	return s
}

func (s *DescribeDesktopStatusRequest) SetRegionId(v string) *DescribeDesktopStatusRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeDesktopStatusRequest) Validate() error {
	return dara.Validate(s)
}
