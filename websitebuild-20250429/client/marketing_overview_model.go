// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMarketingOverview interface {
	dara.Model
	String() string
	GoString() string
	SetChannelDistribution(v []*MarketingChannelDistribution) *MarketingOverview
	GetChannelDistribution() []*MarketingChannelDistribution
	SetContentGenerationFailedCount(v int64) *MarketingOverview
	GetContentGenerationFailedCount() *int64
	SetContentTodoCount(v int64) *MarketingOverview
	GetContentTodoCount() *int64
	SetDistributedArticles(v int64) *MarketingOverview
	GetDistributedArticles() *int64
	SetEndedPlanCount(v int64) *MarketingOverview
	GetEndedPlanCount() *int64
	SetEndedPlans(v []*MarketingEndedPlan) *MarketingOverview
	GetEndedPlans() []*MarketingEndedPlan
	SetGeneratedArticleTasks(v int64) *MarketingOverview
	GetGeneratedArticleTasks() *int64
	SetGeneratedImageTasks(v int64) *MarketingOverview
	GetGeneratedImageTasks() *int64
	SetGeneratedVideoTasks(v int64) *MarketingOverview
	GetGeneratedVideoTasks() *int64
	SetGenerationTrend(v []*MarketingGenerationDay) *MarketingOverview
	GetGenerationTrend() []*MarketingGenerationDay
	SetLatestSingleDiagnoses(v []*MarketingDiagnosisSummary) *MarketingOverview
	GetLatestSingleDiagnoses() []*MarketingDiagnosisSummary
	SetPendingDistributionCount(v int64) *MarketingOverview
	GetPendingDistributionCount() *int64
	SetPendingPlanDrafts(v int64) *MarketingOverview
	GetPendingPlanDrafts() *int64
	SetSingleDiagnosisCount(v int64) *MarketingOverview
	GetSingleDiagnosisCount() *int64
	SetTimezone(v string) *MarketingOverview
	GetTimezone() *string
	SetUnknownGeneratedTimeCount(v int64) *MarketingOverview
	GetUnknownGeneratedTimeCount() *int64
	SetUnknownPublishedTimeCount(v int64) *MarketingOverview
	GetUnknownPublishedTimeCount() *int64
	SetUnreadDiagnoses(v []*MarketingDiagnosisSummary) *MarketingOverview
	GetUnreadDiagnoses() []*MarketingDiagnosisSummary
	SetUnreadDiagnosisCount(v int64) *MarketingOverview
	GetUnreadDiagnosisCount() *int64
	SetWebsitePublishFailedCount(v int64) *MarketingOverview
	GetWebsitePublishFailedCount() *int64
	SetWindowEnd(v int64) *MarketingOverview
	GetWindowEnd() *int64
	SetWindowStart(v int64) *MarketingOverview
	GetWindowStart() *int64
}

type MarketingOverview struct {
	ChannelDistribution []*MarketingChannelDistribution `json:"ChannelDistribution,omitempty" xml:"ChannelDistribution,omitempty" type:"Repeated"`
	// example:
	//
	// 1
	ContentGenerationFailedCount *int64 `json:"ContentGenerationFailedCount,omitempty" xml:"ContentGenerationFailedCount,omitempty"`
	// example:
	//
	// 3
	ContentTodoCount *int64 `json:"ContentTodoCount,omitempty" xml:"ContentTodoCount,omitempty"`
	// example:
	//
	// 4
	DistributedArticles *int64 `json:"DistributedArticles,omitempty" xml:"DistributedArticles,omitempty"`
	// example:
	//
	// 1
	EndedPlanCount *int64                `json:"EndedPlanCount,omitempty" xml:"EndedPlanCount,omitempty"`
	EndedPlans     []*MarketingEndedPlan `json:"EndedPlans,omitempty" xml:"EndedPlans,omitempty" type:"Repeated"`
	// example:
	//
	// 5
	GeneratedArticleTasks *int64 `json:"GeneratedArticleTasks,omitempty" xml:"GeneratedArticleTasks,omitempty"`
	// example:
	//
	// 2
	GeneratedImageTasks *int64 `json:"GeneratedImageTasks,omitempty" xml:"GeneratedImageTasks,omitempty"`
	// example:
	//
	// 1
	GeneratedVideoTasks   *int64                       `json:"GeneratedVideoTasks,omitempty" xml:"GeneratedVideoTasks,omitempty"`
	GenerationTrend       []*MarketingGenerationDay    `json:"GenerationTrend,omitempty" xml:"GenerationTrend,omitempty" type:"Repeated"`
	LatestSingleDiagnoses []*MarketingDiagnosisSummary `json:"LatestSingleDiagnoses,omitempty" xml:"LatestSingleDiagnoses,omitempty" type:"Repeated"`
	// example:
	//
	// 2
	PendingDistributionCount *int64 `json:"PendingDistributionCount,omitempty" xml:"PendingDistributionCount,omitempty"`
	// example:
	//
	// 2
	PendingPlanDrafts *int64 `json:"PendingPlanDrafts,omitempty" xml:"PendingPlanDrafts,omitempty"`
	// example:
	//
	// 8
	SingleDiagnosisCount *int64 `json:"SingleDiagnosisCount,omitempty" xml:"SingleDiagnosisCount,omitempty"`
	// example:
	//
	// Asia/Shanghai
	Timezone *string `json:"Timezone,omitempty" xml:"Timezone,omitempty"`
	// example:
	//
	// 1
	UnknownGeneratedTimeCount *int64 `json:"UnknownGeneratedTimeCount,omitempty" xml:"UnknownGeneratedTimeCount,omitempty"`
	// example:
	//
	// 1
	UnknownPublishedTimeCount *int64                       `json:"UnknownPublishedTimeCount,omitempty" xml:"UnknownPublishedTimeCount,omitempty"`
	UnreadDiagnoses           []*MarketingDiagnosisSummary `json:"UnreadDiagnoses,omitempty" xml:"UnreadDiagnoses,omitempty" type:"Repeated"`
	// example:
	//
	// 2
	UnreadDiagnosisCount *int64 `json:"UnreadDiagnosisCount,omitempty" xml:"UnreadDiagnosisCount,omitempty"`
	// example:
	//
	// 1
	WebsitePublishFailedCount *int64 `json:"WebsitePublishFailedCount,omitempty" xml:"WebsitePublishFailedCount,omitempty"`
	// example:
	//
	// 1795737600000
	WindowEnd *int64 `json:"WindowEnd,omitempty" xml:"WindowEnd,omitempty"`
	// example:
	//
	// 1795651200000
	WindowStart *int64 `json:"WindowStart,omitempty" xml:"WindowStart,omitempty"`
}

func (s MarketingOverview) String() string {
	return dara.Prettify(s)
}

func (s MarketingOverview) GoString() string {
	return s.String()
}

func (s *MarketingOverview) GetChannelDistribution() []*MarketingChannelDistribution {
	return s.ChannelDistribution
}

func (s *MarketingOverview) GetContentGenerationFailedCount() *int64 {
	return s.ContentGenerationFailedCount
}

func (s *MarketingOverview) GetContentTodoCount() *int64 {
	return s.ContentTodoCount
}

func (s *MarketingOverview) GetDistributedArticles() *int64 {
	return s.DistributedArticles
}

func (s *MarketingOverview) GetEndedPlanCount() *int64 {
	return s.EndedPlanCount
}

func (s *MarketingOverview) GetEndedPlans() []*MarketingEndedPlan {
	return s.EndedPlans
}

func (s *MarketingOverview) GetGeneratedArticleTasks() *int64 {
	return s.GeneratedArticleTasks
}

func (s *MarketingOverview) GetGeneratedImageTasks() *int64 {
	return s.GeneratedImageTasks
}

func (s *MarketingOverview) GetGeneratedVideoTasks() *int64 {
	return s.GeneratedVideoTasks
}

func (s *MarketingOverview) GetGenerationTrend() []*MarketingGenerationDay {
	return s.GenerationTrend
}

func (s *MarketingOverview) GetLatestSingleDiagnoses() []*MarketingDiagnosisSummary {
	return s.LatestSingleDiagnoses
}

func (s *MarketingOverview) GetPendingDistributionCount() *int64 {
	return s.PendingDistributionCount
}

func (s *MarketingOverview) GetPendingPlanDrafts() *int64 {
	return s.PendingPlanDrafts
}

func (s *MarketingOverview) GetSingleDiagnosisCount() *int64 {
	return s.SingleDiagnosisCount
}

func (s *MarketingOverview) GetTimezone() *string {
	return s.Timezone
}

func (s *MarketingOverview) GetUnknownGeneratedTimeCount() *int64 {
	return s.UnknownGeneratedTimeCount
}

func (s *MarketingOverview) GetUnknownPublishedTimeCount() *int64 {
	return s.UnknownPublishedTimeCount
}

func (s *MarketingOverview) GetUnreadDiagnoses() []*MarketingDiagnosisSummary {
	return s.UnreadDiagnoses
}

func (s *MarketingOverview) GetUnreadDiagnosisCount() *int64 {
	return s.UnreadDiagnosisCount
}

func (s *MarketingOverview) GetWebsitePublishFailedCount() *int64 {
	return s.WebsitePublishFailedCount
}

func (s *MarketingOverview) GetWindowEnd() *int64 {
	return s.WindowEnd
}

func (s *MarketingOverview) GetWindowStart() *int64 {
	return s.WindowStart
}

func (s *MarketingOverview) SetChannelDistribution(v []*MarketingChannelDistribution) *MarketingOverview {
	s.ChannelDistribution = v
	return s
}

func (s *MarketingOverview) SetContentGenerationFailedCount(v int64) *MarketingOverview {
	s.ContentGenerationFailedCount = &v
	return s
}

func (s *MarketingOverview) SetContentTodoCount(v int64) *MarketingOverview {
	s.ContentTodoCount = &v
	return s
}

func (s *MarketingOverview) SetDistributedArticles(v int64) *MarketingOverview {
	s.DistributedArticles = &v
	return s
}

func (s *MarketingOverview) SetEndedPlanCount(v int64) *MarketingOverview {
	s.EndedPlanCount = &v
	return s
}

func (s *MarketingOverview) SetEndedPlans(v []*MarketingEndedPlan) *MarketingOverview {
	s.EndedPlans = v
	return s
}

func (s *MarketingOverview) SetGeneratedArticleTasks(v int64) *MarketingOverview {
	s.GeneratedArticleTasks = &v
	return s
}

func (s *MarketingOverview) SetGeneratedImageTasks(v int64) *MarketingOverview {
	s.GeneratedImageTasks = &v
	return s
}

func (s *MarketingOverview) SetGeneratedVideoTasks(v int64) *MarketingOverview {
	s.GeneratedVideoTasks = &v
	return s
}

func (s *MarketingOverview) SetGenerationTrend(v []*MarketingGenerationDay) *MarketingOverview {
	s.GenerationTrend = v
	return s
}

func (s *MarketingOverview) SetLatestSingleDiagnoses(v []*MarketingDiagnosisSummary) *MarketingOverview {
	s.LatestSingleDiagnoses = v
	return s
}

func (s *MarketingOverview) SetPendingDistributionCount(v int64) *MarketingOverview {
	s.PendingDistributionCount = &v
	return s
}

func (s *MarketingOverview) SetPendingPlanDrafts(v int64) *MarketingOverview {
	s.PendingPlanDrafts = &v
	return s
}

func (s *MarketingOverview) SetSingleDiagnosisCount(v int64) *MarketingOverview {
	s.SingleDiagnosisCount = &v
	return s
}

func (s *MarketingOverview) SetTimezone(v string) *MarketingOverview {
	s.Timezone = &v
	return s
}

func (s *MarketingOverview) SetUnknownGeneratedTimeCount(v int64) *MarketingOverview {
	s.UnknownGeneratedTimeCount = &v
	return s
}

func (s *MarketingOverview) SetUnknownPublishedTimeCount(v int64) *MarketingOverview {
	s.UnknownPublishedTimeCount = &v
	return s
}

func (s *MarketingOverview) SetUnreadDiagnoses(v []*MarketingDiagnosisSummary) *MarketingOverview {
	s.UnreadDiagnoses = v
	return s
}

func (s *MarketingOverview) SetUnreadDiagnosisCount(v int64) *MarketingOverview {
	s.UnreadDiagnosisCount = &v
	return s
}

func (s *MarketingOverview) SetWebsitePublishFailedCount(v int64) *MarketingOverview {
	s.WebsitePublishFailedCount = &v
	return s
}

func (s *MarketingOverview) SetWindowEnd(v int64) *MarketingOverview {
	s.WindowEnd = &v
	return s
}

func (s *MarketingOverview) SetWindowStart(v int64) *MarketingOverview {
	s.WindowStart = &v
	return s
}

func (s *MarketingOverview) Validate() error {
	if s.ChannelDistribution != nil {
		for _, item := range s.ChannelDistribution {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.EndedPlans != nil {
		for _, item := range s.EndedPlans {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.GenerationTrend != nil {
		for _, item := range s.GenerationTrend {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.LatestSingleDiagnoses != nil {
		for _, item := range s.LatestSingleDiagnoses {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.UnreadDiagnoses != nil {
		for _, item := range s.UnreadDiagnoses {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
