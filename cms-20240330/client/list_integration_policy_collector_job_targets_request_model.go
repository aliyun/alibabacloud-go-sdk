// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIntegrationPolicyCollectorJobTargetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBindResourceId(v string) *ListIntegrationPolicyCollectorJobTargetsRequest
	GetBindResourceId() *string
	SetCollectorName(v string) *ListIntegrationPolicyCollectorJobTargetsRequest
	GetCollectorName() *string
	SetCollectorReleaseName(v string) *ListIntegrationPolicyCollectorJobTargetsRequest
	GetCollectorReleaseName() *string
	SetIntegrationPolicyId(v string) *ListIntegrationPolicyCollectorJobTargetsRequest
	GetIntegrationPolicyId() *string
	SetJobName(v string) *ListIntegrationPolicyCollectorJobTargetsRequest
	GetJobName() *string
	SetJobNameFilter(v string) *ListIntegrationPolicyCollectorJobTargetsRequest
	GetJobNameFilter() *string
	SetLabels(v map[string]*string) *ListIntegrationPolicyCollectorJobTargetsRequest
	GetLabels() map[string]*string
	SetMaxResults(v string) *ListIntegrationPolicyCollectorJobTargetsRequest
	GetMaxResults() *string
	SetNextToken(v string) *ListIntegrationPolicyCollectorJobTargetsRequest
	GetNextToken() *string
	SetState(v string) *ListIntegrationPolicyCollectorJobTargetsRequest
	GetState() *string
	SetTargetIp(v string) *ListIntegrationPolicyCollectorJobTargetsRequest
	GetTargetIp() *string
}

type ListIntegrationPolicyCollectorJobTargetsRequest struct {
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
	Labels map[string]*string `json:"labels,omitempty" xml:"labels,omitempty"`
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

func (s ListIntegrationPolicyCollectorJobTargetsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIntegrationPolicyCollectorJobTargetsRequest) GoString() string {
	return s.String()
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) GetBindResourceId() *string {
	return s.BindResourceId
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) GetCollectorName() *string {
	return s.CollectorName
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) GetCollectorReleaseName() *string {
	return s.CollectorReleaseName
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) GetIntegrationPolicyId() *string {
	return s.IntegrationPolicyId
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) GetJobName() *string {
	return s.JobName
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) GetJobNameFilter() *string {
	return s.JobNameFilter
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) GetLabels() map[string]*string {
	return s.Labels
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) GetMaxResults() *string {
	return s.MaxResults
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) GetState() *string {
	return s.State
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) GetTargetIp() *string {
	return s.TargetIp
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) SetBindResourceId(v string) *ListIntegrationPolicyCollectorJobTargetsRequest {
	s.BindResourceId = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) SetCollectorName(v string) *ListIntegrationPolicyCollectorJobTargetsRequest {
	s.CollectorName = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) SetCollectorReleaseName(v string) *ListIntegrationPolicyCollectorJobTargetsRequest {
	s.CollectorReleaseName = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) SetIntegrationPolicyId(v string) *ListIntegrationPolicyCollectorJobTargetsRequest {
	s.IntegrationPolicyId = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) SetJobName(v string) *ListIntegrationPolicyCollectorJobTargetsRequest {
	s.JobName = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) SetJobNameFilter(v string) *ListIntegrationPolicyCollectorJobTargetsRequest {
	s.JobNameFilter = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) SetLabels(v map[string]*string) *ListIntegrationPolicyCollectorJobTargetsRequest {
	s.Labels = v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) SetMaxResults(v string) *ListIntegrationPolicyCollectorJobTargetsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) SetNextToken(v string) *ListIntegrationPolicyCollectorJobTargetsRequest {
	s.NextToken = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) SetState(v string) *ListIntegrationPolicyCollectorJobTargetsRequest {
	s.State = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) SetTargetIp(v string) *ListIntegrationPolicyCollectorJobTargetsRequest {
	s.TargetIp = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsRequest) Validate() error {
	return dara.Validate(s)
}
