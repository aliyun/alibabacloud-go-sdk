// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iContentPlan interface {
	dara.Model
	String() string
	GoString() string
	SetAdditionalRequirements(v string) *ContentPlan
	GetAdditionalRequirements() *string
	SetAnalysisTaskId(v string) *ContentPlan
	GetAnalysisTaskId() *string
	SetConfigRevision(v int64) *ContentPlan
	GetConfigRevision() *int64
	SetDeliveryMode(v string) *ContentPlan
	GetDeliveryMode() *string
	SetDiagnosisCompletedAt(v int64) *ContentPlan
	GetDiagnosisCompletedAt() *int64
	SetDiagnosisTaskId(v string) *ContentPlan
	GetDiagnosisTaskId() *string
	SetDiagnosisType(v string) *ContentPlan
	GetDiagnosisType() *string
	SetEndDate(v string) *ContentPlan
	GetEndDate() *string
	SetGenerationTaskId(v string) *ContentPlan
	GetGenerationTaskId() *string
	SetPlanId(v string) *ContentPlan
	GetPlanId() *string
	SetProjectId(v string) *ContentPlan
	GetProjectId() *string
	SetPublishFrequency(v int32) *ContentPlan
	GetPublishFrequency() *int32
	SetReportConfigRevision(v int64) *ContentPlan
	GetReportConfigRevision() *int64
	SetStartDate(v string) *ContentPlan
	GetStartDate() *string
	SetStatus(v string) *ContentPlan
	GetStatus() *string
	SetSummary(v string) *ContentPlan
	GetSummary() *string
	SetSupersededBy(v string) *ContentPlan
	GetSupersededBy() *string
	SetTimezone(v string) *ContentPlan
	GetTimezone() *string
	SetWebsiteId(v string) *ContentPlan
	GetWebsiteId() *string
	SetWeekdays(v []*int32) *ContentPlan
	GetWeekdays() []*int32
}

type ContentPlan struct {
	AdditionalRequirements *string `json:"AdditionalRequirements,omitempty" xml:"AdditionalRequirements,omitempty"`
	AnalysisTaskId         *string `json:"AnalysisTaskId,omitempty" xml:"AnalysisTaskId,omitempty"`
	ConfigRevision         *int64  `json:"ConfigRevision,omitempty" xml:"ConfigRevision,omitempty"`
	// example:
	//
	// BOTH
	DeliveryMode         *string `json:"DeliveryMode,omitempty" xml:"DeliveryMode,omitempty"`
	DiagnosisCompletedAt *int64  `json:"DiagnosisCompletedAt,omitempty" xml:"DiagnosisCompletedAt,omitempty"`
	DiagnosisTaskId      *string `json:"DiagnosisTaskId,omitempty" xml:"DiagnosisTaskId,omitempty"`
	DiagnosisType        *string `json:"DiagnosisType,omitempty" xml:"DiagnosisType,omitempty"`
	EndDate              *string `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	GenerationTaskId     *string `json:"GenerationTaskId,omitempty" xml:"GenerationTaskId,omitempty"`
	PlanId               *string `json:"PlanId,omitempty" xml:"PlanId,omitempty"`
	ProjectId            *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	PublishFrequency     *int32  `json:"PublishFrequency,omitempty" xml:"PublishFrequency,omitempty"`
	ReportConfigRevision *int64  `json:"ReportConfigRevision,omitempty" xml:"ReportConfigRevision,omitempty"`
	StartDate            *string `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
	Status               *string `json:"Status,omitempty" xml:"Status,omitempty"`
	Summary              *string `json:"Summary,omitempty" xml:"Summary,omitempty"`
	SupersededBy         *string `json:"SupersededBy,omitempty" xml:"SupersededBy,omitempty"`
	Timezone             *string `json:"Timezone,omitempty" xml:"Timezone,omitempty"`
	// example:
	//
	// WS20261126000000000001
	WebsiteId *string  `json:"WebsiteId,omitempty" xml:"WebsiteId,omitempty"`
	Weekdays  []*int32 `json:"Weekdays,omitempty" xml:"Weekdays,omitempty" type:"Repeated"`
}

func (s ContentPlan) String() string {
	return dara.Prettify(s)
}

func (s ContentPlan) GoString() string {
	return s.String()
}

func (s *ContentPlan) GetAdditionalRequirements() *string {
	return s.AdditionalRequirements
}

func (s *ContentPlan) GetAnalysisTaskId() *string {
	return s.AnalysisTaskId
}

func (s *ContentPlan) GetConfigRevision() *int64 {
	return s.ConfigRevision
}

func (s *ContentPlan) GetDeliveryMode() *string {
	return s.DeliveryMode
}

func (s *ContentPlan) GetDiagnosisCompletedAt() *int64 {
	return s.DiagnosisCompletedAt
}

func (s *ContentPlan) GetDiagnosisTaskId() *string {
	return s.DiagnosisTaskId
}

func (s *ContentPlan) GetDiagnosisType() *string {
	return s.DiagnosisType
}

func (s *ContentPlan) GetEndDate() *string {
	return s.EndDate
}

func (s *ContentPlan) GetGenerationTaskId() *string {
	return s.GenerationTaskId
}

func (s *ContentPlan) GetPlanId() *string {
	return s.PlanId
}

func (s *ContentPlan) GetProjectId() *string {
	return s.ProjectId
}

func (s *ContentPlan) GetPublishFrequency() *int32 {
	return s.PublishFrequency
}

func (s *ContentPlan) GetReportConfigRevision() *int64 {
	return s.ReportConfigRevision
}

func (s *ContentPlan) GetStartDate() *string {
	return s.StartDate
}

func (s *ContentPlan) GetStatus() *string {
	return s.Status
}

func (s *ContentPlan) GetSummary() *string {
	return s.Summary
}

func (s *ContentPlan) GetSupersededBy() *string {
	return s.SupersededBy
}

func (s *ContentPlan) GetTimezone() *string {
	return s.Timezone
}

func (s *ContentPlan) GetWebsiteId() *string {
	return s.WebsiteId
}

func (s *ContentPlan) GetWeekdays() []*int32 {
	return s.Weekdays
}

func (s *ContentPlan) SetAdditionalRequirements(v string) *ContentPlan {
	s.AdditionalRequirements = &v
	return s
}

func (s *ContentPlan) SetAnalysisTaskId(v string) *ContentPlan {
	s.AnalysisTaskId = &v
	return s
}

func (s *ContentPlan) SetConfigRevision(v int64) *ContentPlan {
	s.ConfigRevision = &v
	return s
}

func (s *ContentPlan) SetDeliveryMode(v string) *ContentPlan {
	s.DeliveryMode = &v
	return s
}

func (s *ContentPlan) SetDiagnosisCompletedAt(v int64) *ContentPlan {
	s.DiagnosisCompletedAt = &v
	return s
}

func (s *ContentPlan) SetDiagnosisTaskId(v string) *ContentPlan {
	s.DiagnosisTaskId = &v
	return s
}

func (s *ContentPlan) SetDiagnosisType(v string) *ContentPlan {
	s.DiagnosisType = &v
	return s
}

func (s *ContentPlan) SetEndDate(v string) *ContentPlan {
	s.EndDate = &v
	return s
}

func (s *ContentPlan) SetGenerationTaskId(v string) *ContentPlan {
	s.GenerationTaskId = &v
	return s
}

func (s *ContentPlan) SetPlanId(v string) *ContentPlan {
	s.PlanId = &v
	return s
}

func (s *ContentPlan) SetProjectId(v string) *ContentPlan {
	s.ProjectId = &v
	return s
}

func (s *ContentPlan) SetPublishFrequency(v int32) *ContentPlan {
	s.PublishFrequency = &v
	return s
}

func (s *ContentPlan) SetReportConfigRevision(v int64) *ContentPlan {
	s.ReportConfigRevision = &v
	return s
}

func (s *ContentPlan) SetStartDate(v string) *ContentPlan {
	s.StartDate = &v
	return s
}

func (s *ContentPlan) SetStatus(v string) *ContentPlan {
	s.Status = &v
	return s
}

func (s *ContentPlan) SetSummary(v string) *ContentPlan {
	s.Summary = &v
	return s
}

func (s *ContentPlan) SetSupersededBy(v string) *ContentPlan {
	s.SupersededBy = &v
	return s
}

func (s *ContentPlan) SetTimezone(v string) *ContentPlan {
	s.Timezone = &v
	return s
}

func (s *ContentPlan) SetWebsiteId(v string) *ContentPlan {
	s.WebsiteId = &v
	return s
}

func (s *ContentPlan) SetWeekdays(v []*int32) *ContentPlan {
	s.Weekdays = v
	return s
}

func (s *ContentPlan) Validate() error {
	return dara.Validate(s)
}
