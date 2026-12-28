// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIntegrationPolicyCollectorJobTargetsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBindResourceId(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest
	GetBindResourceId() *string
	SetCollectorName(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest
	GetCollectorName() *string
	SetCollectorReleaseName(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest
	GetCollectorReleaseName() *string
	SetIntegrationPolicyId(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest
	GetIntegrationPolicyId() *string
	SetJobName(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest
	GetJobName() *string
	SetJobNameFilter(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest
	GetJobNameFilter() *string
	SetLabelsShrink(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest
	GetLabelsShrink() *string
	SetMaxResults(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest
	GetMaxResults() *string
	SetNextToken(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest
	GetNextToken() *string
	SetState(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest
	GetState() *string
	SetTargetIp(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest
	GetTargetIp() *string
}

type ListIntegrationPolicyCollectorJobTargetsShrinkRequest struct {
	// The bound resource ID. This parameter is used when the policy ID is unavailable in container scenarios.
	//
	// example:
	//
	// ca1234b1234567abc1def2a34b56789ab
	BindResourceId *string `json:"bindResourceId,omitempty" xml:"bindResourceId,omitempty"`
	// The name of the collector used in scenarios without a release. You can obtain the collectorName from the response of ListIntegrationPolicyCollectors and pass it together with integrationPolicyId.
	//
	// example:
	//
	// sample-probe
	CollectorName *string `json:"collectorName,omitempty" xml:"collectorName,omitempty"`
	// The release name of the collector.
	//
	// example:
	//
	// collector:sample-probe:sample:policy-1a2345678b9c01234d5678901ef2a345
	CollectorReleaseName *string `json:"collectorReleaseName,omitempty" xml:"collectorReleaseName,omitempty"`
	// The policy ID.
	//
	// example:
	//
	// policy-1a2345678b9c01234d5678901ef2a345
	IntegrationPolicyId *string `json:"integrationPolicyId,omitempty" xml:"integrationPolicyId,omitempty"`
	// The job name. If this parameter is specified, the target list is queried.
	//
	// example:
	//
	// prometheus
	JobName *string `json:"jobName,omitempty" xml:"jobName,omitempty"`
	// The keyword used to filter collection tasks by performing a contains match on the task name.
	//
	// example:
	//
	// prom
	JobNameFilter *string `json:"jobNameFilter,omitempty" xml:"jobNameFilter,omitempty"`
	// The service discovery or target labels. This parameter takes effect only when the target list is queried.
	//
	// example:
	//
	// {"job":"prometheus"}
	LabelsShrink *string `json:"labels,omitempty" xml:"labels,omitempty"`
	// The maximum number of entries to return on a single page.
	//
	// example:
	//
	// 10
	MaxResults *string `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// pagecursor0000000000000000000000000000000000000000000000000000000000000000000002
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The target state, such as up, down, or unknown. This parameter takes effect only when the target list is queried.
	//
	// example:
	//
	// down
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// The target IP address. This parameter takes effect only when the target list is queried.
	//
	// example:
	//
	// 127.0.0.1
	TargetIp *string `json:"targetIp,omitempty" xml:"targetIp,omitempty"`
}

func (s ListIntegrationPolicyCollectorJobTargetsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIntegrationPolicyCollectorJobTargetsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) GetBindResourceId() *string {
	return s.BindResourceId
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) GetCollectorName() *string {
	return s.CollectorName
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) GetCollectorReleaseName() *string {
	return s.CollectorReleaseName
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) GetIntegrationPolicyId() *string {
	return s.IntegrationPolicyId
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) GetJobName() *string {
	return s.JobName
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) GetJobNameFilter() *string {
	return s.JobNameFilter
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) GetLabelsShrink() *string {
	return s.LabelsShrink
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) GetMaxResults() *string {
	return s.MaxResults
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) GetState() *string {
	return s.State
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) GetTargetIp() *string {
	return s.TargetIp
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) SetBindResourceId(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest {
	s.BindResourceId = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) SetCollectorName(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest {
	s.CollectorName = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) SetCollectorReleaseName(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest {
	s.CollectorReleaseName = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) SetIntegrationPolicyId(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest {
	s.IntegrationPolicyId = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) SetJobName(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest {
	s.JobName = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) SetJobNameFilter(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest {
	s.JobNameFilter = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) SetLabelsShrink(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest {
	s.LabelsShrink = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) SetMaxResults(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) SetNextToken(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) SetState(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest {
	s.State = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) SetTargetIp(v string) *ListIntegrationPolicyCollectorJobTargetsShrinkRequest {
	s.TargetIp = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
