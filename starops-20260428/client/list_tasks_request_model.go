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
	// The ID of the blueprint used to exactly filter tasks.
	//
	// example:
	//
	// cron-daily-check
	BlueprintId *string `json:"blueprintId,omitempty" xml:"blueprintId,omitempty"`
	// The end time of the query used to filter tasks by trigger time. The value is a UNIX timestamp in milliseconds, inclusive. If specified along with startTime, it must be greater than or equal to startTime.
	//
	// example:
	//
	// 1780358400000
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The maximum number of records to return per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor token. Pass the nextToken value returned from the previous query to retrieve the next page of results.
	//
	// example:
	//
	// eyJpZCI6MTAwfQ
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The start time of the query used to filter tasks by trigger time. The value is a UNIX timestamp in milliseconds, inclusive. If you specify startTime, you must also specify endTime, and endTime must be greater than or equal to startTime.
	//
	// example:
	//
	// 1780272000000
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The task status used for filtering. Valid values:
	//
	// - ready: Pending.
	//
	// - running: Running.
	//
	// - completed: Completed.
	//
	// - failed: Failed.
	//
	// - cancelled: Canceled.
	//
	// - timeout: Timed out.
	//
	// - suspended: Suspended.
	//
	// example:
	//
	// completed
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
