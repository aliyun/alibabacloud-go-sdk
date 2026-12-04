// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateComputePayAsYouGoQuotaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnablePriority(v bool) *UpdateComputePayAsYouGoQuotaRequest
	GetEnablePriority() *bool
	SetForceReservedMin(v bool) *UpdateComputePayAsYouGoQuotaRequest
	GetForceReservedMin() *bool
	SetNickname(v string) *UpdateComputePayAsYouGoQuotaRequest
	GetNickname() *string
	SetSchedulerType(v string) *UpdateComputePayAsYouGoQuotaRequest
	GetSchedulerType() *string
	SetSingleJobCULimit(v int64) *UpdateComputePayAsYouGoQuotaRequest
	GetSingleJobCULimit() *int64
}

type UpdateComputePayAsYouGoQuotaRequest struct {
	// Specifies whether to enable job priority scheduling. Valid values: true and false.
	EnablePriority *bool `json:"enablePriority,omitempty" xml:"enablePriority,omitempty"`
	// The parameters that can be modified for pay-as-you-go.
	ForceReservedMin *bool `json:"forceReservedMin,omitempty" xml:"forceReservedMin,omitempty"`
	// The name of the sub-quota to be updated.
	//
	// example:
	//
	// example_subquota
	Nickname *string `json:"nickname,omitempty" xml:"nickname,omitempty"`
	// The scheduling policy. Valid values: Fifo (first-in, first-out) and Fair (fair scheduling).
	//
	// example:
	//
	// Fifo
	SchedulerType *string `json:"schedulerType,omitempty" xml:"schedulerType,omitempty"`
	// The maximum number of compute units (CUs) that a single job can use.
	//
	// example:
	//
	// 20
	SingleJobCULimit *int64 `json:"singleJobCULimit,omitempty" xml:"singleJobCULimit,omitempty"`
}

func (s UpdateComputePayAsYouGoQuotaRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateComputePayAsYouGoQuotaRequest) GoString() string {
	return s.String()
}

func (s *UpdateComputePayAsYouGoQuotaRequest) GetEnablePriority() *bool {
	return s.EnablePriority
}

func (s *UpdateComputePayAsYouGoQuotaRequest) GetForceReservedMin() *bool {
	return s.ForceReservedMin
}

func (s *UpdateComputePayAsYouGoQuotaRequest) GetNickname() *string {
	return s.Nickname
}

func (s *UpdateComputePayAsYouGoQuotaRequest) GetSchedulerType() *string {
	return s.SchedulerType
}

func (s *UpdateComputePayAsYouGoQuotaRequest) GetSingleJobCULimit() *int64 {
	return s.SingleJobCULimit
}

func (s *UpdateComputePayAsYouGoQuotaRequest) SetEnablePriority(v bool) *UpdateComputePayAsYouGoQuotaRequest {
	s.EnablePriority = &v
	return s
}

func (s *UpdateComputePayAsYouGoQuotaRequest) SetForceReservedMin(v bool) *UpdateComputePayAsYouGoQuotaRequest {
	s.ForceReservedMin = &v
	return s
}

func (s *UpdateComputePayAsYouGoQuotaRequest) SetNickname(v string) *UpdateComputePayAsYouGoQuotaRequest {
	s.Nickname = &v
	return s
}

func (s *UpdateComputePayAsYouGoQuotaRequest) SetSchedulerType(v string) *UpdateComputePayAsYouGoQuotaRequest {
	s.SchedulerType = &v
	return s
}

func (s *UpdateComputePayAsYouGoQuotaRequest) SetSingleJobCULimit(v int64) *UpdateComputePayAsYouGoQuotaRequest {
	s.SingleJobCULimit = &v
	return s
}

func (s *UpdateComputePayAsYouGoQuotaRequest) Validate() error {
	return dara.Validate(s)
}
