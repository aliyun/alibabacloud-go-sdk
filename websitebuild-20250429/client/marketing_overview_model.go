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
	// The number of articles distributed, aggregated by channel.
	ChannelDistribution []*MarketingChannelDistribution `json:"ChannelDistribution,omitempty" xml:"ChannelDistribution,omitempty" type:"Repeated"`
	// The number of items for which content generation failed.
	//
	// example:
	//
	// 1
	ContentGenerationFailedCount *int64 `json:"ContentGenerationFailedCount,omitempty" xml:"ContentGenerationFailedCount,omitempty"`
	// The number of content to-do items.
	//
	// example:
	//
	// 3
	ContentTodoCount *int64 `json:"ContentTodoCount,omitempty" xml:"ContentTodoCount,omitempty"`
	// The number of distributed articles.
	//
	// example:
	//
	// 4
	DistributedArticles *int64 `json:"DistributedArticles,omitempty" xml:"DistributedArticles,omitempty"`
	// The number of ended creation plans.
	//
	// example:
	//
	// 1
	EndedPlanCount *int64 `json:"EndedPlanCount,omitempty" xml:"EndedPlanCount,omitempty"`
	// The list of ended creation plans.
	EndedPlans []*MarketingEndedPlan `json:"EndedPlans,omitempty" xml:"EndedPlans,omitempty" type:"Repeated"`
	// The number of tasks for which articles have been generated.
	//
	// example:
	//
	// 5
	GeneratedArticleTasks *int64 `json:"GeneratedArticleTasks,omitempty" xml:"GeneratedArticleTasks,omitempty"`
	// The number of tasks for which images have been generated.
	//
	// example:
	//
	// 2
	GeneratedImageTasks *int64 `json:"GeneratedImageTasks,omitempty" xml:"GeneratedImageTasks,omitempty"`
	// The number of tasks for which videos have been generated.
	//
	// example:
	//
	// 1
	GeneratedVideoTasks *int64 `json:"GeneratedVideoTasks,omitempty" xml:"GeneratedVideoTasks,omitempty"`
	// The daily content generation trend.
	GenerationTrend []*MarketingGenerationDay `json:"GenerationTrend,omitempty" xml:"GenerationTrend,omitempty" type:"Repeated"`
	// The list of recently completed single diagnoses.
	LatestSingleDiagnoses []*MarketingDiagnosisSummary `json:"LatestSingleDiagnoses,omitempty" xml:"LatestSingleDiagnoses,omitempty" type:"Repeated"`
	// The number of items pending distribution.
	//
	// example:
	//
	// 2
	PendingDistributionCount *int64 `json:"PendingDistributionCount,omitempty" xml:"PendingDistributionCount,omitempty"`
	// The number of pending plan drafts.
	//
	// example:
	//
	// 2
	PendingPlanDrafts *int64 `json:"PendingPlanDrafts,omitempty" xml:"PendingPlanDrafts,omitempty"`
	// The cumulative number of completed single GEO diagnostic nodes, which is not limited by the 30-day window and excludes project monitoring.
	//
	// example:
	//
	// 8
	SingleDiagnosisCount *int64 `json:"SingleDiagnosisCount,omitempty" xml:"SingleDiagnosisCount,omitempty"`
	// The IANA time zone used for the statistical window.
	//
	// example:
	//
	// Asia/Shanghai
	Timezone *string `json:"Timezone,omitempty" xml:"Timezone,omitempty"`
	// The number of records that are missing an available generation time.
	//
	// example:
	//
	// 1
	UnknownGeneratedTimeCount *int64 `json:"UnknownGeneratedTimeCount,omitempty" xml:"UnknownGeneratedTimeCount,omitempty"`
	// The number of records that are missing an available publish time.
	//
	// example:
	//
	// 1
	UnknownPublishedTimeCount *int64 `json:"UnknownPublishedTimeCount,omitempty" xml:"UnknownPublishedTimeCount,omitempty"`
	// The list of unread diagnoses.
	UnreadDiagnoses []*MarketingDiagnosisSummary `json:"UnreadDiagnoses,omitempty" xml:"UnreadDiagnoses,omitempty" type:"Repeated"`
	// The number of unread diagnosis records.
	//
	// example:
	//
	// 2
	UnreadDiagnosisCount *int64 `json:"UnreadDiagnosisCount,omitempty" xml:"UnreadDiagnosisCount,omitempty"`
	// The number of items for which publishing to the official website failed.
	//
	// example:
	//
	// 1
	WebsitePublishFailedCount *int64 `json:"WebsitePublishFailedCount,omitempty" xml:"WebsitePublishFailedCount,omitempty"`
	// The end time of the statistical window, as a Unix timestamp in milliseconds.
	//
	// example:
	//
	// 1795737600000
	WindowEnd *int64 `json:"WindowEnd,omitempty" xml:"WindowEnd,omitempty"`
	// The start time of the statistical window, as a Unix timestamp in milliseconds.
	//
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
