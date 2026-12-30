// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRLSamplesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *ListRLSamplesRequest
	GetEndTime() *string
	SetGlobalStep(v int64) *ListRLSamplesRequest
	GetGlobalStep() *int64
	SetPageNumber(v int32) *ListRLSamplesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListRLSamplesRequest
	GetPageSize() *int32
	SetStartTime(v string) *ListRLSamplesRequest
	GetStartTime() *string
	SetTask(v string) *ListRLSamplesRequest
	GetTask() *string
	SetTrajectoryKind(v string) *ListRLSamplesRequest
	GetTrajectoryKind() *string
}

type ListRLSamplesRequest struct {
	// The end time of the query window in UTC RFC 3339 format. Default value: now.
	//
	// example:
	//
	// 2026-08-07T00:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// Filters evaluation reward events by global step. The value must be a non-negative integer. 0 is a valid value. This parameter can be specified together with Task. If this parameter is specified and TrajectoryKind is set to train, an empty list is returned.
	//
	// example:
	//
	// 12
	GlobalStep *int64 `json:"GlobalStep,omitempty" xml:"GlobalStep,omitempty"`
	// The page number. Pages start from 1. This parameter must be provided together with PageSize. If neither is provided, the default values PageNumber=1 and PageSize=10 are used.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Maximum value: 1000. This parameter must be provided together with PageNumber. If neither is provided, the default value 10 is used.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The start time of the query window in UTC RFC 3339 format. Default value: EndTime-7d.
	//
	// example:
	//
	// 2026-08-04T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// Filters evaluation reward events by exact match of the full task path. The value can be up to 512 characters in length and cannot contain vertical lines or control characters. This parameter can be specified together with GlobalStep. If this parameter is specified and TrajectoryKind is set to train, an empty list is returned.
	//
	// example:
	//
	// math_opensource/train/cot/aime25
	Task *string `json:"Task,omitempty" xml:"Task,omitempty"`
	// The trajectory type. The value is case-sensitive. Set the value to train to select training sampling trajectories, or eval to select evaluation trajectories. If this parameter is omitted or left empty, both types of trajectories are returned.
	//
	// example:
	//
	// train
	TrajectoryKind *string `json:"TrajectoryKind,omitempty" xml:"TrajectoryKind,omitempty"`
}

func (s ListRLSamplesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListRLSamplesRequest) GoString() string {
	return s.String()
}

func (s *ListRLSamplesRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *ListRLSamplesRequest) GetGlobalStep() *int64 {
	return s.GlobalStep
}

func (s *ListRLSamplesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListRLSamplesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListRLSamplesRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ListRLSamplesRequest) GetTask() *string {
	return s.Task
}

func (s *ListRLSamplesRequest) GetTrajectoryKind() *string {
	return s.TrajectoryKind
}

func (s *ListRLSamplesRequest) SetEndTime(v string) *ListRLSamplesRequest {
	s.EndTime = &v
	return s
}

func (s *ListRLSamplesRequest) SetGlobalStep(v int64) *ListRLSamplesRequest {
	s.GlobalStep = &v
	return s
}

func (s *ListRLSamplesRequest) SetPageNumber(v int32) *ListRLSamplesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListRLSamplesRequest) SetPageSize(v int32) *ListRLSamplesRequest {
	s.PageSize = &v
	return s
}

func (s *ListRLSamplesRequest) SetStartTime(v string) *ListRLSamplesRequest {
	s.StartTime = &v
	return s
}

func (s *ListRLSamplesRequest) SetTask(v string) *ListRLSamplesRequest {
	s.Task = &v
	return s
}

func (s *ListRLSamplesRequest) SetTrajectoryKind(v string) *ListRLSamplesRequest {
	s.TrajectoryKind = &v
	return s
}

func (s *ListRLSamplesRequest) Validate() error {
	return dara.Validate(s)
}
