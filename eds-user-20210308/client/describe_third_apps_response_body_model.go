// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeThirdAppsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetApps(v []*ThirdApp) *DescribeThirdAppsResponseBody
	GetApps() []*ThirdApp
	SetRequestId(v string) *DescribeThirdAppsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *DescribeThirdAppsResponseBody
	GetTotalCount() *int32
}

type DescribeThirdAppsResponseBody struct {
	// The list of third-party applications that meet the query conditions.
	Apps []*ThirdApp `json:"Apps,omitempty" xml:"Apps,omitempty" type:"Repeated"`
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of records that meet the query conditions.
	//
	// example:
	//
	// 12
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeThirdAppsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeThirdAppsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeThirdAppsResponseBody) GetApps() []*ThirdApp {
	return s.Apps
}

func (s *DescribeThirdAppsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeThirdAppsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeThirdAppsResponseBody) SetApps(v []*ThirdApp) *DescribeThirdAppsResponseBody {
	s.Apps = v
	return s
}

func (s *DescribeThirdAppsResponseBody) SetRequestId(v string) *DescribeThirdAppsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeThirdAppsResponseBody) SetTotalCount(v int32) *DescribeThirdAppsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeThirdAppsResponseBody) Validate() error {
	if s.Apps != nil {
		for _, item := range s.Apps {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
