// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOptimizeTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetHasActiveRun(v bool) *ListOptimizeTasksRequest
	GetHasActiveRun() *bool
	SetMaxResults(v int32) *ListOptimizeTasksRequest
	GetMaxResults() *int32
	SetNamePrefix(v string) *ListOptimizeTasksRequest
	GetNamePrefix() *string
	SetNextToken(v string) *ListOptimizeTasksRequest
	GetNextToken() *string
	SetStatus(v string) *ListOptimizeTasksRequest
	GetStatus() *string
	SetType(v string) *ListOptimizeTasksRequest
	GetType() *string
}

type ListOptimizeTasksRequest struct {
	// Specifies whether to query only tasks with active runs. If you set this parameter to true, only optimization tasks with queued or running instances are returned, including instances that are being published or automatically applied. If this parameter is omitted, tasks are not filtered by run status. The value false is not supported.
	//
	// example:
	//
	// true
	HasActiveRun *bool `json:"hasActiveRun,omitempty" xml:"hasActiveRun,omitempty"`
	// The maximum number of entries to return. Default value: 20. Maximum value: 100.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The prefix of the task name used for exact match. The match is case-sensitive and supports up to 128 characters. Underscores and percent signs are matched as literal characters. If this parameter is omitted, no filtering is applied.
	//
	// example:
	//
	// opt_my_project_
	NamePrefix *string `json:"namePrefix,omitempty" xml:"namePrefix,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// MTIzNDU2Nzg5MA==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The task status used to filter results.
	//
	// example:
	//
	// Enabled
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The task type used to filter results.
	//
	// example:
	//
	// EfficiencyAnalysis
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListOptimizeTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s ListOptimizeTasksRequest) GoString() string {
	return s.String()
}

func (s *ListOptimizeTasksRequest) GetHasActiveRun() *bool {
	return s.HasActiveRun
}

func (s *ListOptimizeTasksRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListOptimizeTasksRequest) GetNamePrefix() *string {
	return s.NamePrefix
}

func (s *ListOptimizeTasksRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListOptimizeTasksRequest) GetStatus() *string {
	return s.Status
}

func (s *ListOptimizeTasksRequest) GetType() *string {
	return s.Type
}

func (s *ListOptimizeTasksRequest) SetHasActiveRun(v bool) *ListOptimizeTasksRequest {
	s.HasActiveRun = &v
	return s
}

func (s *ListOptimizeTasksRequest) SetMaxResults(v int32) *ListOptimizeTasksRequest {
	s.MaxResults = &v
	return s
}

func (s *ListOptimizeTasksRequest) SetNamePrefix(v string) *ListOptimizeTasksRequest {
	s.NamePrefix = &v
	return s
}

func (s *ListOptimizeTasksRequest) SetNextToken(v string) *ListOptimizeTasksRequest {
	s.NextToken = &v
	return s
}

func (s *ListOptimizeTasksRequest) SetStatus(v string) *ListOptimizeTasksRequest {
	s.Status = &v
	return s
}

func (s *ListOptimizeTasksRequest) SetType(v string) *ListOptimizeTasksRequest {
	s.Type = &v
	return s
}

func (s *ListOptimizeTasksRequest) Validate() error {
	return dara.Validate(s)
}
