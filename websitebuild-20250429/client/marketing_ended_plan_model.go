// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMarketingEndedPlan interface {
	dara.Model
	String() string
	GoString() string
	SetEndDate(v string) *MarketingEndedPlan
	GetEndDate() *string
	SetPlanId(v string) *MarketingEndedPlan
	GetPlanId() *string
	SetProjectId(v string) *MarketingEndedPlan
	GetProjectId() *string
}

type MarketingEndedPlan struct {
	// The end date of the plan, in yyyy-MM-dd format.
	//
	// example:
	//
	// 2026-12-25
	EndDate *string `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// The creation plan ID.
	//
	// example:
	//
	// plan_example001
	PlanId *string `json:"PlanId,omitempty" xml:"PlanId,omitempty"`
	// The GEO project ID.
	//
	// example:
	//
	// AW20261126000000000001
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s MarketingEndedPlan) String() string {
	return dara.Prettify(s)
}

func (s MarketingEndedPlan) GoString() string {
	return s.String()
}

func (s *MarketingEndedPlan) GetEndDate() *string {
	return s.EndDate
}

func (s *MarketingEndedPlan) GetPlanId() *string {
	return s.PlanId
}

func (s *MarketingEndedPlan) GetProjectId() *string {
	return s.ProjectId
}

func (s *MarketingEndedPlan) SetEndDate(v string) *MarketingEndedPlan {
	s.EndDate = &v
	return s
}

func (s *MarketingEndedPlan) SetPlanId(v string) *MarketingEndedPlan {
	s.PlanId = &v
	return s
}

func (s *MarketingEndedPlan) SetProjectId(v string) *MarketingEndedPlan {
	s.ProjectId = &v
	return s
}

func (s *MarketingEndedPlan) Validate() error {
	return dara.Validate(s)
}
