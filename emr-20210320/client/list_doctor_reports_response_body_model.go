// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDoctorReportsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListDoctorReportsResponseBodyData) *ListDoctorReportsResponseBody
	GetData() []*ListDoctorReportsResponseBodyData
	SetMaxResults(v int32) *ListDoctorReportsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListDoctorReportsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListDoctorReportsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListDoctorReportsResponseBody
	GetTotalCount() *int32
}

type ListDoctorReportsResponseBody struct {
	// The list of reports.
	Data []*ListDoctorReportsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The maximum number of records returned in the current request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token that indicates the position of the returned data.
	//
	// example:
	//
	// DD6B1B2A-5837-5237-ABE4-FF0C89568980
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// DD6B1B2A-5837-5237-ABE4-FF0C8944****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of records that meet the request conditions.
	//
	// example:
	//
	// 200
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListDoctorReportsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDoctorReportsResponseBody) GoString() string {
	return s.String()
}

func (s *ListDoctorReportsResponseBody) GetData() []*ListDoctorReportsResponseBodyData {
	return s.Data
}

func (s *ListDoctorReportsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDoctorReportsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDoctorReportsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDoctorReportsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListDoctorReportsResponseBody) SetData(v []*ListDoctorReportsResponseBodyData) *ListDoctorReportsResponseBody {
	s.Data = v
	return s
}

func (s *ListDoctorReportsResponseBody) SetMaxResults(v int32) *ListDoctorReportsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListDoctorReportsResponseBody) SetNextToken(v string) *ListDoctorReportsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListDoctorReportsResponseBody) SetRequestId(v string) *ListDoctorReportsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDoctorReportsResponseBody) SetTotalCount(v int32) *ListDoctorReportsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListDoctorReportsResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDoctorReportsResponseBodyData struct {
	// The list of component types.
	//
	// example:
	//
	// ["compute"]
	ComponentTypes []*string `json:"ComponentTypes,omitempty" xml:"ComponentTypes,omitempty" type:"Repeated"`
	// The date of the report. The format is YYYY-MM-DD.
	//
	// example:
	//
	// 2023-06-29
	DateTime *string `json:"DateTime,omitempty" xml:"DateTime,omitempty"`
	// The summary of the report.
	SummaryReport *ListDoctorReportsResponseBodyDataSummaryReport `json:"SummaryReport,omitempty" xml:"SummaryReport,omitempty" type:"Struct"`
}

func (s ListDoctorReportsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListDoctorReportsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListDoctorReportsResponseBodyData) GetComponentTypes() []*string {
	return s.ComponentTypes
}

func (s *ListDoctorReportsResponseBodyData) GetDateTime() *string {
	return s.DateTime
}

func (s *ListDoctorReportsResponseBodyData) GetSummaryReport() *ListDoctorReportsResponseBodyDataSummaryReport {
	return s.SummaryReport
}

func (s *ListDoctorReportsResponseBodyData) SetComponentTypes(v []*string) *ListDoctorReportsResponseBodyData {
	s.ComponentTypes = v
	return s
}

func (s *ListDoctorReportsResponseBodyData) SetDateTime(v string) *ListDoctorReportsResponseBodyData {
	s.DateTime = &v
	return s
}

func (s *ListDoctorReportsResponseBodyData) SetSummaryReport(v *ListDoctorReportsResponseBodyDataSummaryReport) *ListDoctorReportsResponseBodyData {
	s.SummaryReport = v
	return s
}

func (s *ListDoctorReportsResponseBodyData) Validate() error {
	if s.SummaryReport != nil {
		if err := s.SummaryReport.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDoctorReportsResponseBodyDataSummaryReport struct {
	// The score.
	//
	// example:
	//
	// 88
	Score *int32 `json:"Score,omitempty" xml:"Score,omitempty"`
	// The optimization suggestions.
	//
	// example:
	//
	// <h3> The compute health score is 88. The cluster is in a healthy state. Keep it up. </h3><ul><li><strong>Compute task scan</strong><ul><li>A total of 1,518 compute tasks in the cluster were scanned, including <span style=\"\"color: #D93026; \"\">209 tasks in an unhealthy state</span>, <span style=\"\"color: #F1A600; \"\">596 tasks in a sub-healthy state</span>, and <span style=\"\"color: #1E8E3E; \"\">713 tasks in a healthy state</span>. </ul><ul>Details:<li>&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;There are 1,518 Tez tasks with a weighted average score of 88. The memory usage accounts for 100.0% of the overall cluster, and the CPU usage accounts for 100.0% of the overall cluster. Among them, 209 tasks are in an unhealthy state and 596 tasks are in a sub-healthy state.</li></ul><ul>You can click \"\"View Details\"\" in the task details list below to view specific issues and solutions. The \"\"Top 20 Low-score Tasks by Memory Compute Time (GB*Sec)\"\" table is sorted by memory compute time. Because large tasks may have a greater impact on the overall cluster, prioritize them.</ul><li><strong><span style=\"\"color: #D93026; \"\">Low memory utilization</span></strong><ul><li>The overall memory utilization of the cluster is 47.8%, which is relatively low. This indicates a waste of compute resources. Prioritize optimizing the top tasks that have large memory compute time and low memory utilization.</ul><ul><li>Among them, the average memory utilization of Tez jobs is 47.8%. </ul></ul>
	Suggestion *string `json:"Suggestion,omitempty" xml:"Suggestion,omitempty"`
	// The summary of the report.
	//
	// example:
	//
	// <h4> [Compute Detection] The compute health score is 88, which indicates good health. Keep up the good work. </h4><p style=\"\"text-indent:2em\"\">Most tasks in the cluster remain in a healthy state. </p><p style=\"\"text-indent:2em\"\">The memory utilization of the cluster is 47.8%, which is relatively low. </p>
	Summary *string `json:"Summary,omitempty" xml:"Summary,omitempty"`
}

func (s ListDoctorReportsResponseBodyDataSummaryReport) String() string {
	return dara.Prettify(s)
}

func (s ListDoctorReportsResponseBodyDataSummaryReport) GoString() string {
	return s.String()
}

func (s *ListDoctorReportsResponseBodyDataSummaryReport) GetScore() *int32 {
	return s.Score
}

func (s *ListDoctorReportsResponseBodyDataSummaryReport) GetSuggestion() *string {
	return s.Suggestion
}

func (s *ListDoctorReportsResponseBodyDataSummaryReport) GetSummary() *string {
	return s.Summary
}

func (s *ListDoctorReportsResponseBodyDataSummaryReport) SetScore(v int32) *ListDoctorReportsResponseBodyDataSummaryReport {
	s.Score = &v
	return s
}

func (s *ListDoctorReportsResponseBodyDataSummaryReport) SetSuggestion(v string) *ListDoctorReportsResponseBodyDataSummaryReport {
	s.Suggestion = &v
	return s
}

func (s *ListDoctorReportsResponseBodyDataSummaryReport) SetSummary(v string) *ListDoctorReportsResponseBodyDataSummaryReport {
	s.Summary = &v
	return s
}

func (s *ListDoctorReportsResponseBodyDataSummaryReport) Validate() error {
	return dara.Validate(s)
}
