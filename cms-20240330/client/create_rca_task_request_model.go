// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRcaTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleId(v string) *CreateRcaTaskRequest
	GetAlertRuleId() *string
	SetDigitalEmployeeName(v string) *CreateRcaTaskRequest
	GetDigitalEmployeeName() *string
	SetIncidentUuid(v string) *CreateRcaTaskRequest
	GetIncidentUuid() *string
	SetRcaRegionId(v string) *CreateRcaTaskRequest
	GetRcaRegionId() *string
	SetThreadId(v string) *CreateRcaTaskRequest
	GetThreadId() *string
	SetTransId(v string) *CreateRcaTaskRequest
	GetTransId() *string
	SetWorkspace(v string) *CreateRcaTaskRequest
	GetWorkspace() *string
}

type CreateRcaTaskRequest struct {
	// alertRuleId
	//
	// example:
	//
	// 12345
	AlertRuleId *string `json:"alertRuleId,omitempty" xml:"alertRuleId,omitempty"`
	// The name of the digital employee corresponding to `threadId`.
	//
	// This parameter is required.
	//
	// example:
	//
	// apsara-ops
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// incidentUuid
	//
	// example:
	//
	// incident-xxx
	IncidentUuid *string `json:"incidentUuid,omitempty" xml:"incidentUuid,omitempty"`
	// The region ID of the root cause analysis task. When initiating analysis by alert, the operation queries alert rules in this region.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RcaRegionId *string `json:"rcaRegionId,omitempty" xml:"rcaRegionId,omitempty"`
	// The ID of the digital employee conversation. Initiate a digital employee conversation first, and then pass the obtained conversation ID to this operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// thread-k8m3p2-6r0sq4bv1dz9c
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
	// transId
	//
	// example:
	//
	// trans-xxx
	TransId *string `json:"transId,omitempty" xml:"transId,omitempty"`
	// The name of the CloudMonitor workspace where the event or alert rule resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-rca-demo
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CreateRcaTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateRcaTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateRcaTaskRequest) GetAlertRuleId() *string {
	return s.AlertRuleId
}

func (s *CreateRcaTaskRequest) GetDigitalEmployeeName() *string {
	return s.DigitalEmployeeName
}

func (s *CreateRcaTaskRequest) GetIncidentUuid() *string {
	return s.IncidentUuid
}

func (s *CreateRcaTaskRequest) GetRcaRegionId() *string {
	return s.RcaRegionId
}

func (s *CreateRcaTaskRequest) GetThreadId() *string {
	return s.ThreadId
}

func (s *CreateRcaTaskRequest) GetTransId() *string {
	return s.TransId
}

func (s *CreateRcaTaskRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *CreateRcaTaskRequest) SetAlertRuleId(v string) *CreateRcaTaskRequest {
	s.AlertRuleId = &v
	return s
}

func (s *CreateRcaTaskRequest) SetDigitalEmployeeName(v string) *CreateRcaTaskRequest {
	s.DigitalEmployeeName = &v
	return s
}

func (s *CreateRcaTaskRequest) SetIncidentUuid(v string) *CreateRcaTaskRequest {
	s.IncidentUuid = &v
	return s
}

func (s *CreateRcaTaskRequest) SetRcaRegionId(v string) *CreateRcaTaskRequest {
	s.RcaRegionId = &v
	return s
}

func (s *CreateRcaTaskRequest) SetThreadId(v string) *CreateRcaTaskRequest {
	s.ThreadId = &v
	return s
}

func (s *CreateRcaTaskRequest) SetTransId(v string) *CreateRcaTaskRequest {
	s.TransId = &v
	return s
}

func (s *CreateRcaTaskRequest) SetWorkspace(v string) *CreateRcaTaskRequest {
	s.Workspace = &v
	return s
}

func (s *CreateRcaTaskRequest) Validate() error {
	return dara.Validate(s)
}
