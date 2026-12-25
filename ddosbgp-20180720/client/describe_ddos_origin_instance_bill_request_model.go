// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDdosOriginInstanceBillRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v int64) *DescribeDdosOriginInstanceBillRequest
	GetEndTime() *int64
	SetIsShowList(v bool) *DescribeDdosOriginInstanceBillRequest
	GetIsShowList() *bool
	SetStartTime(v int64) *DescribeDdosOriginInstanceBillRequest
	GetStartTime() *int64
	SetType(v string) *DescribeDdosOriginInstanceBillRequest
	GetType() *string
}

type DescribeDdosOriginInstanceBillRequest struct {
	// The end timestamp of the query. Unit: milliseconds. The time span cannot exceed 30 days.
	//
	// example:
	//
	// 1711382399410
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// Specifies whether to display the bill details. Valid values:
	//
	// - **true**: displays the billing information.
	//
	// - **false**: displays only the global instance information and does not display the bill details.
	//
	// example:
	//
	// false
	IsShowList *bool `json:"IsShowList,omitempty" xml:"IsShowList,omitempty"`
	// The start timestamp of the query. Unit: milliseconds.
	//
	// example:
	//
	// 1711209600410
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The bill type. Valid values:
	//
	// - **flow_cn**: bills for clean traffic of EIPs with Anti-DDoS (Enhanced) enabled in the Chinese mainland.
	//
	// - **flow_ov**: bills for clean traffic of EIPs with Anti-DDoS (Enhanced) enabled outside the Chinese mainland.
	//
	// - **standard_assets_flow_cn**: bills for clean traffic of regular Alibaba Cloud services in the Chinese mainland.
	//
	// - **standard_assets_flow_ov**: bills for clean traffic of regular Alibaba Cloud services outside the Chinese mainland.
	//
	// - **function**: bills for feature activation.
	//
	// - **ip_count**: bills for the number of protected IP addresses.
	//
	// - **monthly_summary**: monthly summary bills.
	//
	// example:
	//
	// function
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeDdosOriginInstanceBillRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDdosOriginInstanceBillRequest) GoString() string {
	return s.String()
}

func (s *DescribeDdosOriginInstanceBillRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeDdosOriginInstanceBillRequest) GetIsShowList() *bool {
	return s.IsShowList
}

func (s *DescribeDdosOriginInstanceBillRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeDdosOriginInstanceBillRequest) GetType() *string {
	return s.Type
}

func (s *DescribeDdosOriginInstanceBillRequest) SetEndTime(v int64) *DescribeDdosOriginInstanceBillRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeDdosOriginInstanceBillRequest) SetIsShowList(v bool) *DescribeDdosOriginInstanceBillRequest {
	s.IsShowList = &v
	return s
}

func (s *DescribeDdosOriginInstanceBillRequest) SetStartTime(v int64) *DescribeDdosOriginInstanceBillRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeDdosOriginInstanceBillRequest) SetType(v string) *DescribeDdosOriginInstanceBillRequest {
	s.Type = &v
	return s
}

func (s *DescribeDdosOriginInstanceBillRequest) Validate() error {
	return dara.Validate(s)
}
