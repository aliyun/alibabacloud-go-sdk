// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDoctorReportComponentSummaryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetDoctorReportComponentSummaryResponseBodyData) *GetDoctorReportComponentSummaryResponseBody
	GetData() *GetDoctorReportComponentSummaryResponseBodyData
	SetRequestId(v string) *GetDoctorReportComponentSummaryResponseBody
	GetRequestId() *string
}

type GetDoctorReportComponentSummaryResponseBody struct {
	// The report content.
	Data *GetDoctorReportComponentSummaryResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// DD6B1B2A-5837-5237-ABE4-FF0C8944****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetDoctorReportComponentSummaryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDoctorReportComponentSummaryResponseBody) GoString() string {
	return s.String()
}

func (s *GetDoctorReportComponentSummaryResponseBody) GetData() *GetDoctorReportComponentSummaryResponseBodyData {
	return s.Data
}

func (s *GetDoctorReportComponentSummaryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDoctorReportComponentSummaryResponseBody) SetData(v *GetDoctorReportComponentSummaryResponseBodyData) *GetDoctorReportComponentSummaryResponseBody {
	s.Data = v
	return s
}

func (s *GetDoctorReportComponentSummaryResponseBody) SetRequestId(v string) *GetDoctorReportComponentSummaryResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDoctorReportComponentSummaryResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDoctorReportComponentSummaryResponseBodyData struct {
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
	// The compute health score is 88. The cluster is in a healthy state. Keep it up.
	//
	// Compute task scan
	//
	// A total of 1,518 compute tasks in the cluster were scanned, including 209 unhealthy tasks, 596 subhealthy tasks, and 713 healthy tasks.
	//
	// Details:
	//
	//        There are 1,518 Tez tasks with a weighted average score of 88. The memory usage accounts for 100.0% of the overall cluster, and the CPU usage accounts for 100.0% of the overall cluster. Among them, 209 tasks are unhealthy and 596 tasks are subhealthy.
	//
	// You can click \"\"View Details\"\" in the task details list below to view specific issues and solutions. The \"\"Top 20 Low-Score Tasks by Memory Compute Time (GB*Sec)\"\" table is sorted by memory compute time. Since large tasks may have a greater impact on the overall cluster, prioritize them.
	//
	// Low memory utilization
	//
	// The overall memory utilization of the cluster is 47.8%, which is low. Compute resources are wasted. Prioritize optimizing the top tasks with high memory compute time and low memory utilization.
	//
	// Among them, the average memory utilization of Tez jobs is 47.8%
	Suggestion *string `json:"Suggestion,omitempty" xml:"Suggestion,omitempty"`
	// The report summary.
	//
	// example:
	//
	// [Compute Detection] The compute health score is 88. The health status is good. Keep up the good work.
	//
	// Most tasks in the cluster remain healthy.
	//
	// The cluster memory utilization is 47.8%, which is low
	Summary *string `json:"Summary,omitempty" xml:"Summary,omitempty"`
}

func (s GetDoctorReportComponentSummaryResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetDoctorReportComponentSummaryResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetDoctorReportComponentSummaryResponseBodyData) GetScore() *int32 {
	return s.Score
}

func (s *GetDoctorReportComponentSummaryResponseBodyData) GetSuggestion() *string {
	return s.Suggestion
}

func (s *GetDoctorReportComponentSummaryResponseBodyData) GetSummary() *string {
	return s.Summary
}

func (s *GetDoctorReportComponentSummaryResponseBodyData) SetScore(v int32) *GetDoctorReportComponentSummaryResponseBodyData {
	s.Score = &v
	return s
}

func (s *GetDoctorReportComponentSummaryResponseBodyData) SetSuggestion(v string) *GetDoctorReportComponentSummaryResponseBodyData {
	s.Suggestion = &v
	return s
}

func (s *GetDoctorReportComponentSummaryResponseBodyData) SetSummary(v string) *GetDoctorReportComponentSummaryResponseBodyData {
	s.Summary = &v
	return s
}

func (s *GetDoctorReportComponentSummaryResponseBodyData) Validate() error {
	return dara.Validate(s)
}
