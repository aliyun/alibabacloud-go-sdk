// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetBucketStatisticsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *SddpGetBucketStatisticsResponseBody
	GetRequestId() *string
	SetRuleList(v []*SddpGetBucketStatisticsResponseBodyRuleList) *SddpGetBucketStatisticsResponseBody
	GetRuleList() []*SddpGetBucketStatisticsResponseBodyRuleList
	SetStat(v *SddpGetBucketStatisticsResponseBodyStat) *SddpGetBucketStatisticsResponseBody
	GetStat() *SddpGetBucketStatisticsResponseBodyStat
	SetSyncStatus(v string) *SddpGetBucketStatisticsResponseBody
	GetSyncStatus() *string
	SetUsageStatistics(v string) *SddpGetBucketStatisticsResponseBody
	GetUsageStatistics() *string
}

type SddpGetBucketStatisticsResponseBody struct {
	// The unique identifier of the request, which can be used to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The top five recognition rules sorted in descending order of the total number of hits.
	RuleList []*SddpGetBucketStatisticsResponseBodyRuleList `json:"RuleList,omitempty" xml:"RuleList,omitempty" type:"Repeated"`
	// The number of objects in the bucket, counted by model tags and sensitive data recognition results.
	Stat *SddpGetBucketStatisticsResponseBodyStat `json:"Stat,omitempty" xml:"Stat,omitempty" type:"Struct"`
	// The status of the asynchronous query. Processing indicates that the query is in progress, and Completed indicates that the results are ready.
	//
	// example:
	//
	// Completed
	SyncStatus *string `json:"SyncStatus,omitempty" xml:"SyncStatus,omitempty"`
	// The OSS recognition usage of the bucket, returned as a JSON object string. You can use it to compare the cumulative usage of the current month with that of the previous full calendar month.
	//
	// | Key | JSON type | Description |
	//
	// | --- | --- | --- |
	//
	// | `available` | boolean | Specifies whether the usage data is obtained. If the value is false, only this flag is returned. You can query the data later. |
	//
	// | `currentStartDate` and `currentEndDate` | string | The first day of the current month and the day of the query. |
	//
	// | `previousStartDate` and `previousEndDate` | string | The first and last days of the previous full calendar month. |
	//
	// | `current` and `previous` | object | The cumulative usage of the current month and the usage of the previous full month. |
	//
	// | `current.textDetectSize` and `previous.textDetectSize` | integer | The amount of data for text recognition, in bytes. |
	//
	// | `current.aiTextUsed` and `previous.aiTextUsed` | integer | The AI text recognition usage, in the number of calls. |
	//
	// | `current.aiImageUsed` and `previous.aiImageUsed` | integer | The AI image recognition usage, in the number of calls. |
	//
	// The four date fields use the `YYYY-MM-DD` format in UTC+8. The following example shows the response when available is true.
	//
	// ```json
	//
	// {
	//
	//   "available": true,
	//
	//   "currentStartDate": "2026-12-01",
	//
	//   "currentEndDate": "2026-12-18",
	//
	//   "previousStartDate": "2026-11-01",
	//
	//   "previousEndDate": "2026-11-30",
	//
	//   "current": {
	//
	//     "textDetectSize": 1048576,
	//
	//     "aiTextUsed": 12,
	//
	//     "aiImageUsed": 3
	//
	//   },
	//
	//   "previous": {
	//
	//     "textDetectSize": 2097152,
	//
	//     "aiTextUsed": 28,
	//
	//     "aiImageUsed": 7
	//
	//   }
	//
	// }
	//
	// ```
	//
	// example:
	//
	// {"available":true,"currentStartDate":"2026-12-01","currentEndDate":"2026-12-18","previousStartDate":"2026-11-01","previousEndDate":"2026-11-30","current":{"textDetectSize":1048576,"aiTextUsed":12,"aiImageUsed":3},"previous":{"textDetectSize":2097152,"aiTextUsed":28,"aiImageUsed":7}}
	UsageStatistics *string `json:"UsageStatistics,omitempty" xml:"UsageStatistics,omitempty"`
}

func (s SddpGetBucketStatisticsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpGetBucketStatisticsResponseBody) GoString() string {
	return s.String()
}

func (s *SddpGetBucketStatisticsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpGetBucketStatisticsResponseBody) GetRuleList() []*SddpGetBucketStatisticsResponseBodyRuleList {
	return s.RuleList
}

func (s *SddpGetBucketStatisticsResponseBody) GetStat() *SddpGetBucketStatisticsResponseBodyStat {
	return s.Stat
}

func (s *SddpGetBucketStatisticsResponseBody) GetSyncStatus() *string {
	return s.SyncStatus
}

func (s *SddpGetBucketStatisticsResponseBody) GetUsageStatistics() *string {
	return s.UsageStatistics
}

func (s *SddpGetBucketStatisticsResponseBody) SetRequestId(v string) *SddpGetBucketStatisticsResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpGetBucketStatisticsResponseBody) SetRuleList(v []*SddpGetBucketStatisticsResponseBodyRuleList) *SddpGetBucketStatisticsResponseBody {
	s.RuleList = v
	return s
}

func (s *SddpGetBucketStatisticsResponseBody) SetStat(v *SddpGetBucketStatisticsResponseBodyStat) *SddpGetBucketStatisticsResponseBody {
	s.Stat = v
	return s
}

func (s *SddpGetBucketStatisticsResponseBody) SetSyncStatus(v string) *SddpGetBucketStatisticsResponseBody {
	s.SyncStatus = &v
	return s
}

func (s *SddpGetBucketStatisticsResponseBody) SetUsageStatistics(v string) *SddpGetBucketStatisticsResponseBody {
	s.UsageStatistics = &v
	return s
}

func (s *SddpGetBucketStatisticsResponseBody) Validate() error {
	if s.RuleList != nil {
		for _, item := range s.RuleList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Stat != nil {
		if err := s.Stat.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SddpGetBucketStatisticsResponseBodyRuleList struct {
	// The total number of hits of the rule across all recognized objects in the bucket.
	//
	// example:
	//
	// 42
	Count *int64 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The ID of the recognition rule.
	//
	// example:
	//
	// 2601
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the recognition rule.
	//
	// example:
	//
	// Email address
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s SddpGetBucketStatisticsResponseBodyRuleList) String() string {
	return dara.Prettify(s)
}

func (s SddpGetBucketStatisticsResponseBodyRuleList) GoString() string {
	return s.String()
}

func (s *SddpGetBucketStatisticsResponseBodyRuleList) GetCount() *int64 {
	return s.Count
}

func (s *SddpGetBucketStatisticsResponseBodyRuleList) GetId() *int64 {
	return s.Id
}

func (s *SddpGetBucketStatisticsResponseBodyRuleList) GetName() *string {
	return s.Name
}

func (s *SddpGetBucketStatisticsResponseBodyRuleList) SetCount(v int64) *SddpGetBucketStatisticsResponseBodyRuleList {
	s.Count = &v
	return s
}

func (s *SddpGetBucketStatisticsResponseBodyRuleList) SetId(v int64) *SddpGetBucketStatisticsResponseBodyRuleList {
	s.Id = &v
	return s
}

func (s *SddpGetBucketStatisticsResponseBodyRuleList) SetName(v string) *SddpGetBucketStatisticsResponseBodyRuleList {
	s.Name = &v
	return s
}

func (s *SddpGetBucketStatisticsResponseBodyRuleList) Validate() error {
	return dara.Validate(s)
}

type SddpGetBucketStatisticsResponseBodyStat struct {
	// The tag statistics of objects by model label. A single object can hit multiple labels.
	ModelTagStat []*SddpGetBucketStatisticsResponseBodyStatModelTagStat `json:"ModelTagStat,omitempty" xml:"ModelTagStat,omitempty" type:"Repeated"`
	// The number of recognized objects and sensitive objects in the bucket.
	SensitiveIdentifyStat *SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat `json:"SensitiveIdentifyStat,omitempty" xml:"SensitiveIdentifyStat,omitempty" type:"Struct"`
}

func (s SddpGetBucketStatisticsResponseBodyStat) String() string {
	return dara.Prettify(s)
}

func (s SddpGetBucketStatisticsResponseBodyStat) GoString() string {
	return s.String()
}

func (s *SddpGetBucketStatisticsResponseBodyStat) GetModelTagStat() []*SddpGetBucketStatisticsResponseBodyStatModelTagStat {
	return s.ModelTagStat
}

func (s *SddpGetBucketStatisticsResponseBodyStat) GetSensitiveIdentifyStat() *SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat {
	return s.SensitiveIdentifyStat
}

func (s *SddpGetBucketStatisticsResponseBodyStat) SetModelTagStat(v []*SddpGetBucketStatisticsResponseBodyStatModelTagStat) *SddpGetBucketStatisticsResponseBodyStat {
	s.ModelTagStat = v
	return s
}

func (s *SddpGetBucketStatisticsResponseBodyStat) SetSensitiveIdentifyStat(v *SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat) *SddpGetBucketStatisticsResponseBodyStat {
	s.SensitiveIdentifyStat = v
	return s
}

func (s *SddpGetBucketStatisticsResponseBodyStat) Validate() error {
	if s.ModelTagStat != nil {
		for _, item := range s.ModelTagStat {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SensitiveIdentifyStat != nil {
		if err := s.SensitiveIdentifyStat.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SddpGetBucketStatisticsResponseBodyStatModelTagStat struct {
	// The number of distinct objects that hit the tag.
	//
	// example:
	//
	// 8
	Count *int64 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The ID of the model tag.
	//
	// example:
	//
	// 101
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the model tag. Available only when the name is included in the response.
	//
	// example:
	//
	// Sensitive data
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s SddpGetBucketStatisticsResponseBodyStatModelTagStat) String() string {
	return dara.Prettify(s)
}

func (s SddpGetBucketStatisticsResponseBodyStatModelTagStat) GoString() string {
	return s.String()
}

func (s *SddpGetBucketStatisticsResponseBodyStatModelTagStat) GetCount() *int64 {
	return s.Count
}

func (s *SddpGetBucketStatisticsResponseBodyStatModelTagStat) GetId() *int64 {
	return s.Id
}

func (s *SddpGetBucketStatisticsResponseBodyStatModelTagStat) GetName() *string {
	return s.Name
}

func (s *SddpGetBucketStatisticsResponseBodyStatModelTagStat) SetCount(v int64) *SddpGetBucketStatisticsResponseBodyStatModelTagStat {
	s.Count = &v
	return s
}

func (s *SddpGetBucketStatisticsResponseBodyStatModelTagStat) SetId(v int64) *SddpGetBucketStatisticsResponseBodyStatModelTagStat {
	s.Id = &v
	return s
}

func (s *SddpGetBucketStatisticsResponseBodyStatModelTagStat) SetName(v string) *SddpGetBucketStatisticsResponseBodyStatModelTagStat {
	s.Name = &v
	return s
}

func (s *SddpGetBucketStatisticsResponseBodyStatModelTagStat) Validate() error {
	return dara.Validate(s)
}

type SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat struct {
	// The number of recognized objects included in the statistics.
	//
	// example:
	//
	// 30
	IdentifiedCount *int64 `json:"IdentifiedCount,omitempty" xml:"IdentifiedCount,omitempty"`
	// The number of objects that hit at least one piece of sensitive data.
	//
	// example:
	//
	// 8
	SensitiveCount *int64 `json:"SensitiveCount,omitempty" xml:"SensitiveCount,omitempty"`
	// The total number of objects included in the recognition result statistics.
	//
	// example:
	//
	// 30
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat) String() string {
	return dara.Prettify(s)
}

func (s SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat) GoString() string {
	return s.String()
}

func (s *SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat) GetIdentifiedCount() *int64 {
	return s.IdentifiedCount
}

func (s *SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat) GetSensitiveCount() *int64 {
	return s.SensitiveCount
}

func (s *SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat) GetTotal() *int64 {
	return s.Total
}

func (s *SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat) SetIdentifiedCount(v int64) *SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat {
	s.IdentifiedCount = &v
	return s
}

func (s *SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat) SetSensitiveCount(v int64) *SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat {
	s.SensitiveCount = &v
	return s
}

func (s *SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat) SetTotal(v int64) *SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat {
	s.Total = &v
	return s
}

func (s *SddpGetBucketStatisticsResponseBodyStatSensitiveIdentifyStat) Validate() error {
	return dara.Validate(s)
}
