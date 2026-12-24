// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVswitchForIntranetSyntheticResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMessage(v string) *DescribeVswitchForIntranetSyntheticResponseBody
	GetMessage() *string
	SetPageNumber(v int64) *DescribeVswitchForIntranetSyntheticResponseBody
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribeVswitchForIntranetSyntheticResponseBody
	GetPageSize() *int64
	SetRequestId(v string) *DescribeVswitchForIntranetSyntheticResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeVswitchForIntranetSyntheticResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *DescribeVswitchForIntranetSyntheticResponseBody
	GetTotalCount() *int64
	SetVswitches(v []*DescribeVswitchForIntranetSyntheticResponseBodyVswitches) *DescribeVswitchForIntranetSyntheticResponseBody
	GetVswitches() []*DescribeVswitchForIntranetSyntheticResponseBodyVswitches
}

type DescribeVswitchForIntranetSyntheticResponseBody struct {
	// The message returned by the API operation.
	//
	// example:
	//
	// successful
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The page number of the query result. If `queryAll=true` and pagination information is returned, the value is 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page in a paged query. If `queryAll=true`, this value indicates the number of vSwitches returned in the current request.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 12A3B45C-D67E-48F9-A012-3456789BCD01
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The processing status returned by the API operation. A value of `true` indicates success, and a value of `false` indicates failure.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of vSwitches that meet the query conditions. If `queryAll=true`, this value indicates the number of vSwitches returned in the current request.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
	// The list of vSwitches that meet the query conditions. Each item includes the vSwitch ID, name, zone, and internal network probing availability status.
	Vswitches []*DescribeVswitchForIntranetSyntheticResponseBodyVswitches `json:"vswitches,omitempty" xml:"vswitches,omitempty" type:"Repeated"`
}

func (s DescribeVswitchForIntranetSyntheticResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeVswitchForIntranetSyntheticResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) GetVswitches() []*DescribeVswitchForIntranetSyntheticResponseBodyVswitches {
	return s.Vswitches
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) SetMessage(v string) *DescribeVswitchForIntranetSyntheticResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) SetPageNumber(v int64) *DescribeVswitchForIntranetSyntheticResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) SetPageSize(v int64) *DescribeVswitchForIntranetSyntheticResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) SetRequestId(v string) *DescribeVswitchForIntranetSyntheticResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) SetSuccess(v bool) *DescribeVswitchForIntranetSyntheticResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) SetTotalCount(v int64) *DescribeVswitchForIntranetSyntheticResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) SetVswitches(v []*DescribeVswitchForIntranetSyntheticResponseBodyVswitches) *DescribeVswitchForIntranetSyntheticResponseBody {
	s.Vswitches = v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponseBody) Validate() error {
	if s.Vswitches != nil {
		for _, item := range s.Vswitches {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeVswitchForIntranetSyntheticResponseBodyVswitches struct {
	// Indicates whether the zone where the vSwitch resides supports internal network probing. A value of `true` indicates that internal network probing is supported, and a value of `false` indicates that internal network probing is not supported.
	Available *bool `json:"available,omitempty" xml:"available,omitempty"`
	// The ID of the vSwitch.
	//
	// example:
	//
	// vsw-25bcdxs7pv1****
	VswitchId *string `json:"vswitchId,omitempty" xml:"vswitchId,omitempty"`
	// The name of the vSwitch.
	//
	// example:
	//
	// vSwitch
	VswitchName *string `json:"vswitchName,omitempty" xml:"vswitchName,omitempty"`
	// The ID of the zone where the vSwitch resides.
	//
	// example:
	//
	// cn-hangzhou-d
	ZoneId *string `json:"zoneId,omitempty" xml:"zoneId,omitempty"`
}

func (s DescribeVswitchForIntranetSyntheticResponseBodyVswitches) String() string {
	return dara.Prettify(s)
}

func (s DescribeVswitchForIntranetSyntheticResponseBodyVswitches) GoString() string {
	return s.String()
}

func (s *DescribeVswitchForIntranetSyntheticResponseBodyVswitches) GetAvailable() *bool {
	return s.Available
}

func (s *DescribeVswitchForIntranetSyntheticResponseBodyVswitches) GetVswitchId() *string {
	return s.VswitchId
}

func (s *DescribeVswitchForIntranetSyntheticResponseBodyVswitches) GetVswitchName() *string {
	return s.VswitchName
}

func (s *DescribeVswitchForIntranetSyntheticResponseBodyVswitches) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeVswitchForIntranetSyntheticResponseBodyVswitches) SetAvailable(v bool) *DescribeVswitchForIntranetSyntheticResponseBodyVswitches {
	s.Available = &v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponseBodyVswitches) SetVswitchId(v string) *DescribeVswitchForIntranetSyntheticResponseBodyVswitches {
	s.VswitchId = &v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponseBodyVswitches) SetVswitchName(v string) *DescribeVswitchForIntranetSyntheticResponseBodyVswitches {
	s.VswitchName = &v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponseBodyVswitches) SetZoneId(v string) *DescribeVswitchForIntranetSyntheticResponseBodyVswitches {
	s.ZoneId = &v
	return s
}

func (s *DescribeVswitchForIntranetSyntheticResponseBodyVswitches) Validate() error {
	return dara.Validate(s)
}
