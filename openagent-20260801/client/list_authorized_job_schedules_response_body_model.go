// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAuthorizedJobSchedulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAuthorizedJobSchedulesResponseBodyData) *ListAuthorizedJobSchedulesResponseBody
	GetData() *ListAuthorizedJobSchedulesResponseBodyData
	SetErrorCode(v string) *ListAuthorizedJobSchedulesResponseBody
	GetErrorCode() *string
	SetHttpStatusCode(v int) *ListAuthorizedJobSchedulesResponseBody
	GetHttpStatusCode() *int
	SetMessage(v string) *ListAuthorizedJobSchedulesResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListAuthorizedJobSchedulesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListAuthorizedJobSchedulesResponseBody
	GetSuccess() *bool
}

type ListAuthorizedJobSchedulesResponseBody struct {
	// The paginated list of scheduled tasks for which you have artifact viewing permissions.
	//
	// This parameter is required.
	Data *ListAuthorizedJobSchedulesResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The business error code. This field is not returned when the request is successful.
	//
	// example:
	//
	// InvalidParameter
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The HTTP status code. This field is not returned when the request is successful.
	//
	// example:
	//
	// 400
	HttpStatusCode *int `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The error message. This field is not returned when the request is successful.
	//
	// example:
	//
	// The request parameters are invalid
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID, which is used to locate and troubleshoot issues.
	//
	// This parameter is required.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates success.
	//
	// This parameter is required.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ListAuthorizedJobSchedulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAuthorizedJobSchedulesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAuthorizedJobSchedulesResponseBody) GetData() *ListAuthorizedJobSchedulesResponseBodyData {
	return s.Data
}

func (s *ListAuthorizedJobSchedulesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAuthorizedJobSchedulesResponseBody) GetHttpStatusCode() *int {
	return s.HttpStatusCode
}

func (s *ListAuthorizedJobSchedulesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListAuthorizedJobSchedulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAuthorizedJobSchedulesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListAuthorizedJobSchedulesResponseBody) SetData(v *ListAuthorizedJobSchedulesResponseBodyData) *ListAuthorizedJobSchedulesResponseBody {
	s.Data = v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBody) SetErrorCode(v string) *ListAuthorizedJobSchedulesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBody) SetHttpStatusCode(v int) *ListAuthorizedJobSchedulesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBody) SetMessage(v string) *ListAuthorizedJobSchedulesResponseBody {
	s.Message = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBody) SetRequestId(v string) *ListAuthorizedJobSchedulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBody) SetSuccess(v bool) *ListAuthorizedJobSchedulesResponseBody {
	s.Success = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAuthorizedJobSchedulesResponseBodyData struct {
	// The list of scheduled tasks for which you have artifact viewing permissions and that have valid artifacts.
	//
	// This parameter is required.
	JobSchedules []*ListAuthorizedJobSchedulesResponseBodyDataJobSchedules `json:"jobSchedules,omitempty" xml:"jobSchedules,omitempty" type:"Repeated"`
	// The maximum number of entries per page that takes effect for this query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor for the next page. If the last page is reached or the result is empty, null is returned.
	//
	// This parameter is required.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// eyJ2IjoyLCJpZCI6MTIzNDV9
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListAuthorizedJobSchedulesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAuthorizedJobSchedulesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAuthorizedJobSchedulesResponseBodyData) GetJobSchedules() []*ListAuthorizedJobSchedulesResponseBodyDataJobSchedules {
	return s.JobSchedules
}

func (s *ListAuthorizedJobSchedulesResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAuthorizedJobSchedulesResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAuthorizedJobSchedulesResponseBodyData) SetJobSchedules(v []*ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) *ListAuthorizedJobSchedulesResponseBodyData {
	s.JobSchedules = v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBodyData) SetMaxResults(v int32) *ListAuthorizedJobSchedulesResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBodyData) SetNextToken(v string) *ListAuthorizedJobSchedulesResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBodyData) Validate() error {
	if s.JobSchedules != nil {
		for _, item := range s.JobSchedules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAuthorizedJobSchedulesResponseBodyDataJobSchedules struct {
	// The ID of the scheduled task. You can pass this ID to ListJobScheduleArtifacts to query the list of artifacts under this task.
	//
	// This parameter is required.
	//
	// example:
	//
	// st_0123456789abcdef0123456789abcdef
	JobScheduleId *string `json:"jobScheduleId,omitempty" xml:"jobScheduleId,omitempty"`
	// The current name of the scheduled task.
	//
	// This parameter is required.
	//
	// example:
	//
	// Daily cloud resource inspection
	JobScheduleName *string `json:"jobScheduleName,omitempty" xml:"jobScheduleName,omitempty"`
	// The current scheduling expression of the scheduled task, such as a Cron expression, rate(...), or at(...).
	//
	// This parameter is required.
	//
	// example:
	//
	// 0 0 9 	- 	- ?
	ScheduleExpression *string `json:"scheduleExpression,omitempty" xml:"scheduleExpression,omitempty"`
	// The scheduling type. Valid values: CRON (Cron expression scheduling), RATE (fixed-interval scheduling), and AT (one-time trigger scheduling).
	//
	// This parameter is required.
	//
	// example:
	//
	// CRON
	ScheduleType *string `json:"scheduleType,omitempty" xml:"scheduleType,omitempty"`
	// The start time when the schedule takes effect, in ISO 8601 format with a time zone. If no start time is configured, null is returned.
	//
	// This parameter is required.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2026-01-01T09:00:00+08:00
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The enablement status of the scheduled task. Valid values:
	//
	// - Enabled: The task is enabled.
	//
	// - Disabled: The task is disabled.
	//
	// Enabled and disabled tasks are returned as long as they have valid artifacts.
	//
	// This parameter is required.
	//
	// example:
	//
	// Enabled
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) String() string {
	return dara.Prettify(s)
}

func (s ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) GoString() string {
	return s.String()
}

func (s *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) GetJobScheduleId() *string {
	return s.JobScheduleId
}

func (s *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) GetJobScheduleName() *string {
	return s.JobScheduleName
}

func (s *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) GetScheduleExpression() *string {
	return s.ScheduleExpression
}

func (s *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) GetScheduleType() *string {
	return s.ScheduleType
}

func (s *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) GetStartTime() *string {
	return s.StartTime
}

func (s *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) GetStatus() *string {
	return s.Status
}

func (s *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) SetJobScheduleId(v string) *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules {
	s.JobScheduleId = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) SetJobScheduleName(v string) *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules {
	s.JobScheduleName = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) SetScheduleExpression(v string) *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules {
	s.ScheduleExpression = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) SetScheduleType(v string) *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules {
	s.ScheduleType = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) SetStartTime(v string) *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules {
	s.StartTime = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) SetStatus(v string) *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules {
	s.Status = &v
	return s
}

func (s *ListAuthorizedJobSchedulesResponseBodyDataJobSchedules) Validate() error {
	return dara.Validate(s)
}
