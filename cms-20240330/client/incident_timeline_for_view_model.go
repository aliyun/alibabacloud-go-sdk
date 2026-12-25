// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIncidentTimelineForView interface {
	dara.Model
	String() string
	GoString() string
	SetChangeType(v string) *IncidentTimelineForView
	GetChangeType() *string
	SetContent(v interface{}) *IncidentTimelineForView
	GetContent() interface{}
	SetIncidentUuid(v string) *IncidentTimelineForView
	GetIncidentUuid() *string
	SetOperator(v *ContactForIncidentView) *IncidentTimelineForView
	GetOperator() *ContactForIncidentView
	SetTime(v int64) *IncidentTimelineForView
	GetTime() *int64
	SetTimelineUuid(v string) *IncidentTimelineForView
	GetTimelineUuid() *string
	SetTitle(v string) *IncidentTimelineForView
	GetTitle() *string
	SetType(v string) *IncidentTimelineForView
	GetType() *string
	SetUserId(v string) *IncidentTimelineForView
	GetUserId() *string
	SetWorkspace(v string) *IncidentTimelineForView
	GetWorkspace() *string
}

type IncidentTimelineForView struct {
	// The status change type.
	//
	// example:
	//
	// "Open -> In Progress"
	ChangeType *string `json:"changeType,omitempty" xml:"changeType,omitempty"`
	// The timeline content.
	//
	// example:
	//
	// "{"action":"restart","resourceId":"i-bp123456"}"
	Content interface{} `json:"content,omitempty" xml:"content,omitempty"`
	// The unique identifier of the associated incident.
	//
	// example:
	//
	// "a1b2c3d4-e5f6-7890-1234-567890abcdef"
	IncidentUuid *string `json:"incidentUuid,omitempty" xml:"incidentUuid,omitempty"`
	// The operator information.
	Operator *ContactForIncidentView `json:"operator,omitempty" xml:"operator,omitempty"`
	// The timestamp when the timeline event occurred.
	//
	// example:
	//
	// 1743876000000
	Time *int64 `json:"time,omitempty" xml:"time,omitempty"`
	// The unique identifier of the timeline record.
	//
	// example:
	//
	// "x1y2z3a4-b5c6-d7e8-f9g0-h1i2j3k4l5m6"
	TimelineUuid *string `json:"timelineUuid,omitempty" xml:"timelineUuid,omitempty"`
	// The timeline title.
	//
	// example:
	//
	// "The incident has been escalated to the on-call supervisor."
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The timeline event type.
	//
	// example:
	//
	// "Comment"
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The user ID.
	//
	// example:
	//
	// "user-abc123"
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// The associated workspace.
	//
	// example:
	//
	// "ws-xyz789"
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s IncidentTimelineForView) String() string {
	return dara.Prettify(s)
}

func (s IncidentTimelineForView) GoString() string {
	return s.String()
}

func (s *IncidentTimelineForView) GetChangeType() *string {
	return s.ChangeType
}

func (s *IncidentTimelineForView) GetContent() interface{} {
	return s.Content
}

func (s *IncidentTimelineForView) GetIncidentUuid() *string {
	return s.IncidentUuid
}

func (s *IncidentTimelineForView) GetOperator() *ContactForIncidentView {
	return s.Operator
}

func (s *IncidentTimelineForView) GetTime() *int64 {
	return s.Time
}

func (s *IncidentTimelineForView) GetTimelineUuid() *string {
	return s.TimelineUuid
}

func (s *IncidentTimelineForView) GetTitle() *string {
	return s.Title
}

func (s *IncidentTimelineForView) GetType() *string {
	return s.Type
}

func (s *IncidentTimelineForView) GetUserId() *string {
	return s.UserId
}

func (s *IncidentTimelineForView) GetWorkspace() *string {
	return s.Workspace
}

func (s *IncidentTimelineForView) SetChangeType(v string) *IncidentTimelineForView {
	s.ChangeType = &v
	return s
}

func (s *IncidentTimelineForView) SetContent(v interface{}) *IncidentTimelineForView {
	s.Content = v
	return s
}

func (s *IncidentTimelineForView) SetIncidentUuid(v string) *IncidentTimelineForView {
	s.IncidentUuid = &v
	return s
}

func (s *IncidentTimelineForView) SetOperator(v *ContactForIncidentView) *IncidentTimelineForView {
	s.Operator = v
	return s
}

func (s *IncidentTimelineForView) SetTime(v int64) *IncidentTimelineForView {
	s.Time = &v
	return s
}

func (s *IncidentTimelineForView) SetTimelineUuid(v string) *IncidentTimelineForView {
	s.TimelineUuid = &v
	return s
}

func (s *IncidentTimelineForView) SetTitle(v string) *IncidentTimelineForView {
	s.Title = &v
	return s
}

func (s *IncidentTimelineForView) SetType(v string) *IncidentTimelineForView {
	s.Type = &v
	return s
}

func (s *IncidentTimelineForView) SetUserId(v string) *IncidentTimelineForView {
	s.UserId = &v
	return s
}

func (s *IncidentTimelineForView) SetWorkspace(v string) *IncidentTimelineForView {
	s.Workspace = &v
	return s
}

func (s *IncidentTimelineForView) Validate() error {
	if s.Operator != nil {
		if err := s.Operator.Validate(); err != nil {
			return err
		}
	}
	return nil
}
