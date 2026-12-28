// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRcaTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleId(v string) *ListRcaTasksRequest
	GetAlertRuleId() *string
	SetIncidentUuid(v string) *ListRcaTasksRequest
	GetIncidentUuid() *string
	SetMaxResults(v int32) *ListRcaTasksRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListRcaTasksRequest
	GetNextToken() *string
	SetTaskId(v string) *ListRcaTasksRequest
	GetTaskId() *string
	SetTransId(v string) *ListRcaTasksRequest
	GetTransId() *string
	SetWorkspace(v string) *ListRcaTasksRequest
	GetWorkspace() *string
}

type ListRcaTasksRequest struct {
	// alertRuleId
	//
	// example:
	//
	// 12345
	AlertRuleId *string `json:"alertRuleId,omitempty" xml:"alertRuleId,omitempty"`
	// incidentUuid
	//
	// example:
	//
	// incident-xxx
	IncidentUuid *string `json:"incidentUuid,omitempty" xml:"incidentUuid,omitempty"`
	// The maximum number of nodes to return per page when paging is used in a paged query. Default value: 20.
	//
	// example:
	//
	// 2
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The paging cursor used for a paged query by event or alert. You can omit this parameter for the first query. To query the next page, pass the nextToken value from the previous response.
	//
	// example:
	//
	// cmNhLXBhZ2UtMi1zYW1wbGU=
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// taskId
	//
	// example:
	//
	// task-xxx
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// transId
	//
	// example:
	//
	// trans-xxx
	TransId *string `json:"transId,omitempty" xml:"transId,omitempty"`
	// The name of the workspace to which the tasks to query belong.
	//
	// This parameter is required.
	//
	// example:
	//
	// test-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListRcaTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s ListRcaTasksRequest) GoString() string {
	return s.String()
}

func (s *ListRcaTasksRequest) GetAlertRuleId() *string {
	return s.AlertRuleId
}

func (s *ListRcaTasksRequest) GetIncidentUuid() *string {
	return s.IncidentUuid
}

func (s *ListRcaTasksRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListRcaTasksRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListRcaTasksRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *ListRcaTasksRequest) GetTransId() *string {
	return s.TransId
}

func (s *ListRcaTasksRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListRcaTasksRequest) SetAlertRuleId(v string) *ListRcaTasksRequest {
	s.AlertRuleId = &v
	return s
}

func (s *ListRcaTasksRequest) SetIncidentUuid(v string) *ListRcaTasksRequest {
	s.IncidentUuid = &v
	return s
}

func (s *ListRcaTasksRequest) SetMaxResults(v int32) *ListRcaTasksRequest {
	s.MaxResults = &v
	return s
}

func (s *ListRcaTasksRequest) SetNextToken(v string) *ListRcaTasksRequest {
	s.NextToken = &v
	return s
}

func (s *ListRcaTasksRequest) SetTaskId(v string) *ListRcaTasksRequest {
	s.TaskId = &v
	return s
}

func (s *ListRcaTasksRequest) SetTransId(v string) *ListRcaTasksRequest {
	s.TransId = &v
	return s
}

func (s *ListRcaTasksRequest) SetWorkspace(v string) *ListRcaTasksRequest {
	s.Workspace = &v
	return s
}

func (s *ListRcaTasksRequest) Validate() error {
	return dara.Validate(s)
}
