// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIntegrationPolicyCollectorJobTargetsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobs(v []*ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) *ListIntegrationPolicyCollectorJobTargetsResponseBody
	GetJobs() []*ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs
	SetMaxResults(v int64) *ListIntegrationPolicyCollectorJobTargetsResponseBody
	GetMaxResults() *int64
	SetNextToken(v string) *ListIntegrationPolicyCollectorJobTargetsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListIntegrationPolicyCollectorJobTargetsResponseBody
	GetRequestId() *string
	SetTargets(v []*ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) *ListIntegrationPolicyCollectorJobTargetsResponseBody
	GetTargets() []*ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets
	SetTotalCount(v int64) *ListIntegrationPolicyCollectorJobTargetsResponseBody
	GetTotalCount() *int64
}

type ListIntegrationPolicyCollectorJobTargetsResponseBody struct {
	// The list of collection tasks. This parameter is returned when jobName is not specified.
	Jobs []*ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs `json:"jobs,omitempty" xml:"jobs,omitempty" type:"Repeated"`
	// The maximum number of entries returned on the current page.
	//
	// example:
	//
	// 10
	MaxResults *int64 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. To continue the query, pass this value as is to the nextToken request parameter.
	//
	// example:
	//
	// pagecursor0000000000000000000000000000000000000000000000000000000000000000000002
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 7F4AA9E1-62D0-4C21-8B0C-3A71D0028FC5
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of collection targets under the specified collection task. This parameter is returned when jobName is specified.
	Targets []*ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets `json:"targets,omitempty" xml:"targets,omitempty" type:"Repeated"`
	// The total number of entries returned for the query.
	//
	// example:
	//
	// 24
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListIntegrationPolicyCollectorJobTargetsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListIntegrationPolicyCollectorJobTargetsResponseBody) GoString() string {
	return s.String()
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBody) GetJobs() []*ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs {
	return s.Jobs
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBody) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBody) GetTargets() []*ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets {
	return s.Targets
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBody) SetJobs(v []*ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) *ListIntegrationPolicyCollectorJobTargetsResponseBody {
	s.Jobs = v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBody) SetMaxResults(v int64) *ListIntegrationPolicyCollectorJobTargetsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBody) SetNextToken(v string) *ListIntegrationPolicyCollectorJobTargetsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBody) SetRequestId(v string) *ListIntegrationPolicyCollectorJobTargetsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBody) SetTargets(v []*ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) *ListIntegrationPolicyCollectorJobTargetsResponseBody {
	s.Targets = v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBody) SetTotalCount(v int64) *ListIntegrationPolicyCollectorJobTargetsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBody) Validate() error {
	if s.Jobs != nil {
		for _, item := range s.Jobs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Targets != nil {
		for _, item := range s.Targets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs struct {
	// The number of active targets.
	//
	// example:
	//
	// 8
	ActiveTargetCount *int64 `json:"activeTargetCount,omitempty" xml:"activeTargetCount,omitempty"`
	// The number of down targets.
	//
	// example:
	//
	// 2
	DownTargetCount *int64 `json:"downTargetCount,omitempty" xml:"downTargetCount,omitempty"`
	// The number of dropped targets.
	//
	// example:
	//
	// 2
	DroppedTargetCount *int64 `json:"droppedTargetCount,omitempty" xml:"droppedTargetCount,omitempty"`
	// The job name.
	//
	// example:
	//
	// prometheus
	JobName *string `json:"jobName,omitempty" xml:"jobName,omitempty"`
	// The duration of the last scrape.
	//
	// example:
	//
	// 0.12345678
	LastScrapeDuration *float64 `json:"lastScrapeDuration,omitempty" xml:"lastScrapeDuration,omitempty"`
	// The number of time series collected in the last scrape.
	//
	// example:
	//
	// 960
	LastScrapeSeries *int64 `json:"lastScrapeSeries,omitempty" xml:"lastScrapeSeries,omitempty"`
	// The time of the last scrape for the collection task.
	//
	// example:
	//
	// 2026-01-14T08:30:00.123456789Z
	LastScrapeTime *string `json:"lastScrapeTime,omitempty" xml:"lastScrapeTime,omitempty"`
	// The number of targets whose collection state is unknown.
	//
	// example:
	//
	// 1
	UnknownTargetCount *int64 `json:"unknownTargetCount,omitempty" xml:"unknownTargetCount,omitempty"`
	// The number of targets whose collection state is up.
	//
	// example:
	//
	// 5
	UpTargetCount *int64 `json:"upTargetCount,omitempty" xml:"upTargetCount,omitempty"`
}

func (s ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) String() string {
	return dara.Prettify(s)
}

func (s ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) GoString() string {
	return s.String()
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) GetActiveTargetCount() *int64 {
	return s.ActiveTargetCount
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) GetDownTargetCount() *int64 {
	return s.DownTargetCount
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) GetDroppedTargetCount() *int64 {
	return s.DroppedTargetCount
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) GetJobName() *string {
	return s.JobName
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) GetLastScrapeDuration() *float64 {
	return s.LastScrapeDuration
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) GetLastScrapeSeries() *int64 {
	return s.LastScrapeSeries
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) GetLastScrapeTime() *string {
	return s.LastScrapeTime
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) GetUnknownTargetCount() *int64 {
	return s.UnknownTargetCount
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) GetUpTargetCount() *int64 {
	return s.UpTargetCount
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) SetActiveTargetCount(v int64) *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs {
	s.ActiveTargetCount = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) SetDownTargetCount(v int64) *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs {
	s.DownTargetCount = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) SetDroppedTargetCount(v int64) *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs {
	s.DroppedTargetCount = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) SetJobName(v string) *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs {
	s.JobName = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) SetLastScrapeDuration(v float64) *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs {
	s.LastScrapeDuration = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) SetLastScrapeSeries(v int64) *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs {
	s.LastScrapeSeries = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) SetLastScrapeTime(v string) *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs {
	s.LastScrapeTime = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) SetUnknownTargetCount(v int64) *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs {
	s.UnknownTargetCount = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) SetUpTargetCount(v int64) *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs {
	s.UpTargetCount = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyJobs) Validate() error {
	return dara.Validate(s)
}

type ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets struct {
	// The service discovery labels.
	//
	// example:
	//
	// {"__address__":"127.0.0.1:9090","job":"prometheus"}
	DiscoveredLabels map[string]*string `json:"discoveredLabels,omitempty" xml:"discoveredLabels,omitempty"`
	// The global metrics URL used to access the collection target.
	//
	// example:
	//
	// http://prometheus.example.com:9090/metrics
	GlobalUrl *string `json:"globalUrl,omitempty" xml:"globalUrl,omitempty"`
	// The health status of the collection target.
	//
	// example:
	//
	// down
	Health *string `json:"health,omitempty" xml:"health,omitempty"`
	// The labels of the collection target after relabeling. The key is the label name and the value is the label content.
	//
	// example:
	//
	// {"instance":"127.0.0.1:9090","job":"prometheus"}
	Labels map[string]*string `json:"labels,omitempty" xml:"labels,omitempty"`
	// The error message of the last scrape for the target.
	//
	// example:
	//
	// server returned HTTP status 503 Service Unavailable
	LastError *string `json:"lastError,omitempty" xml:"lastError,omitempty"`
	// The time of the last scrape for the target.
	//
	// example:
	//
	// 2026-01-14T08:30:00.123456789Z
	LastScrape *string `json:"lastScrape,omitempty" xml:"lastScrape,omitempty"`
	// The duration of the last metrics scrape for the target.
	//
	// example:
	//
	// 0.234567891
	LastScrapeDuration *float64 `json:"lastScrapeDuration,omitempty" xml:"lastScrapeDuration,omitempty"`
	// The number of time series obtained in the last scrape for the target.
	//
	// example:
	//
	// 120
	LastScrapeSeries *int64 `json:"lastScrapeSeries,omitempty" xml:"lastScrapeSeries,omitempty"`
	// The name of the scrape pool to which the collection target belongs.
	//
	// example:
	//
	// prometheus
	ScrapePool *string `json:"scrapePool,omitempty" xml:"scrapePool,omitempty"`
	// The URL used by the collector to read metrics from the target.
	//
	// example:
	//
	// http://127.0.0.1:9090/metrics
	ScrapeUrl *string `json:"scrapeUrl,omitempty" xml:"scrapeUrl,omitempty"`
	// The category of the collection target. A value of active indicates an active target, and a value of dropped indicates a dropped target.
	//
	// example:
	//
	// active
	State *string `json:"state,omitempty" xml:"state,omitempty"`
}

func (s ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) String() string {
	return dara.Prettify(s)
}

func (s ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) GoString() string {
	return s.String()
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) GetDiscoveredLabels() map[string]*string {
	return s.DiscoveredLabels
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) GetGlobalUrl() *string {
	return s.GlobalUrl
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) GetHealth() *string {
	return s.Health
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) GetLabels() map[string]*string {
	return s.Labels
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) GetLastError() *string {
	return s.LastError
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) GetLastScrape() *string {
	return s.LastScrape
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) GetLastScrapeDuration() *float64 {
	return s.LastScrapeDuration
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) GetLastScrapeSeries() *int64 {
	return s.LastScrapeSeries
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) GetScrapePool() *string {
	return s.ScrapePool
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) GetScrapeUrl() *string {
	return s.ScrapeUrl
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) GetState() *string {
	return s.State
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) SetDiscoveredLabels(v map[string]*string) *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets {
	s.DiscoveredLabels = v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) SetGlobalUrl(v string) *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets {
	s.GlobalUrl = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) SetHealth(v string) *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets {
	s.Health = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) SetLabels(v map[string]*string) *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets {
	s.Labels = v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) SetLastError(v string) *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets {
	s.LastError = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) SetLastScrape(v string) *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets {
	s.LastScrape = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) SetLastScrapeDuration(v float64) *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets {
	s.LastScrapeDuration = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) SetLastScrapeSeries(v int64) *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets {
	s.LastScrapeSeries = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) SetScrapePool(v string) *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets {
	s.ScrapePool = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) SetScrapeUrl(v string) *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets {
	s.ScrapeUrl = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) SetState(v string) *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets {
	s.State = &v
	return s
}

func (s *ListIntegrationPolicyCollectorJobTargetsResponseBodyTargets) Validate() error {
	return dara.Validate(s)
}
