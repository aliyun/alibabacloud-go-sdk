// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentUsageOverviewRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupBy(v string) *GetAgentUsageOverviewRequest
	GetGroupBy() *string
	SetMonth(v string) *GetAgentUsageOverviewRequest
	GetMonth() *string
}

type GetAgentUsageOverviewRequest struct {
	// The stacking dimension. Valid values: source, model, and usage_type. Default value: source.
	//
	// example:
	//
	// source
	GroupBy *string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty"`
	// The calendar month in YYYY-MM format. If omitted, the current month is queried.
	//
	// example:
	//
	// 2026-12
	Month *string `json:"Month,omitempty" xml:"Month,omitempty"`
}

func (s GetAgentUsageOverviewRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAgentUsageOverviewRequest) GoString() string {
	return s.String()
}

func (s *GetAgentUsageOverviewRequest) GetGroupBy() *string {
	return s.GroupBy
}

func (s *GetAgentUsageOverviewRequest) GetMonth() *string {
	return s.Month
}

func (s *GetAgentUsageOverviewRequest) SetGroupBy(v string) *GetAgentUsageOverviewRequest {
	s.GroupBy = &v
	return s
}

func (s *GetAgentUsageOverviewRequest) SetMonth(v string) *GetAgentUsageOverviewRequest {
	s.Month = &v
	return s
}

func (s *GetAgentUsageOverviewRequest) Validate() error {
	return dara.Validate(s)
}
