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
	Data []*DescribeRegionsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// example:
	//
	// 2C0699D3-4107-5A46-A4C4-E129A5967788
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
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
	Endpoints map[string]*DataEndpointsValue `json:"Endpoints,omitempty" xml:"Endpoints,omitempty"`
	// example:
	//
	// cn-hangzhou-center
	ManagementCenter *string `json:"ManagementCenter,omitempty" xml:"ManagementCenter,omitempty"`
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeRegionsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeRegionsResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeRegionsResponseBodyData) GetEndpoints() map[string]*DataEndpointsValue {
	return s.Endpoints
}

func (s *DescribeRegionsResponseBodyData) GetManagementCenter() *string {
	return s.ManagementCenter
}

func (s *DescribeRegionsResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeRegionsResponseBodyData) SetEndpoints(v map[string]*DataEndpointsValue) *DescribeRegionsResponseBodyData {
	s.Endpoints = v
	return s
}

func (s *DescribeRegionsResponseBodyData) SetManagementCenter(v string) *DescribeRegionsResponseBodyData {
	s.ManagementCenter = &v
	return s
}

func (s *DescribeRegionsResponseBodyData) SetRegionId(v string) *DescribeRegionsResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *DescribeRegionsResponseBodyData) Validate() error {
	return dara.Validate(s)
}
