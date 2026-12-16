// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeOperateInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDateArray(v []*string) *DescribeOperateInfoResponseBody
	GetDateArray() []*string
	SetHealthCheckAaggregatValueArray(v []*string) *DescribeOperateInfoResponseBody
	GetHealthCheckAaggregatValueArray() []*string
	SetHealthCheckDealedCount(v int32) *DescribeOperateInfoResponseBody
	GetHealthCheckDealedCount() *int32
	SetHealthCheckValueArray(v []*string) *DescribeOperateInfoResponseBody
	GetHealthCheckValueArray() []*string
	SetRequestId(v string) *DescribeOperateInfoResponseBody
	GetRequestId() *string
	SetSecurityEventDealedCount(v int32) *DescribeOperateInfoResponseBody
	GetSecurityEventDealedCount() *int32
	SetSuccess(v bool) *DescribeOperateInfoResponseBody
	GetSuccess() *bool
	SetSuspEventAaggregatValueArray(v []*string) *DescribeOperateInfoResponseBody
	GetSuspEventAaggregatValueArray() []*string
	SetSuspEventValueArray(v []*string) *DescribeOperateInfoResponseBody
	GetSuspEventValueArray() []*string
	SetVulAaggregatValueArray(v []*string) *DescribeOperateInfoResponseBody
	GetVulAaggregatValueArray() []*string
	SetVulValueArray(v []*string) *DescribeOperateInfoResponseBody
	GetVulValueArray() []*string
	SetVulnerabilityDealedCount(v int32) *DescribeOperateInfoResponseBody
	GetVulnerabilityDealedCount() *int32
}

type DescribeOperateInfoResponseBody struct {
	DateArray                      []*string `json:"DateArray,omitempty" xml:"DateArray,omitempty" type:"Repeated"`
	HealthCheckAaggregatValueArray []*string `json:"HealthCheckAaggregatValueArray,omitempty" xml:"HealthCheckAaggregatValueArray,omitempty" type:"Repeated"`
	HealthCheckDealedCount         *int32    `json:"HealthCheckDealedCount,omitempty" xml:"HealthCheckDealedCount,omitempty"`
	HealthCheckValueArray          []*string `json:"HealthCheckValueArray,omitempty" xml:"HealthCheckValueArray,omitempty" type:"Repeated"`
	RequestId                      *string   `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	SecurityEventDealedCount       *int32    `json:"SecurityEventDealedCount,omitempty" xml:"SecurityEventDealedCount,omitempty"`
	Success                        *bool     `json:"Success,omitempty" xml:"Success,omitempty"`
	SuspEventAaggregatValueArray   []*string `json:"SuspEventAaggregatValueArray,omitempty" xml:"SuspEventAaggregatValueArray,omitempty" type:"Repeated"`
	SuspEventValueArray            []*string `json:"SuspEventValueArray,omitempty" xml:"SuspEventValueArray,omitempty" type:"Repeated"`
	VulAaggregatValueArray         []*string `json:"VulAaggregatValueArray,omitempty" xml:"VulAaggregatValueArray,omitempty" type:"Repeated"`
	VulValueArray                  []*string `json:"VulValueArray,omitempty" xml:"VulValueArray,omitempty" type:"Repeated"`
	VulnerabilityDealedCount       *int32    `json:"VulnerabilityDealedCount,omitempty" xml:"VulnerabilityDealedCount,omitempty"`
}

func (s DescribeOperateInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeOperateInfoResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeOperateInfoResponseBody) GetDateArray() []*string {
	return s.DateArray
}

func (s *DescribeOperateInfoResponseBody) GetHealthCheckAaggregatValueArray() []*string {
	return s.HealthCheckAaggregatValueArray
}

func (s *DescribeOperateInfoResponseBody) GetHealthCheckDealedCount() *int32 {
	return s.HealthCheckDealedCount
}

func (s *DescribeOperateInfoResponseBody) GetHealthCheckValueArray() []*string {
	return s.HealthCheckValueArray
}

func (s *DescribeOperateInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeOperateInfoResponseBody) GetSecurityEventDealedCount() *int32 {
	return s.SecurityEventDealedCount
}

func (s *DescribeOperateInfoResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeOperateInfoResponseBody) GetSuspEventAaggregatValueArray() []*string {
	return s.SuspEventAaggregatValueArray
}

func (s *DescribeOperateInfoResponseBody) GetSuspEventValueArray() []*string {
	return s.SuspEventValueArray
}

func (s *DescribeOperateInfoResponseBody) GetVulAaggregatValueArray() []*string {
	return s.VulAaggregatValueArray
}

func (s *DescribeOperateInfoResponseBody) GetVulValueArray() []*string {
	return s.VulValueArray
}

func (s *DescribeOperateInfoResponseBody) GetVulnerabilityDealedCount() *int32 {
	return s.VulnerabilityDealedCount
}

func (s *DescribeOperateInfoResponseBody) SetDateArray(v []*string) *DescribeOperateInfoResponseBody {
	s.DateArray = v
	return s
}

func (s *DescribeOperateInfoResponseBody) SetHealthCheckAaggregatValueArray(v []*string) *DescribeOperateInfoResponseBody {
	s.HealthCheckAaggregatValueArray = v
	return s
}

func (s *DescribeOperateInfoResponseBody) SetHealthCheckDealedCount(v int32) *DescribeOperateInfoResponseBody {
	s.HealthCheckDealedCount = &v
	return s
}

func (s *DescribeOperateInfoResponseBody) SetHealthCheckValueArray(v []*string) *DescribeOperateInfoResponseBody {
	s.HealthCheckValueArray = v
	return s
}

func (s *DescribeOperateInfoResponseBody) SetRequestId(v string) *DescribeOperateInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeOperateInfoResponseBody) SetSecurityEventDealedCount(v int32) *DescribeOperateInfoResponseBody {
	s.SecurityEventDealedCount = &v
	return s
}

func (s *DescribeOperateInfoResponseBody) SetSuccess(v bool) *DescribeOperateInfoResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeOperateInfoResponseBody) SetSuspEventAaggregatValueArray(v []*string) *DescribeOperateInfoResponseBody {
	s.SuspEventAaggregatValueArray = v
	return s
}

func (s *DescribeOperateInfoResponseBody) SetSuspEventValueArray(v []*string) *DescribeOperateInfoResponseBody {
	s.SuspEventValueArray = v
	return s
}

func (s *DescribeOperateInfoResponseBody) SetVulAaggregatValueArray(v []*string) *DescribeOperateInfoResponseBody {
	s.VulAaggregatValueArray = v
	return s
}

func (s *DescribeOperateInfoResponseBody) SetVulValueArray(v []*string) *DescribeOperateInfoResponseBody {
	s.VulValueArray = v
	return s
}

func (s *DescribeOperateInfoResponseBody) SetVulnerabilityDealedCount(v int32) *DescribeOperateInfoResponseBody {
	s.VulnerabilityDealedCount = &v
	return s
}

func (s *DescribeOperateInfoResponseBody) Validate() error {
	return dara.Validate(s)
}
