// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRecoveryPlansResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeRecoveryPlansResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeRecoveryPlansResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeRecoveryPlansResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeRecoveryPlansResponseBody
	GetPageSize() *int32
	SetRecoveryPlans(v *DescribeRecoveryPlansResponseBodyRecoveryPlans) *DescribeRecoveryPlansResponseBody
	GetRecoveryPlans() *DescribeRecoveryPlansResponseBodyRecoveryPlans
	SetRequestId(v string) *DescribeRecoveryPlansResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeRecoveryPlansResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DescribeRecoveryPlansResponseBody
	GetTotalCount() *int32
}

type DescribeRecoveryPlansResponseBody struct {
	// The response code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The response message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The current page number for paging in a paged query.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page for paging in a paged query. Maximum value: 100. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize      *int32                                          `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	RecoveryPlans *DescribeRecoveryPlansResponseBodyRecoveryPlans `json:"RecoveryPlans,omitempty" xml:"RecoveryPlans,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// F2812CD7-03E7-5774-9EE5-827D8398A670
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of recovery plans.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeRecoveryPlansResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoveryPlansResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeRecoveryPlansResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeRecoveryPlansResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeRecoveryPlansResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeRecoveryPlansResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeRecoveryPlansResponseBody) GetRecoveryPlans() *DescribeRecoveryPlansResponseBodyRecoveryPlans {
	return s.RecoveryPlans
}

func (s *DescribeRecoveryPlansResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeRecoveryPlansResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeRecoveryPlansResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeRecoveryPlansResponseBody) SetCode(v string) *DescribeRecoveryPlansResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeRecoveryPlansResponseBody) SetMessage(v string) *DescribeRecoveryPlansResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeRecoveryPlansResponseBody) SetPageNumber(v int32) *DescribeRecoveryPlansResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeRecoveryPlansResponseBody) SetPageSize(v int32) *DescribeRecoveryPlansResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeRecoveryPlansResponseBody) SetRecoveryPlans(v *DescribeRecoveryPlansResponseBodyRecoveryPlans) *DescribeRecoveryPlansResponseBody {
	s.RecoveryPlans = v
	return s
}

func (s *DescribeRecoveryPlansResponseBody) SetRequestId(v string) *DescribeRecoveryPlansResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeRecoveryPlansResponseBody) SetSuccess(v bool) *DescribeRecoveryPlansResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeRecoveryPlansResponseBody) SetTotalCount(v int32) *DescribeRecoveryPlansResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeRecoveryPlansResponseBody) Validate() error {
	if s.RecoveryPlans != nil {
		if err := s.RecoveryPlans.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeRecoveryPlansResponseBodyRecoveryPlans struct {
	RecoveryPlan []*DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan `json:"recoveryPlan,omitempty" xml:"recoveryPlan,omitempty" type:"Repeated"`
}

func (s DescribeRecoveryPlansResponseBodyRecoveryPlans) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoveryPlansResponseBodyRecoveryPlans) GoString() string {
	return s.String()
}

func (s *DescribeRecoveryPlansResponseBodyRecoveryPlans) GetRecoveryPlan() []*DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan {
	return s.RecoveryPlan
}

func (s *DescribeRecoveryPlansResponseBodyRecoveryPlans) SetRecoveryPlan(v []*DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan) *DescribeRecoveryPlansResponseBodyRecoveryPlans {
	s.RecoveryPlan = v
	return s
}

func (s *DescribeRecoveryPlansResponseBodyRecoveryPlans) Validate() error {
	if s.RecoveryPlan != nil {
		for _, item := range s.RecoveryPlan {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan struct {
	Direction      *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	Name           *string `json:"Name,omitempty" xml:"Name,omitempty"`
	RecoveryPlanId *string `json:"RecoveryPlanId,omitempty" xml:"RecoveryPlanId,omitempty"`
	Status         *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan) GoString() string {
	return s.String()
}

func (s *DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan) GetDirection() *string {
	return s.Direction
}

func (s *DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan) GetName() *string {
	return s.Name
}

func (s *DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan) GetRecoveryPlanId() *string {
	return s.RecoveryPlanId
}

func (s *DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan) GetStatus() *string {
	return s.Status
}

func (s *DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan) SetDirection(v string) *DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan {
	s.Direction = &v
	return s
}

func (s *DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan) SetName(v string) *DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan {
	s.Name = &v
	return s
}

func (s *DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan) SetRecoveryPlanId(v string) *DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan {
	s.RecoveryPlanId = &v
	return s
}

func (s *DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan) SetStatus(v string) *DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan {
	s.Status = &v
	return s
}

func (s *DescribeRecoveryPlansResponseBodyRecoveryPlansRecoveryPlan) Validate() error {
	return dara.Validate(s)
}
