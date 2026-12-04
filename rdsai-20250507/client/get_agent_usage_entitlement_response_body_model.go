// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentUsageEntitlementResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAgentUsageEntitlementResponseBodyData) *GetAgentUsageEntitlementResponseBody
	GetData() *GetAgentUsageEntitlementResponseBodyData
	SetRequestId(v string) *GetAgentUsageEntitlementResponseBody
	GetRequestId() *string
}

type GetAgentUsageEntitlementResponseBody struct {
	// The current plan, free quota, and pay-as-you-go instances. If a subscription plan is active, the plan edition is returned. Otherwise, the free quota for the current month and available pay-as-you-go instances are returned. The credit value is returned as a string with one decimal place.
	Data *GetAgentUsageEntitlementResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 20B57C06-AB61-4A87-9F43-D3AD4399319F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetAgentUsageEntitlementResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAgentUsageEntitlementResponseBody) GoString() string {
	return s.String()
}

func (s *GetAgentUsageEntitlementResponseBody) GetData() *GetAgentUsageEntitlementResponseBodyData {
	return s.Data
}

func (s *GetAgentUsageEntitlementResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAgentUsageEntitlementResponseBody) SetData(v *GetAgentUsageEntitlementResponseBodyData) *GetAgentUsageEntitlementResponseBody {
	s.Data = v
	return s
}

func (s *GetAgentUsageEntitlementResponseBody) SetRequestId(v string) *GetAgentUsageEntitlementResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAgentUsageEntitlementResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentUsageEntitlementResponseBodyData struct {
	// The deducted free quota for the current month, in credits.
	//
	// example:
	//
	// 162.4
	DeductedCredits *string `json:"DeductedCredits,omitempty" xml:"DeductedCredits,omitempty"`
	// The list of available pay-as-you-go instance IDs.
	InstanceIds []*string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty" type:"Repeated"`
	// The month to which the free quota belongs, in YYYY-MM format.
	//
	// example:
	//
	// 2026-12
	Period *string `json:"Period,omitempty" xml:"Period,omitempty"`
	// The edition of the currently active subscription plan. For example, PRO indicates the Professional Edition.
	//
	// example:
	//
	// PRO
	Plan *string `json:"Plan,omitempty" xml:"Plan,omitempty"`
	// Indicates whether available pay-as-you-go instances exist.
	PostpayAvailable *bool `json:"PostpayAvailable,omitempty" xml:"PostpayAvailable,omitempty"`
	// The remaining available free quota for the current month, in credits.
	//
	// example:
	//
	// 837.6
	RemainingCredits *string `json:"RemainingCredits,omitempty" xml:"RemainingCredits,omitempty"`
	// The date when the free quota is next reset, in YYYY-MM-DD format, calculated based on the time zone specified by Timezone.
	//
	// example:
	//
	// 2027-01-01
	ResetDate *string `json:"ResetDate,omitempty" xml:"ResetDate,omitempty"`
	// The time zone used to calculate the free quota cycle.
	//
	// example:
	//
	// Asia/Shanghai
	Timezone *string `json:"Timezone,omitempty" xml:"Timezone,omitempty"`
	// The maximum free quota for the current month, in credits.
	//
	// example:
	//
	// 1000.0
	TotalCredits *string `json:"TotalCredits,omitempty" xml:"TotalCredits,omitempty"`
}

func (s GetAgentUsageEntitlementResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAgentUsageEntitlementResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAgentUsageEntitlementResponseBodyData) GetDeductedCredits() *string {
	return s.DeductedCredits
}

func (s *GetAgentUsageEntitlementResponseBodyData) GetInstanceIds() []*string {
	return s.InstanceIds
}

func (s *GetAgentUsageEntitlementResponseBodyData) GetPeriod() *string {
	return s.Period
}

func (s *GetAgentUsageEntitlementResponseBodyData) GetPlan() *string {
	return s.Plan
}

func (s *GetAgentUsageEntitlementResponseBodyData) GetPostpayAvailable() *bool {
	return s.PostpayAvailable
}

func (s *GetAgentUsageEntitlementResponseBodyData) GetRemainingCredits() *string {
	return s.RemainingCredits
}

func (s *GetAgentUsageEntitlementResponseBodyData) GetResetDate() *string {
	return s.ResetDate
}

func (s *GetAgentUsageEntitlementResponseBodyData) GetTimezone() *string {
	return s.Timezone
}

func (s *GetAgentUsageEntitlementResponseBodyData) GetTotalCredits() *string {
	return s.TotalCredits
}

func (s *GetAgentUsageEntitlementResponseBodyData) SetDeductedCredits(v string) *GetAgentUsageEntitlementResponseBodyData {
	s.DeductedCredits = &v
	return s
}

func (s *GetAgentUsageEntitlementResponseBodyData) SetInstanceIds(v []*string) *GetAgentUsageEntitlementResponseBodyData {
	s.InstanceIds = v
	return s
}

func (s *GetAgentUsageEntitlementResponseBodyData) SetPeriod(v string) *GetAgentUsageEntitlementResponseBodyData {
	s.Period = &v
	return s
}

func (s *GetAgentUsageEntitlementResponseBodyData) SetPlan(v string) *GetAgentUsageEntitlementResponseBodyData {
	s.Plan = &v
	return s
}

func (s *GetAgentUsageEntitlementResponseBodyData) SetPostpayAvailable(v bool) *GetAgentUsageEntitlementResponseBodyData {
	s.PostpayAvailable = &v
	return s
}

func (s *GetAgentUsageEntitlementResponseBodyData) SetRemainingCredits(v string) *GetAgentUsageEntitlementResponseBodyData {
	s.RemainingCredits = &v
	return s
}

func (s *GetAgentUsageEntitlementResponseBodyData) SetResetDate(v string) *GetAgentUsageEntitlementResponseBodyData {
	s.ResetDate = &v
	return s
}

func (s *GetAgentUsageEntitlementResponseBodyData) SetTimezone(v string) *GetAgentUsageEntitlementResponseBodyData {
	s.Timezone = &v
	return s
}

func (s *GetAgentUsageEntitlementResponseBodyData) SetTotalCredits(v string) *GetAgentUsageEntitlementResponseBodyData {
	s.TotalCredits = &v
	return s
}

func (s *GetAgentUsageEntitlementResponseBodyData) Validate() error {
	return dara.Validate(s)
}
