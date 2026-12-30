// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLogAutoScalePolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetExpandEnabled(v bool) *DescribeLogAutoScalePolicyResponseBody
	GetExpandEnabled() *bool
	SetExpandMaxCapacityTB(v float64) *DescribeLogAutoScalePolicyResponseBody
	GetExpandMaxCapacityTB() *float64
	SetExpandStepTB(v float64) *DescribeLogAutoScalePolicyResponseBody
	GetExpandStepTB() *float64
	SetExpandThresholdPercent(v int32) *DescribeLogAutoScalePolicyResponseBody
	GetExpandThresholdPercent() *int32
	SetRequestId(v string) *DescribeLogAutoScalePolicyResponseBody
	GetRequestId() *string
}

type DescribeLogAutoScalePolicyResponseBody struct {
	// Indicates whether automatic capacity expansion for logs is enabled. Valid values:
	//
	// - **true**: enabled.
	//
	// - **false**: disabled.
	//
	// example:
	//
	// true
	ExpandEnabled *bool `json:"ExpandEnabled,omitempty" xml:"ExpandEnabled,omitempty"`
	// The maximum capacity for automatic log expansion. Unit: TB.
	//
	// example:
	//
	// 10
	ExpandMaxCapacityTB *float64 `json:"ExpandMaxCapacityTB,omitempty" xml:"ExpandMaxCapacityTB,omitempty"`
	// The log capacity increment for each expansion. Unit: TB.
	//
	// example:
	//
	// 0.1
	ExpandStepTB *float64 `json:"ExpandStepTB,omitempty" xml:"ExpandStepTB,omitempty"`
	// The log usage threshold that triggers capacity expansion. Unit: percentage.
	//
	// example:
	//
	// 95
	ExpandThresholdPercent *int32 `json:"ExpandThresholdPercent,omitempty" xml:"ExpandThresholdPercent,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 0C4ADFD4-5B7D-591D-A607-A45C*****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeLogAutoScalePolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeLogAutoScalePolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeLogAutoScalePolicyResponseBody) GetExpandEnabled() *bool {
	return s.ExpandEnabled
}

func (s *DescribeLogAutoScalePolicyResponseBody) GetExpandMaxCapacityTB() *float64 {
	return s.ExpandMaxCapacityTB
}

func (s *DescribeLogAutoScalePolicyResponseBody) GetExpandStepTB() *float64 {
	return s.ExpandStepTB
}

func (s *DescribeLogAutoScalePolicyResponseBody) GetExpandThresholdPercent() *int32 {
	return s.ExpandThresholdPercent
}

func (s *DescribeLogAutoScalePolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeLogAutoScalePolicyResponseBody) SetExpandEnabled(v bool) *DescribeLogAutoScalePolicyResponseBody {
	s.ExpandEnabled = &v
	return s
}

func (s *DescribeLogAutoScalePolicyResponseBody) SetExpandMaxCapacityTB(v float64) *DescribeLogAutoScalePolicyResponseBody {
	s.ExpandMaxCapacityTB = &v
	return s
}

func (s *DescribeLogAutoScalePolicyResponseBody) SetExpandStepTB(v float64) *DescribeLogAutoScalePolicyResponseBody {
	s.ExpandStepTB = &v
	return s
}

func (s *DescribeLogAutoScalePolicyResponseBody) SetExpandThresholdPercent(v int32) *DescribeLogAutoScalePolicyResponseBody {
	s.ExpandThresholdPercent = &v
	return s
}

func (s *DescribeLogAutoScalePolicyResponseBody) SetRequestId(v string) *DescribeLogAutoScalePolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeLogAutoScalePolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
