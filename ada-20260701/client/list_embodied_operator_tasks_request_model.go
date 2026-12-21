// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEmbodiedOperatorTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKeyword(v string) *ListEmbodiedOperatorTasksRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListEmbodiedOperatorTasksRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListEmbodiedOperatorTasksRequest
	GetNextToken() *string
	SetOperatorId(v string) *ListEmbodiedOperatorTasksRequest
	GetOperatorId() *string
	SetStatuses(v string) *ListEmbodiedOperatorTasksRequest
	GetStatuses() *string
}

type ListEmbodiedOperatorTasksRequest struct {
	// Optional. Matches the prefix of the task name, task or operator ID, Chinese display name of the operator, or visible dataset name. The match is case-insensitive. The length is 1 to 255 characters. Omit this parameter if filtering is not required.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// qc-demo
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// Optional. The maximum number of entries to return per page. Default value: `20`. If you pass `0`, the default value is used. If the value is greater than `100`, it is processed as `100`.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// Optional. The NextToken returned from the previous page. It is bound to the current filter conditions. You can adjust MaxResults for subsequent pages. If you change the filter conditions, you must omit this parameter to restart pagination.
	//
	// example:
	//
	// eyJvZmZzZXQiOjIwfQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// Optional. Filters tasks for a specified operator exactly. If not provided, tasks for all operators are returned. The filter is executed before pagination, and the same filter conditions must be maintained for subsequent pages.
	//
	// example:
	//
	// embodied_precheck_mc
	OperatorId *string `json:"OperatorId,omitempty" xml:"OperatorId,omitempty"`
	// Optional. A comma-separated list of lowercase status values. Valid values: `accepted`, `submitting`, `queued`, `running`, `cancelling`, `succeeded`, `failed`, `cancelled`, and `unknown`. Only matched records are returned. Omit this parameter if filtering is not required. Empty strings are not accepted. Invalid values return a `400 InvalidParameter` error.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// running,succeeded
	Statuses *string `json:"Statuses,omitempty" xml:"Statuses,omitempty"`
}

func (s ListEmbodiedOperatorTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s ListEmbodiedOperatorTasksRequest) GoString() string {
	return s.String()
}

func (s *ListEmbodiedOperatorTasksRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListEmbodiedOperatorTasksRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEmbodiedOperatorTasksRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEmbodiedOperatorTasksRequest) GetOperatorId() *string {
	return s.OperatorId
}

func (s *ListEmbodiedOperatorTasksRequest) GetStatuses() *string {
	return s.Statuses
}

func (s *ListEmbodiedOperatorTasksRequest) SetKeyword(v string) *ListEmbodiedOperatorTasksRequest {
	s.Keyword = &v
	return s
}

func (s *ListEmbodiedOperatorTasksRequest) SetMaxResults(v int32) *ListEmbodiedOperatorTasksRequest {
	s.MaxResults = &v
	return s
}

func (s *ListEmbodiedOperatorTasksRequest) SetNextToken(v string) *ListEmbodiedOperatorTasksRequest {
	s.NextToken = &v
	return s
}

func (s *ListEmbodiedOperatorTasksRequest) SetOperatorId(v string) *ListEmbodiedOperatorTasksRequest {
	s.OperatorId = &v
	return s
}

func (s *ListEmbodiedOperatorTasksRequest) SetStatuses(v string) *ListEmbodiedOperatorTasksRequest {
	s.Statuses = &v
	return s
}

func (s *ListEmbodiedOperatorTasksRequest) Validate() error {
	return dara.Validate(s)
}
