// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAnalysisTask interface {
	dara.Model
	String() string
	GoString() string
	SetCompletedAt(v int64) *AnalysisTask
	GetCompletedAt() *int64
	SetCreatedAt(v int64) *AnalysisTask
	GetCreatedAt() *int64
	SetErrorCode(v string) *AnalysisTask
	GetErrorCode() *string
	SetErrorMessage(v string) *AnalysisTask
	GetErrorMessage() *string
	SetReport(v map[string]interface{}) *AnalysisTask
	GetReport() map[string]interface{}
	SetSelectedCount(v int32) *AnalysisTask
	GetSelectedCount() *int32
	SetStatus(v string) *AnalysisTask
	GetStatus() *string
	SetTaskId(v string) *AnalysisTask
	GetTaskId() *string
	SetTaskName(v string) *AnalysisTask
	GetTaskName() *string
	SetTaskType(v string) *AnalysisTask
	GetTaskType() *string
}

type AnalysisTask struct {
	// example:
	//
	// 1789747260000
	CompletedAt *int64 `json:"completedAt,omitempty" xml:"completedAt,omitempty"`
	// example:
	//
	// 1789747200000
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// example:
	//
	// NO_VALID_ATTRIBUTION_LABEL
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// example:
	//
	// No valid attribution label was found
	ErrorMessage *string                `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	Report       map[string]interface{} `json:"report,omitempty" xml:"report,omitempty"`
	// example:
	//
	// 20
	SelectedCount *int32 `json:"selectedCount,omitempty" xml:"selectedCount,omitempty"`
	// example:
	//
	// SUCCEEDED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// example:
	//
	// analysis-task-8b36f2e2b1f94f9c91ce7a4b0f6d9c25
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// example:
	//
	// 低分样本归因分析
	TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
	// example:
	//
	// ATTRIBUTION_SUMMARY
	TaskType *string `json:"taskType,omitempty" xml:"taskType,omitempty"`
}

func (s AnalysisTask) String() string {
	return dara.Prettify(s)
}

func (s AnalysisTask) GoString() string {
	return s.String()
}

func (s *AnalysisTask) GetCompletedAt() *int64 {
	return s.CompletedAt
}

func (s *AnalysisTask) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *AnalysisTask) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *AnalysisTask) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *AnalysisTask) GetReport() map[string]interface{} {
	return s.Report
}

func (s *AnalysisTask) GetSelectedCount() *int32 {
	return s.SelectedCount
}

func (s *AnalysisTask) GetStatus() *string {
	return s.Status
}

func (s *AnalysisTask) GetTaskId() *string {
	return s.TaskId
}

func (s *AnalysisTask) GetTaskName() *string {
	return s.TaskName
}

func (s *AnalysisTask) GetTaskType() *string {
	return s.TaskType
}

func (s *AnalysisTask) SetCompletedAt(v int64) *AnalysisTask {
	s.CompletedAt = &v
	return s
}

func (s *AnalysisTask) SetCreatedAt(v int64) *AnalysisTask {
	s.CreatedAt = &v
	return s
}

func (s *AnalysisTask) SetErrorCode(v string) *AnalysisTask {
	s.ErrorCode = &v
	return s
}

func (s *AnalysisTask) SetErrorMessage(v string) *AnalysisTask {
	s.ErrorMessage = &v
	return s
}

func (s *AnalysisTask) SetReport(v map[string]interface{}) *AnalysisTask {
	s.Report = v
	return s
}

func (s *AnalysisTask) SetSelectedCount(v int32) *AnalysisTask {
	s.SelectedCount = &v
	return s
}

func (s *AnalysisTask) SetStatus(v string) *AnalysisTask {
	s.Status = &v
	return s
}

func (s *AnalysisTask) SetTaskId(v string) *AnalysisTask {
	s.TaskId = &v
	return s
}

func (s *AnalysisTask) SetTaskName(v string) *AnalysisTask {
	s.TaskName = &v
	return s
}

func (s *AnalysisTask) SetTaskType(v string) *AnalysisTask {
	s.TaskType = &v
	return s
}

func (s *AnalysisTask) Validate() error {
	return dara.Validate(s)
}
