// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentTimelinesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChangeType(v string) *ListIncidentTimelinesRequest
	GetChangeType() *string
	SetEndTime(v int64) *ListIncidentTimelinesRequest
	GetEndTime() *int64
	SetIncidentUuid(v string) *ListIncidentTimelinesRequest
	GetIncidentUuid() *string
	SetMaxResults(v int32) *ListIncidentTimelinesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListIncidentTimelinesRequest
	GetNextToken() *string
	SetOperator(v string) *ListIncidentTimelinesRequest
	GetOperator() *string
	SetStartTime(v int64) *ListIncidentTimelinesRequest
	GetStartTime() *int64
	SetTitle(v string) *ListIncidentTimelinesRequest
	GetTitle() *string
	SetType(v string) *ListIncidentTimelinesRequest
	GetType() *string
	SetWorkspace(v string) *ListIncidentTimelinesRequest
	GetWorkspace() *string
}

type ListIncidentTimelinesRequest struct {
	// Filters the timeline by the change type. Valid values:
	//
	// - IncidentCreation: Creates an incident.
	//
	// - EventAssociation: Associates an event.
	//
	// - IncidentAcknowledgement: Acknowledges an incident.
	//
	// - IncidentResolution: Resolves an incident.
	//
	// - IncidentEscalation: Escalates an incident.
	//
	// - NotificationSuppression: Suppresses notifications.
	//
	// - IncidentReassignment: Reassigns the handler of an incident.
	//
	// - NoteCreation: Adds a note.
	//
	// - SeverityChange: Changes the severity level.
	//
	// - IncidentReopen: Reopens an incident.
	//
	// - IncidentClosure: Closes an incident.
	//
	// example:
	//
	// NotificationSuppression
	ChangeType *string `json:"changeType,omitempty" xml:"changeType,omitempty"`
	// The end time of the query time range. The time is a UNIX timestamp in milliseconds and is inclusive. If you omit this parameter, the current server time is used. The maximum query time span is 30 days.
	//
	// example:
	//
	// 1784628693000
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The unique UUID of the incident.
	//
	// example:
	//
	// incident-uuid-001
	IncidentUuid *string `json:"incidentUuid,omitempty" xml:"incidentUuid,omitempty"`
	// The maximum number of results to return.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. You can omit this parameter when you query the first page. To query the next page, pass the nextToken value from the previous response.
	//
	// example:
	//
	// dGltZWxpbmUtcGFnZS1leGFtcGxl
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Filters the timeline by the contact ID of the operator.
	//
	// example:
	//
	// contact-123
	Operator *string `json:"operator,omitempty" xml:"operator,omitempty"`
	// The start time of the query time range. The time is a UNIX timestamp in milliseconds and is inclusive. If you omit this parameter, the start time is 30 days before the end time.
	//
	// example:
	//
	// 1784625093000
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// Filters the timeline by the title of the record. Specify the text included in the title.
	//
	// example:
	//
	// testLive
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// Filters the timeline by the operation source. A value of sys indicates a system operation, and a value of user indicates a user operation.
	//
	// example:
	//
	// sys
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// default-cms-xxxx-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListIncidentTimelinesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentTimelinesRequest) GoString() string {
	return s.String()
}

func (s *ListIncidentTimelinesRequest) GetChangeType() *string {
	return s.ChangeType
}

func (s *ListIncidentTimelinesRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListIncidentTimelinesRequest) GetIncidentUuid() *string {
	return s.IncidentUuid
}

func (s *ListIncidentTimelinesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListIncidentTimelinesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListIncidentTimelinesRequest) GetOperator() *string {
	return s.Operator
}

func (s *ListIncidentTimelinesRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListIncidentTimelinesRequest) GetTitle() *string {
	return s.Title
}

func (s *ListIncidentTimelinesRequest) GetType() *string {
	return s.Type
}

func (s *ListIncidentTimelinesRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListIncidentTimelinesRequest) SetChangeType(v string) *ListIncidentTimelinesRequest {
	s.ChangeType = &v
	return s
}

func (s *ListIncidentTimelinesRequest) SetEndTime(v int64) *ListIncidentTimelinesRequest {
	s.EndTime = &v
	return s
}

func (s *ListIncidentTimelinesRequest) SetIncidentUuid(v string) *ListIncidentTimelinesRequest {
	s.IncidentUuid = &v
	return s
}

func (s *ListIncidentTimelinesRequest) SetMaxResults(v int32) *ListIncidentTimelinesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListIncidentTimelinesRequest) SetNextToken(v string) *ListIncidentTimelinesRequest {
	s.NextToken = &v
	return s
}

func (s *ListIncidentTimelinesRequest) SetOperator(v string) *ListIncidentTimelinesRequest {
	s.Operator = &v
	return s
}

func (s *ListIncidentTimelinesRequest) SetStartTime(v int64) *ListIncidentTimelinesRequest {
	s.StartTime = &v
	return s
}

func (s *ListIncidentTimelinesRequest) SetTitle(v string) *ListIncidentTimelinesRequest {
	s.Title = &v
	return s
}

func (s *ListIncidentTimelinesRequest) SetType(v string) *ListIncidentTimelinesRequest {
	s.Type = &v
	return s
}

func (s *ListIncidentTimelinesRequest) SetWorkspace(v string) *ListIncidentTimelinesRequest {
	s.Workspace = &v
	return s
}

func (s *ListIncidentTimelinesRequest) Validate() error {
	return dara.Validate(s)
}
