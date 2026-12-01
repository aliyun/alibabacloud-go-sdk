// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMetricDataShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *GetMetricDataShrinkRequest
	GetEndTime() *string
	SetGroupByShrink(v string) *GetMetricDataShrinkRequest
	GetGroupByShrink() *string
	SetMetricNamesShrink(v string) *GetMetricDataShrinkRequest
	GetMetricNamesShrink() *string
	SetPeriod(v int32) *GetMetricDataShrinkRequest
	GetPeriod() *int32
	SetSandboxID(v string) *GetMetricDataShrinkRequest
	GetSandboxID() *string
	SetSandboxPlan(v string) *GetMetricDataShrinkRequest
	GetSandboxPlan() *string
	SetStartTime(v string) *GetMetricDataShrinkRequest
	GetStartTime() *string
	SetTeamID(v string) *GetMetricDataShrinkRequest
	GetTeamID() *string
	SetTemplateID(v string) *GetMetricDataShrinkRequest
	GetTemplateID() *string
	SetTime(v string) *GetMetricDataShrinkRequest
	GetTime() *string
}

type GetMetricDataShrinkRequest struct {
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
	GroupByShrink *string `json:"groupBy,omitempty" xml:"groupBy,omitempty"`
	// Specifies 1 to 16 different metric names in each request. For available metrics and their applicable scopes, see the monitoring metrics folder.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["cpuUsedCores"]
	MetricNamesShrink *string `json:"metricNames,omitempty" xml:"metricNames,omitempty"`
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

func (s GetMetricDataShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMetricDataShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetMetricDataShrinkRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetMetricDataShrinkRequest) GetGroupByShrink() *string {
	return s.GroupByShrink
}

func (s *GetMetricDataShrinkRequest) GetMetricNamesShrink() *string {
	return s.MetricNamesShrink
}

func (s *GetMetricDataShrinkRequest) GetPeriod() *int32 {
	return s.Period
}

func (s *GetMetricDataShrinkRequest) GetSandboxID() *string {
	return s.SandboxID
}

func (s *GetMetricDataShrinkRequest) GetSandboxPlan() *string {
	return s.SandboxPlan
}

func (s *GetMetricDataShrinkRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetMetricDataShrinkRequest) GetTeamID() *string {
	return s.TeamID
}

func (s *GetMetricDataShrinkRequest) GetTemplateID() *string {
	return s.TemplateID
}

func (s *GetMetricDataShrinkRequest) GetTime() *string {
	return s.Time
}

func (s *GetMetricDataShrinkRequest) SetEndTime(v string) *GetMetricDataShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *GetMetricDataShrinkRequest) SetGroupByShrink(v string) *GetMetricDataShrinkRequest {
	s.GroupByShrink = &v
	return s
}

func (s *GetMetricDataShrinkRequest) SetMetricNamesShrink(v string) *GetMetricDataShrinkRequest {
	s.MetricNamesShrink = &v
	return s
}

func (s *GetMetricDataShrinkRequest) SetPeriod(v int32) *GetMetricDataShrinkRequest {
	s.Period = &v
	return s
}

func (s *GetMetricDataShrinkRequest) SetSandboxID(v string) *GetMetricDataShrinkRequest {
	s.SandboxID = &v
	return s
}

func (s *GetMetricDataShrinkRequest) SetSandboxPlan(v string) *GetMetricDataShrinkRequest {
	s.SandboxPlan = &v
	return s
}

func (s *GetMetricDataShrinkRequest) SetStartTime(v string) *GetMetricDataShrinkRequest {
	s.StartTime = &v
	return s
}

func (s *GetMetricDataShrinkRequest) SetTeamID(v string) *GetMetricDataShrinkRequest {
	s.TeamID = &v
	return s
}

func (s *GetMetricDataShrinkRequest) SetTemplateID(v string) *GetMetricDataShrinkRequest {
	s.TemplateID = &v
	return s
}

func (s *GetMetricDataShrinkRequest) SetTime(v string) *GetMetricDataShrinkRequest {
	s.Time = &v
	return s
}

func (s *GetMetricDataShrinkRequest) Validate() error {
	return dara.Validate(s)
}
