// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEcsQuotaUsageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAggMethod(v string) *GetEcsQuotaUsageRequest
	GetAggMethod() *string
	SetFrom(v int64) *GetEcsQuotaUsageRequest
	GetFrom() *int64
	SetRegion(v string) *GetEcsQuotaUsageRequest
	GetRegion() *string
	SetSubQuotaNickname(v string) *GetEcsQuotaUsageRequest
	GetSubQuotaNickname() *string
	SetTenantId(v string) *GetEcsQuotaUsageRequest
	GetTenantId() *string
	SetTo(v int64) *GetEcsQuotaUsageRequest
	GetTo() *int64
}

type GetEcsQuotaUsageRequest struct {
	// The metric aggregation method. Valid values: avg (average value, default) and max (maximum value).
	//
	// example:
	//
	// avg
	AggMethod *string `json:"aggMethod,omitempty" xml:"aggMethod,omitempty"`
	// The start time of the query. The time is a UNIX timestamp in seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1793520000
	From *int64 `json:"from,omitempty" xml:"from,omitempty"`
	// The region ID. The server uses the region in the context of the current call.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The name of the sub-quota. The current implementation aggregates data by tenant and region. This parameter is not used for filtering.
	//
	// example:
	//
	// example_subquota
	SubQuotaNickname *string `json:"subQuotaNickname,omitempty" xml:"subQuotaNickname,omitempty"`
	// The tenant ID. The server uses the tenant associated with the current call.
	//
	// example:
	//
	// 123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The end time of the query. The time is a UNIX timestamp in seconds. The end time must be later than the start time, and the time range cannot exceed 7 days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1793523600
	To *int64 `json:"to,omitempty" xml:"to,omitempty"`
}

func (s GetEcsQuotaUsageRequest) String() string {
	return dara.Prettify(s)
}

func (s GetEcsQuotaUsageRequest) GoString() string {
	return s.String()
}

func (s *GetEcsQuotaUsageRequest) GetAggMethod() *string {
	return s.AggMethod
}

func (s *GetEcsQuotaUsageRequest) GetFrom() *int64 {
	return s.From
}

func (s *GetEcsQuotaUsageRequest) GetRegion() *string {
	return s.Region
}

func (s *GetEcsQuotaUsageRequest) GetSubQuotaNickname() *string {
	return s.SubQuotaNickname
}

func (s *GetEcsQuotaUsageRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetEcsQuotaUsageRequest) GetTo() *int64 {
	return s.To
}

func (s *GetEcsQuotaUsageRequest) SetAggMethod(v string) *GetEcsQuotaUsageRequest {
	s.AggMethod = &v
	return s
}

func (s *GetEcsQuotaUsageRequest) SetFrom(v int64) *GetEcsQuotaUsageRequest {
	s.From = &v
	return s
}

func (s *GetEcsQuotaUsageRequest) SetRegion(v string) *GetEcsQuotaUsageRequest {
	s.Region = &v
	return s
}

func (s *GetEcsQuotaUsageRequest) SetSubQuotaNickname(v string) *GetEcsQuotaUsageRequest {
	s.SubQuotaNickname = &v
	return s
}

func (s *GetEcsQuotaUsageRequest) SetTenantId(v string) *GetEcsQuotaUsageRequest {
	s.TenantId = &v
	return s
}

func (s *GetEcsQuotaUsageRequest) SetTo(v int64) *GetEcsQuotaUsageRequest {
	s.To = &v
	return s
}

func (s *GetEcsQuotaUsageRequest) Validate() error {
	return dara.Validate(s)
}
