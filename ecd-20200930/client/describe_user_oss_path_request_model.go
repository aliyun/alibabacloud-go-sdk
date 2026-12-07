// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUserOssPathRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *DescribeUserOssPathRequest
	GetRegionId() *string
}

type DescribeUserOssPathRequest struct {
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeUserOssPathRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeUserOssPathRequest) GoString() string {
	return s.String()
}

func (s *DescribeUserOssPathRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeUserOssPathRequest) SetRegionId(v string) *DescribeUserOssPathRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeUserOssPathRequest) Validate() error {
	return dara.Validate(s)
}
