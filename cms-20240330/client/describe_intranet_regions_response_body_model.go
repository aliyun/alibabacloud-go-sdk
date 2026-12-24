// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIntranetRegionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMessage(v string) *DescribeIntranetRegionsResponseBody
	GetMessage() *string
	SetRegions(v []*DescribeIntranetRegionsResponseBodyRegions) *DescribeIntranetRegionsResponseBody
	GetRegions() []*DescribeIntranetRegionsResponseBodyRegions
	SetRequestId(v string) *DescribeIntranetRegionsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeIntranetRegionsResponseBody
	GetSuccess() *bool
}

type DescribeIntranetRegionsResponseBody struct {
	// The result message of the region query.
	//
	// example:
	//
	// successful
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The list of regions that support internal network probing.
	Regions []*DescribeIntranetRegionsResponseBodyRegions `json:"regions,omitempty" xml:"regions,omitempty" type:"Repeated"`
	// Id of the request
	//
	// example:
	//
	// 12A3B4C5-6789-4D0E-9ABC-12DE3F456A7B
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the region query is successful. A value of `true` indicates success, and `false` indicates failure.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s DescribeIntranetRegionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeIntranetRegionsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeIntranetRegionsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeIntranetRegionsResponseBody) GetRegions() []*DescribeIntranetRegionsResponseBodyRegions {
	return s.Regions
}

func (s *DescribeIntranetRegionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeIntranetRegionsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeIntranetRegionsResponseBody) SetMessage(v string) *DescribeIntranetRegionsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeIntranetRegionsResponseBody) SetRegions(v []*DescribeIntranetRegionsResponseBodyRegions) *DescribeIntranetRegionsResponseBody {
	s.Regions = v
	return s
}

func (s *DescribeIntranetRegionsResponseBody) SetRequestId(v string) *DescribeIntranetRegionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeIntranetRegionsResponseBody) SetSuccess(v bool) *DescribeIntranetRegionsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeIntranetRegionsResponseBody) Validate() error {
	if s.Regions != nil {
		for _, item := range s.Regions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeIntranetRegionsResponseBodyRegions struct {
	// The display name of the region, which is the configured Chinese name for the region.
	//
	// example:
	//
	// 柔佛州
	RegionCN *string `json:"regionCN,omitempty" xml:"regionCN,omitempty"`
	// The ID of the region that supports internal network probing.
	//
	// example:
	//
	// ap-southeast-8
	RegionEN *string `json:"regionEN,omitempty" xml:"regionEN,omitempty"`
}

func (s DescribeIntranetRegionsResponseBodyRegions) String() string {
	return dara.Prettify(s)
}

func (s DescribeIntranetRegionsResponseBodyRegions) GoString() string {
	return s.String()
}

func (s *DescribeIntranetRegionsResponseBodyRegions) GetRegionCN() *string {
	return s.RegionCN
}

func (s *DescribeIntranetRegionsResponseBodyRegions) GetRegionEN() *string {
	return s.RegionEN
}

func (s *DescribeIntranetRegionsResponseBodyRegions) SetRegionCN(v string) *DescribeIntranetRegionsResponseBodyRegions {
	s.RegionCN = &v
	return s
}

func (s *DescribeIntranetRegionsResponseBodyRegions) SetRegionEN(v string) *DescribeIntranetRegionsResponseBodyRegions {
	s.RegionEN = &v
	return s
}

func (s *DescribeIntranetRegionsResponseBodyRegions) Validate() error {
	return dara.Validate(s)
}
