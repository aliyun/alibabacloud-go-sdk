// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPipelinesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListPipelinesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListPipelinesRequest
	GetNextToken() *string
	SetPipelineKind(v string) *ListPipelinesRequest
	GetPipelineKind() *string
	SetPipelineName(v string) *ListPipelinesRequest
	GetPipelineName() *string
	SetScheduleStatus(v string) *ListPipelinesRequest
	GetScheduleStatus() *string
	SetScheduleType(v string) *ListPipelinesRequest
	GetScheduleType() *string
	SetSinkName(v string) *ListPipelinesRequest
	GetSinkName() *string
}

type ListPipelinesRequest struct {
	// The maximum number of pipelines to return in the current request. Default value: 20. Maximum value: 100.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Pass the nextToken value from the previous response to retrieve the next page. Do not specify this parameter for the first request.
	//
	// example:
	//
	// MTIzNDU2Nzg5MA==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The pipeline type used for filtering. Valid values: PROCESSING (data processing) and ORCHESTRATION (orchestration task). Default value: PROCESSING.
	//
	// example:
	//
	// ORCHESTRATION
	PipelineKind *string `json:"pipelineKind,omitempty" xml:"pipelineKind,omitempty"`
	// The pipeline name used for filtering. Exact match is supported. If you do not specify this parameter, pipelines are not filtered by name.
	//
	// example:
	//
	// my-pipeline
	PipelineName *string `json:"pipelineName,omitempty" xml:"pipelineName,omitempty"`
	// The schedule status used for filtering. Valid values: None (no schedule), Active, Paused, and Terminated. If you do not specify this parameter, pipelines are not filtered by schedule status.
	//
	// example:
	//
	// Active
	ScheduleStatus *string `json:"scheduleStatus,omitempty" xml:"scheduleStatus,omitempty"`
	// The schedule type used for filtering. Valid values: RunOnce (single execution) and Scheduled (periodic scheduling). If you do not specify this parameter, pipelines are not filtered by schedule type.
	//
	// example:
	//
	// RunOnce
	ScheduleType *string `json:"scheduleType,omitempty" xml:"scheduleType,omitempty"`
	// The name of the output dataset used for exact match filtering. This parameter matches regular sinks, conditional branch sinks, and default sinks. If you do not specify this parameter, pipelines are not filtered by sink name.
	//
	// example:
	//
	// my-dataset
	SinkName *string `json:"sinkName,omitempty" xml:"sinkName,omitempty"`
}

func (s ListPipelinesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesRequest) GoString() string {
	return s.String()
}

func (s *ListPipelinesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListPipelinesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListPipelinesRequest) GetPipelineKind() *string {
	return s.PipelineKind
}

func (s *ListPipelinesRequest) GetPipelineName() *string {
	return s.PipelineName
}

func (s *ListPipelinesRequest) GetScheduleStatus() *string {
	return s.ScheduleStatus
}

func (s *ListPipelinesRequest) GetScheduleType() *string {
	return s.ScheduleType
}

func (s *ListPipelinesRequest) GetSinkName() *string {
	return s.SinkName
}

func (s *ListPipelinesRequest) SetMaxResults(v int32) *ListPipelinesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListPipelinesRequest) SetNextToken(v string) *ListPipelinesRequest {
	s.NextToken = &v
	return s
}

func (s *ListPipelinesRequest) SetPipelineKind(v string) *ListPipelinesRequest {
	s.PipelineKind = &v
	return s
}

func (s *ListPipelinesRequest) SetPipelineName(v string) *ListPipelinesRequest {
	s.PipelineName = &v
	return s
}

func (s *ListPipelinesRequest) SetScheduleStatus(v string) *ListPipelinesRequest {
	s.ScheduleStatus = &v
	return s
}

func (s *ListPipelinesRequest) SetScheduleType(v string) *ListPipelinesRequest {
	s.ScheduleType = &v
	return s
}

func (s *ListPipelinesRequest) SetSinkName(v string) *ListPipelinesRequest {
	s.SinkName = &v
	return s
}

func (s *ListPipelinesRequest) Validate() error {
	return dara.Validate(s)
}
