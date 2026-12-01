// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMetricDataRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *GetMetricDataRequest
	GetEndTime() *string
	SetGroupBy(v []*string) *GetMetricDataRequest
	GetGroupBy() []*string
	SetMetricNames(v []*string) *GetMetricDataRequest
	GetMetricNames() []*string
	SetPeriod(v int32) *GetMetricDataRequest
	GetPeriod() *int32
	SetSandboxID(v string) *GetMetricDataRequest
	GetSandboxID() *string
	SetSandboxPlan(v string) *GetMetricDataRequest
	GetSandboxPlan() *string
	SetStartTime(v string) *GetMetricDataRequest
	GetStartTime() *string
	SetTeamID(v string) *GetMetricDataRequest
	GetTeamID() *string
	SetTemplateID(v string) *GetMetricDataRequest
	GetTemplateID() *string
	SetTime(v string) *GetMetricDataRequest
	GetTime() *string
}

type GetMetricDataRequest struct {
	// The end time for a time-series query, exclusive. Specify a UTC time in whole seconds, which must be later than startTime. You can query data for up to 7 days at a time. The time range must include at least one time point aligned with period, and these time points cannot be later than the current time.
	//
	// example:
	//
	// 2026-11-05T00:02:00Z
	EndTime *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// For example, grouping by teamID allows you to view the metrics of each team separately. You can combine up to four different grouping keys. The available keys vary by metric. If not specified, the overall results for the query scope are returned.
	//
	// example:
	//
	// ["teamID"]
	GroupBy []*string `json:"groupBy" xml:"groupBy" type:"Repeated"`
	// Specifies 1 to 16 different metric names in each request. For available metrics and their applicable scopes, see the monitoring metrics folder.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["cpuUsedCores"]
	MetricNames []*string `json:"metricNames" xml:"metricNames" type:"Repeated"`
	// Required for both single-point and time-series queries. In a time-series query, this parameter specifies the interval between adjacent data points in seconds. Valid values: 60, 300, 900, 1800, 3600, and 86400.
	//
	// This parameter is required.
	//
	// example:
	//
	// 60
	Period *int32 `json:"period,omitempty" xml:"period,omitempty"`
	// The ID of the sandbox to query. You must also specify the teamID and templateID to which the sandbox belongs, and select a metric that supports querying by sandbox.
	//
	// example:
	//
	// sbx-62105527-699e-48df-ad3b-7425001ae4f2
	SandboxID *string `json:"sandboxID,omitempty" xml:"sandboxID,omitempty"`
	// Queries the number of sandboxes by sandbox edition. This parameter applies only to sandboxCount. Valid values: eco, std, pro, and ent.
	//
	// example:
	//
	// pro
	SandboxPlan *string `json:"sandboxPlan,omitempty" xml:"sandboxPlan,omitempty"`
	// The start time for a time-series query, inclusive. Specify a UTC time accurate to seconds as shown in the example, and also specify endTime.
	//
	// example:
	//
	// 2026-11-05T00:00:00Z
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// Required when you query by team. If omitted, the metrics of the current account are queried. Account quotas and team quotas must be queried separately.
	//
	// example:
	//
	// 70d1c834-0333-58d8-97ac-5336eb9179eb
	TeamID *string `json:"teamID,omitempty" xml:"teamID,omitempty"`
	// The ID of the template to query. You must also specify the teamID to which the template belongs.
	//
	// example:
	//
	// 4hrtmghh2nzrsdh6yr65
	TemplateID *string `json:"templateID,omitempty" xml:"templateID,omitempty"`
	// The point in time for a single-point query. Specify the current or a past UTC time, accurate to seconds. If time, startTime, and endTime are omitted, the current time is queried.
	//
	// example:
	//
	// 2026-11-05T00:01:00Z
	Time *string `json:"time,omitempty" xml:"time,omitempty"`
}

func (s GetMetricDataRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMetricDataRequest) GoString() string {
	return s.String()
}

func (s *GetMetricDataRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetMetricDataRequest) GetGroupBy() []*string {
	return s.GroupBy
}

func (s *GetMetricDataRequest) GetMetricNames() []*string {
	return s.MetricNames
}

func (s *GetMetricDataRequest) GetPeriod() *int32 {
	return s.Period
}

func (s *GetMetricDataRequest) GetSandboxID() *string {
	return s.SandboxID
}

func (s *GetMetricDataRequest) GetSandboxPlan() *string {
	return s.SandboxPlan
}

func (s *GetMetricDataRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetMetricDataRequest) GetTeamID() *string {
	return s.TeamID
}

func (s *GetMetricDataRequest) GetTemplateID() *string {
	return s.TemplateID
}

func (s *GetMetricDataRequest) GetTime() *string {
	return s.Time
}

func (s *GetMetricDataRequest) SetEndTime(v string) *GetMetricDataRequest {
	s.EndTime = &v
	return s
}

func (s *GetMetricDataRequest) SetGroupBy(v []*string) *GetMetricDataRequest {
	s.GroupBy = v
	return s
}

func (s *GetMetricDataRequest) SetMetricNames(v []*string) *GetMetricDataRequest {
	s.MetricNames = v
	return s
}

func (s *GetMetricDataRequest) SetPeriod(v int32) *GetMetricDataRequest {
	s.Period = &v
	return s
}

func (s *GetMetricDataRequest) SetSandboxID(v string) *GetMetricDataRequest {
	s.SandboxID = &v
	return s
}

func (s *GetMetricDataRequest) SetSandboxPlan(v string) *GetMetricDataRequest {
	s.SandboxPlan = &v
	return s
}

func (s *GetMetricDataRequest) SetStartTime(v string) *GetMetricDataRequest {
	s.StartTime = &v
	return s
}

func (s *GetMetricDataRequest) SetTeamID(v string) *GetMetricDataRequest {
	s.TeamID = &v
	return s
}

func (s *GetMetricDataRequest) SetTemplateID(v string) *GetMetricDataRequest {
	s.TemplateID = &v
	return s
}

func (s *GetMetricDataRequest) SetTime(v string) *GetMetricDataRequest {
	s.Time = &v
	return s
}

func (s *GetMetricDataRequest) Validate() error {
	return dara.Validate(s)
}
