// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBlueprintId(v string) *ListTasksRequest
	GetBlueprintId() *string
	SetEndTime(v int64) *ListTasksRequest
	GetEndTime() *int64
	SetMaxResults(v int32) *ListTasksRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListTasksRequest
	GetNextToken() *string
	SetStartTime(v int64) *ListTasksRequest
	GetStartTime() *int64
	SetStatus(v string) *ListTasksRequest
	GetStatus() *string
}

type ListTasksRequest struct {
	// The ID of the blueprint used to filter tasks. Specify the ID of a blueprint in the mission to query the execution tasks of the blueprint.
	//
	// example:
	//
	// ca
	BlueprintId *string `json:"blueprintId,omitempty" xml:"blueprintId,omitempty"`
	// The upper limit of the task trigger time, inclusive. Use a UNIX timestamp in milliseconds. You can set the upper limit separately. When specified together with startTime, the value must be greater than or equal to startTime.
	//
	// example:
	//
	// 1769904000000
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The maximum number of tasks to return per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. You can leave this parameter empty when you query the first page. To query the next page, pass the nextToken value returned in the previous response as is.
	//
	// example:
	//
	// cmF3LW90cy1uZXh0LXRva2Vu
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The lower limit of the task trigger time, inclusive. Use a UNIX timestamp in milliseconds. When you set a positive lower limit, you must also specify an endTime that is greater than or equal to it.
	//
	// example:
	//
	// 1767225600000
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The single status used to filter tasks. Common values include `ready` (pending), `running` (running), `completed` (completed), `failed` (failed), `cancelled` (cancelled), `timeout` (timed out), and `suspended` (suspended).
	//
	// example:
	//
	// failed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTasksRequest) GoString() string {
	return s.String()
}

func (s *ListTasksRequest) GetBlueprintId() *string {
	return s.BlueprintId
}

func (s *ListTasksRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListTasksRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTasksRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTasksRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListTasksRequest) GetStatus() *string {
	return s.Status
}

func (s *ListTasksRequest) SetBlueprintId(v string) *ListTasksRequest {
	s.BlueprintId = &v
	return s
}

func (s *ListTasksRequest) SetEndTime(v int64) *ListTasksRequest {
	s.EndTime = &v
	return s
}

func (s *ListTasksRequest) SetMaxResults(v int32) *ListTasksRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTasksRequest) SetNextToken(v string) *ListTasksRequest {
	s.NextToken = &v
	return s
}

func (s *ListTasksRequest) SetStartTime(v int64) *ListTasksRequest {
	s.StartTime = &v
	return s
}

func (s *ListTasksRequest) SetStatus(v string) *ListTasksRequest {
	s.Status = &v
	return s
}

func (s *ListTasksRequest) Validate() error {
	return dara.Validate(s)
}
