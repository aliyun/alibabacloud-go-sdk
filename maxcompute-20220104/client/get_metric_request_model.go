// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMetricRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v int64) *GetMetricRequest
	GetEndTime() *int64
	SetPeriod(v int64) *GetMetricRequest
	GetPeriod() *int64
	SetRegion(v string) *GetMetricRequest
	GetRegion() *string
	SetSelectInfo(v string) *GetMetricRequest
	GetSelectInfo() *string
	SetStartTime(v int64) *GetMetricRequest
	GetStartTime() *int64
	SetTenantId(v string) *GetMetricRequest
	GetTenantId() *string
}

type GetMetricRequest struct {
	// This parameter is required.
	EndTime *int64  `json:"endTime,omitempty" xml:"endTime,omitempty"`
	Period  *int64  `json:"period,omitempty" xml:"period,omitempty"`
	Region  *string `json:"region,omitempty" xml:"region,omitempty"`
	// This parameter is required.
	SelectInfo *string `json:"selectInfo,omitempty" xml:"selectInfo,omitempty"`
	// This parameter is required.
	StartTime *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
	TenantId  *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetMetricRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMetricRequest) GoString() string {
	return s.String()
}

func (s *GetMetricRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *GetMetricRequest) GetPeriod() *int64 {
	return s.Period
}

func (s *GetMetricRequest) GetRegion() *string {
	return s.Region
}

func (s *GetMetricRequest) GetSelectInfo() *string {
	return s.SelectInfo
}

func (s *GetMetricRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *GetMetricRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetMetricRequest) SetEndTime(v int64) *GetMetricRequest {
	s.EndTime = &v
	return s
}

func (s *GetMetricRequest) SetPeriod(v int64) *GetMetricRequest {
	s.Period = &v
	return s
}

func (s *GetMetricRequest) SetRegion(v string) *GetMetricRequest {
	s.Region = &v
	return s
}

func (s *GetMetricRequest) SetSelectInfo(v string) *GetMetricRequest {
	s.SelectInfo = &v
	return s
}

func (s *GetMetricRequest) SetStartTime(v int64) *GetMetricRequest {
	s.StartTime = &v
	return s
}

func (s *GetMetricRequest) SetTenantId(v string) *GetMetricRequest {
	s.TenantId = &v
	return s
}

func (s *GetMetricRequest) Validate() error {
	return dara.Validate(s)
}
