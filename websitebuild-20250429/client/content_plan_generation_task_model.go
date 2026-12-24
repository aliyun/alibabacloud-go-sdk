// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iContentPlanGenerationTask interface {
	dara.Model
	String() string
	GoString() string
	SetAnalysis(v *ContentPlanGenerationTaskAnalysis) *ContentPlanGenerationTask
	GetAnalysis() *ContentPlanGenerationTaskAnalysis
	SetAnalysisTaskId(v string) *ContentPlanGenerationTask
	GetAnalysisTaskId() *string
	SetConfigRevision(v int64) *ContentPlanGenerationTask
	GetConfigRevision() *int64
	SetDiagnosisTaskId(v string) *ContentPlanGenerationTask
	GetDiagnosisTaskId() *string
	SetErrorCode(v string) *ContentPlanGenerationTask
	GetErrorCode() *string
	SetErrorMessage(v string) *ContentPlanGenerationTask
	GetErrorMessage() *string
	SetPlanId(v string) *ContentPlanGenerationTask
	GetPlanId() *string
	SetProgress(v int32) *ContentPlanGenerationTask
	GetProgress() *int32
	SetProjectId(v string) *ContentPlanGenerationTask
	GetProjectId() *string
	SetReportConfigRevision(v int64) *ContentPlanGenerationTask
	GetReportConfigRevision() *int64
	SetStaleConfig(v bool) *ContentPlanGenerationTask
	GetStaleConfig() *bool
	SetStatus(v string) *ContentPlanGenerationTask
	GetStatus() *string
	SetSubmittedAt(v int64) *ContentPlanGenerationTask
	GetSubmittedAt() *int64
	SetTaskId(v string) *ContentPlanGenerationTask
	GetTaskId() *string
	SetTaskType(v string) *ContentPlanGenerationTask
	GetTaskType() *string
	SetUpdatedAt(v int64) *ContentPlanGenerationTask
	GetUpdatedAt() *int64
}

type ContentPlanGenerationTask struct {
	Analysis             *ContentPlanGenerationTaskAnalysis `json:"Analysis,omitempty" xml:"Analysis,omitempty" type:"Struct"`
	AnalysisTaskId       *string                            `json:"AnalysisTaskId,omitempty" xml:"AnalysisTaskId,omitempty"`
	ConfigRevision       *int64                             `json:"ConfigRevision,omitempty" xml:"ConfigRevision,omitempty"`
	DiagnosisTaskId      *string                            `json:"DiagnosisTaskId,omitempty" xml:"DiagnosisTaskId,omitempty"`
	ErrorCode            *string                            `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	ErrorMessage         *string                            `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	PlanId               *string                            `json:"PlanId,omitempty" xml:"PlanId,omitempty"`
	Progress             *int32                             `json:"Progress,omitempty" xml:"Progress,omitempty"`
	ProjectId            *string                            `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	ReportConfigRevision *int64                             `json:"ReportConfigRevision,omitempty" xml:"ReportConfigRevision,omitempty"`
	StaleConfig          *bool                              `json:"StaleConfig,omitempty" xml:"StaleConfig,omitempty"`
	Status               *string                            `json:"Status,omitempty" xml:"Status,omitempty"`
	SubmittedAt          *int64                             `json:"SubmittedAt,omitempty" xml:"SubmittedAt,omitempty"`
	TaskId               *string                            `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	TaskType             *string                            `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
	UpdatedAt            *int64                             `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
}

func (s ContentPlanGenerationTask) String() string {
	return dara.Prettify(s)
}

func (s ContentPlanGenerationTask) GoString() string {
	return s.String()
}

func (s *ContentPlanGenerationTask) GetAnalysis() *ContentPlanGenerationTaskAnalysis {
	return s.Analysis
}

func (s *ContentPlanGenerationTask) GetAnalysisTaskId() *string {
	return s.AnalysisTaskId
}

func (s *ContentPlanGenerationTask) GetConfigRevision() *int64 {
	return s.ConfigRevision
}

func (s *ContentPlanGenerationTask) GetDiagnosisTaskId() *string {
	return s.DiagnosisTaskId
}

func (s *ContentPlanGenerationTask) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ContentPlanGenerationTask) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ContentPlanGenerationTask) GetPlanId() *string {
	return s.PlanId
}

func (s *ContentPlanGenerationTask) GetProgress() *int32 {
	return s.Progress
}

func (s *ContentPlanGenerationTask) GetProjectId() *string {
	return s.ProjectId
}

func (s *ContentPlanGenerationTask) GetReportConfigRevision() *int64 {
	return s.ReportConfigRevision
}

func (s *ContentPlanGenerationTask) GetStaleConfig() *bool {
	return s.StaleConfig
}

func (s *ContentPlanGenerationTask) GetStatus() *string {
	return s.Status
}

func (s *ContentPlanGenerationTask) GetSubmittedAt() *int64 {
	return s.SubmittedAt
}

func (s *ContentPlanGenerationTask) GetTaskId() *string {
	return s.TaskId
}

func (s *ContentPlanGenerationTask) GetTaskType() *string {
	return s.TaskType
}

func (s *ContentPlanGenerationTask) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *ContentPlanGenerationTask) SetAnalysis(v *ContentPlanGenerationTaskAnalysis) *ContentPlanGenerationTask {
	s.Analysis = v
	return s
}

func (s *ContentPlanGenerationTask) SetAnalysisTaskId(v string) *ContentPlanGenerationTask {
	s.AnalysisTaskId = &v
	return s
}

func (s *ContentPlanGenerationTask) SetConfigRevision(v int64) *ContentPlanGenerationTask {
	s.ConfigRevision = &v
	return s
}

func (s *ContentPlanGenerationTask) SetDiagnosisTaskId(v string) *ContentPlanGenerationTask {
	s.DiagnosisTaskId = &v
	return s
}

func (s *ContentPlanGenerationTask) SetErrorCode(v string) *ContentPlanGenerationTask {
	s.ErrorCode = &v
	return s
}

func (s *ContentPlanGenerationTask) SetErrorMessage(v string) *ContentPlanGenerationTask {
	s.ErrorMessage = &v
	return s
}

func (s *ContentPlanGenerationTask) SetPlanId(v string) *ContentPlanGenerationTask {
	s.PlanId = &v
	return s
}

func (s *ContentPlanGenerationTask) SetProgress(v int32) *ContentPlanGenerationTask {
	s.Progress = &v
	return s
}

func (s *ContentPlanGenerationTask) SetProjectId(v string) *ContentPlanGenerationTask {
	s.ProjectId = &v
	return s
}

func (s *ContentPlanGenerationTask) SetReportConfigRevision(v int64) *ContentPlanGenerationTask {
	s.ReportConfigRevision = &v
	return s
}

func (s *ContentPlanGenerationTask) SetStaleConfig(v bool) *ContentPlanGenerationTask {
	s.StaleConfig = &v
	return s
}

func (s *ContentPlanGenerationTask) SetStatus(v string) *ContentPlanGenerationTask {
	s.Status = &v
	return s
}

func (s *ContentPlanGenerationTask) SetSubmittedAt(v int64) *ContentPlanGenerationTask {
	s.SubmittedAt = &v
	return s
}

func (s *ContentPlanGenerationTask) SetTaskId(v string) *ContentPlanGenerationTask {
	s.TaskId = &v
	return s
}

func (s *ContentPlanGenerationTask) SetTaskType(v string) *ContentPlanGenerationTask {
	s.TaskType = &v
	return s
}

func (s *ContentPlanGenerationTask) SetUpdatedAt(v int64) *ContentPlanGenerationTask {
	s.UpdatedAt = &v
	return s
}

func (s *ContentPlanGenerationTask) Validate() error {
	if s.Analysis != nil {
		if err := s.Analysis.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ContentPlanGenerationTaskAnalysis struct {
	Modules               []*ContentPlanGenerationTaskAnalysisModules `json:"Modules,omitempty" xml:"Modules,omitempty" type:"Repeated"`
	ReferenceWritingNotes []*string                                   `json:"ReferenceWritingNotes,omitempty" xml:"ReferenceWritingNotes,omitempty" type:"Repeated"`
	Summary               *string                                     `json:"Summary,omitempty" xml:"Summary,omitempty"`
}

func (s ContentPlanGenerationTaskAnalysis) String() string {
	return dara.Prettify(s)
}

func (s ContentPlanGenerationTaskAnalysis) GoString() string {
	return s.String()
}

func (s *ContentPlanGenerationTaskAnalysis) GetModules() []*ContentPlanGenerationTaskAnalysisModules {
	return s.Modules
}

func (s *ContentPlanGenerationTaskAnalysis) GetReferenceWritingNotes() []*string {
	return s.ReferenceWritingNotes
}

func (s *ContentPlanGenerationTaskAnalysis) GetSummary() *string {
	return s.Summary
}

func (s *ContentPlanGenerationTaskAnalysis) SetModules(v []*ContentPlanGenerationTaskAnalysisModules) *ContentPlanGenerationTaskAnalysis {
	s.Modules = v
	return s
}

func (s *ContentPlanGenerationTaskAnalysis) SetReferenceWritingNotes(v []*string) *ContentPlanGenerationTaskAnalysis {
	s.ReferenceWritingNotes = v
	return s
}

func (s *ContentPlanGenerationTaskAnalysis) SetSummary(v string) *ContentPlanGenerationTaskAnalysis {
	s.Summary = &v
	return s
}

func (s *ContentPlanGenerationTaskAnalysis) Validate() error {
	if s.Modules != nil {
		for _, item := range s.Modules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ContentPlanGenerationTaskAnalysisModules struct {
	Content      *string   `json:"Content,omitempty" xml:"Content,omitempty"`
	KeyQuestions []*string `json:"KeyQuestions,omitempty" xml:"KeyQuestions,omitempty" type:"Repeated"`
	Title        *string   `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s ContentPlanGenerationTaskAnalysisModules) String() string {
	return dara.Prettify(s)
}

func (s ContentPlanGenerationTaskAnalysisModules) GoString() string {
	return s.String()
}

func (s *ContentPlanGenerationTaskAnalysisModules) GetContent() *string {
	return s.Content
}

func (s *ContentPlanGenerationTaskAnalysisModules) GetKeyQuestions() []*string {
	return s.KeyQuestions
}

func (s *ContentPlanGenerationTaskAnalysisModules) GetTitle() *string {
	return s.Title
}

func (s *ContentPlanGenerationTaskAnalysisModules) SetContent(v string) *ContentPlanGenerationTaskAnalysisModules {
	s.Content = &v
	return s
}

func (s *ContentPlanGenerationTaskAnalysisModules) SetKeyQuestions(v []*string) *ContentPlanGenerationTaskAnalysisModules {
	s.KeyQuestions = v
	return s
}

func (s *ContentPlanGenerationTaskAnalysisModules) SetTitle(v string) *ContentPlanGenerationTaskAnalysisModules {
	s.Title = &v
	return s
}

func (s *ContentPlanGenerationTaskAnalysisModules) Validate() error {
	return dara.Validate(s)
}
