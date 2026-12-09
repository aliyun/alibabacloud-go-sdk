// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageFixCycleConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DescribeImageFixCycleConfigResponseBodyData) *DescribeImageFixCycleConfigResponseBody
	GetData() *DescribeImageFixCycleConfigResponseBodyData
	SetRequestId(v string) *DescribeImageFixCycleConfigResponseBody
	GetRequestId() *string
}

type DescribeImageFixCycleConfigResponseBody struct {
	// The returned data.
	Data *DescribeImageFixCycleConfigResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The unique request ID.
	//
	// example:
	//
	// D65AADFC-1D20-5A6A-8F6A-9FA53C0D****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeImageFixCycleConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageFixCycleConfigResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeImageFixCycleConfigResponseBody) GetData() *DescribeImageFixCycleConfigResponseBodyData {
	return s.Data
}

func (s *DescribeImageFixCycleConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeImageFixCycleConfigResponseBody) SetData(v *DescribeImageFixCycleConfigResponseBodyData) *DescribeImageFixCycleConfigResponseBody {
	s.Data = v
	return s
}

func (s *DescribeImageFixCycleConfigResponseBody) SetRequestId(v string) *DescribeImageFixCycleConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeImageFixCycleConfigResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeImageFixCycleConfigResponseBodyData struct {
	// The scheduled repair cycle. Unit: days.
	//
	// example:
	//
	// 7
	ImageFixCycle *int32 `json:"ImageFixCycle,omitempty" xml:"ImageFixCycle,omitempty"`
	// The switch for scheduled image repair. Valid values:
	//
	// - **on**: Enabled.
	//
	// - **off**: Disabled.
	//
	// example:
	//
	// on
	ImageFixSwitch *string `json:"ImageFixSwitch,omitempty" xml:"ImageFixSwitch,omitempty"`
	// The scope of scheduled image repair. This parameter is in JSON format and contains the following fields:
	//
	// - **type**: The target type, which is fixed to repo.
	//
	// - **target**: The target content, in the format of namespace/image repository.
	//
	// example:
	//
	// {\"type\":\"repo\",\"target\":[\"qa-dac/yyuan9\",\"cdp-uat/zentao\",\"cafdms-qa/xxl-job-admin\",\"cafdms-qa/utils/jdk\",\"cafmfbi/ui\",\"cdp-uat/tradingdesk-webapp\"]}
	ImageFixTarget *string `json:"ImageFixTarget,omitempty" xml:"ImageFixTarget,omitempty"`
	// The time range during which the image was modified. Unit: days.
	//
	// example:
	//
	// 30
	ImageTimeRange *int32 `json:"ImageTimeRange,omitempty" xml:"ImageTimeRange,omitempty"`
}

func (s DescribeImageFixCycleConfigResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageFixCycleConfigResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeImageFixCycleConfigResponseBodyData) GetImageFixCycle() *int32 {
	return s.ImageFixCycle
}

func (s *DescribeImageFixCycleConfigResponseBodyData) GetImageFixSwitch() *string {
	return s.ImageFixSwitch
}

func (s *DescribeImageFixCycleConfigResponseBodyData) GetImageFixTarget() *string {
	return s.ImageFixTarget
}

func (s *DescribeImageFixCycleConfigResponseBodyData) GetImageTimeRange() *int32 {
	return s.ImageTimeRange
}

func (s *DescribeImageFixCycleConfigResponseBodyData) SetImageFixCycle(v int32) *DescribeImageFixCycleConfigResponseBodyData {
	s.ImageFixCycle = &v
	return s
}

func (s *DescribeImageFixCycleConfigResponseBodyData) SetImageFixSwitch(v string) *DescribeImageFixCycleConfigResponseBodyData {
	s.ImageFixSwitch = &v
	return s
}

func (s *DescribeImageFixCycleConfigResponseBodyData) SetImageFixTarget(v string) *DescribeImageFixCycleConfigResponseBodyData {
	s.ImageFixTarget = &v
	return s
}

func (s *DescribeImageFixCycleConfigResponseBodyData) SetImageTimeRange(v int32) *DescribeImageFixCycleConfigResponseBodyData {
	s.ImageTimeRange = &v
	return s
}

func (s *DescribeImageFixCycleConfigResponseBodyData) Validate() error {
	return dara.Validate(s)
}
