// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeResourcePackageQuotaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *DescribeResourcePackageQuotaRequest
	GetRegionId() *string
}

type DescribeResourcePackageQuotaRequest struct {
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeResourcePackageQuotaRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeResourcePackageQuotaRequest) GoString() string {
	return s.String()
}

func (s *DescribeResourcePackageQuotaRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeResourcePackageQuotaRequest) SetRegionId(v string) *DescribeResourcePackageQuotaRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeResourcePackageQuotaRequest) Validate() error {
	return dara.Validate(s)
}
