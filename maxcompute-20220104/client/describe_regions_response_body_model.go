// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRegionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*DescribeRegionsResponseBodyData) *DescribeRegionsResponseBody
	GetData() []*DescribeRegionsResponseBodyData
	SetRequestId(v string) *DescribeRegionsResponseBody
	GetRequestId() *string
}

type DescribeRegionsResponseBody struct {
	// The list of MaxCompute regions.
	Data []*DescribeRegionsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The request ID of the current call, which can be used to query request logs and troubleshoot exceptions.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DescribeRegionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeRegionsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeRegionsResponseBody) GetData() []*DescribeRegionsResponseBodyData {
	return s.Data
}

func (s *DescribeRegionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeRegionsResponseBody) SetData(v []*DescribeRegionsResponseBodyData) *DescribeRegionsResponseBody {
	s.Data = v
	return s
}

func (s *DescribeRegionsResponseBody) SetRequestId(v string) *DescribeRegionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeRegionsResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeRegionsResponseBodyData struct {
	// The English name of the region.
	//
	// example:
	//
	// China (Hangzhou)
	EnName *string `json:"enName,omitempty" xml:"enName,omitempty"`
	// The region name displayed in the requested language.
	//
	// example:
	//
	// China East 1 (Hangzhou)
	LocalName *string `json:"localName,omitempty" xml:"localName,omitempty"`
	// The MaxCompute endpoint of the region.
	//
	// example:
	//
	// maxcompute.cn-hangzhou.aliyuncs.com
	RegionEndpoint *string `json:"regionEndpoint,omitempty" xml:"regionEndpoint,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
}

func (s DescribeRegionsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeRegionsResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeRegionsResponseBodyData) GetEnName() *string {
	return s.EnName
}

func (s *DescribeRegionsResponseBodyData) GetLocalName() *string {
	return s.LocalName
}

func (s *DescribeRegionsResponseBodyData) GetRegionEndpoint() *string {
	return s.RegionEndpoint
}

func (s *DescribeRegionsResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeRegionsResponseBodyData) SetEnName(v string) *DescribeRegionsResponseBodyData {
	s.EnName = &v
	return s
}

func (s *DescribeRegionsResponseBodyData) SetLocalName(v string) *DescribeRegionsResponseBodyData {
	s.LocalName = &v
	return s
}

func (s *DescribeRegionsResponseBodyData) SetRegionEndpoint(v string) *DescribeRegionsResponseBodyData {
	s.RegionEndpoint = &v
	return s
}

func (s *DescribeRegionsResponseBodyData) SetRegionId(v string) *DescribeRegionsResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *DescribeRegionsResponseBodyData) Validate() error {
	return dara.Validate(s)
}
