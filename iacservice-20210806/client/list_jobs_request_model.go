// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListJobsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobType(v string) *ListJobsRequest
	GetJobType() *string
	SetPageNumber(v int32) *ListJobsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListJobsRequest
	GetPageSize() *int32
	SetStatus(v string) *ListJobsRequest
	GetStatus() *string
	SetTaskType(v string) *ListJobsRequest
	GetTaskType() *string
}

type ListJobsRequest struct {
	// The job type.
	//
	// example:
	//
	// Default
	JobType *string `json:"jobType,omitempty" xml:"jobType,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of results returned per page. Default value: 20. Minimum value: 1. Maximum value: 100.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The job status. Valid values:
	//
	// - Pending: The initial state after the job is created.
	//
	// - PlanQueued: The job is queued and waiting because no workflow is available after creation.
	//
	// - Planning: The resource job is in the Plan execution phase.
	//
	// - ConfigProactiveInProgress: The compliance pre-check is in progress. This requires the compliance pre-check feature to be enabled for the account.
	//
	// - ConfigProactiveSuccess: The compliance pre-check is successful. This requires the compliance pre-check feature to be enabled for the account.
	//
	// - Planned: The resource job has completed the Plan execution.
	//
	// - PlannedAndFinished: No differences are found after the Plan execution is completed. This is a final state.
	//
	// - Confirmed: The resource job is waiting for confirmation after the Plan execution is completed.
	//
	// - ApplyQueued: The job is queued and waiting because no workflow is available during execution.
	//
	// - Applying: The resource job is in the Apply execution phase.
	//
	// - Applied: The resource job has completed the Apply execution. This is a final state.
	//
	// - Errored: An error occurred during job execution. This is a final state.
	//
	// - Canceled: The job execution is canceled. This is a final state.
	//
	// - Discarded: The plan of the resource job is discarded. This is a final state.
	//
	// - ConfigProactiveFailure: The compliance pre-check fails. This requires the compliance pre-check feature to be enabled for the account.
	//
	// example:
	//
	// Errored
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The task type. Valid values:
	//
	// - Task: Regular task. This is the default value.
	//
	// - SceneTestingTask: Scenario-based testing task.
	//
	// example:
	//
	// SceneTestingTask
	TaskType *string `json:"taskType,omitempty" xml:"taskType,omitempty"`
}

func (s ListJobsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListJobsRequest) GoString() string {
	return s.String()
}

func (s *ListJobsRequest) GetJobType() *string {
	return s.JobType
}

func (s *ListJobsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListJobsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListJobsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListJobsRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *ListJobsRequest) SetJobType(v string) *ListJobsRequest {
	s.JobType = &v
	return s
}

func (s *ListJobsRequest) SetPageNumber(v int32) *ListJobsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListJobsRequest) SetPageSize(v int32) *ListJobsRequest {
	s.PageSize = &v
	return s
}

func (s *ListJobsRequest) SetStatus(v string) *ListJobsRequest {
	s.Status = &v
	return s
}

func (s *ListJobsRequest) SetTaskType(v string) *ListJobsRequest {
	s.TaskType = &v
	return s
}

func (s *ListJobsRequest) Validate() error {
	return dara.Validate(s)
}
