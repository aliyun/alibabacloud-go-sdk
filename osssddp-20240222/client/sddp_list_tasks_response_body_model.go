// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *SddpListTasksResponseBody
	GetCurrentPage() *int32
	SetItems(v []*SddpListTasksResponseBodyItems) *SddpListTasksResponseBody
	GetItems() []*SddpListTasksResponseBodyItems
	SetPageSize(v int32) *SddpListTasksResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *SddpListTasksResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *SddpListTasksResponseBody
	GetTotalCount() *int64
}

type SddpListTasksResponseBody struct {
	// The current page number.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The OSS identification tasks on the current page.
	Items []*SddpListTasksResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries that meet the query conditions.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s SddpListTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpListTasksResponseBody) GoString() string {
	return s.String()
}

func (s *SddpListTasksResponseBody) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *SddpListTasksResponseBody) GetItems() []*SddpListTasksResponseBodyItems {
	return s.Items
}

func (s *SddpListTasksResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *SddpListTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpListTasksResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *SddpListTasksResponseBody) SetCurrentPage(v int32) *SddpListTasksResponseBody {
	s.CurrentPage = &v
	return s
}

func (s *SddpListTasksResponseBody) SetItems(v []*SddpListTasksResponseBodyItems) *SddpListTasksResponseBody {
	s.Items = v
	return s
}

func (s *SddpListTasksResponseBody) SetPageSize(v int32) *SddpListTasksResponseBody {
	s.PageSize = &v
	return s
}

func (s *SddpListTasksResponseBody) SetRequestId(v string) *SddpListTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpListTasksResponseBody) SetTotalCount(v int64) *SddpListTasksResponseBody {
	s.TotalCount = &v
	return s
}

func (s *SddpListTasksResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SddpListTasksResponseBodyItems struct {
	// The time when the task was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1797552000000
	GmtCreate *int64 `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The ID of the identification task.
	//
	// example:
	//
	// 452801
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Indicates whether incremental scan is enabled for the task. A value of true indicates that incremental scan is enabled, and a value of false indicates that it is disabled.
	IncrementScan *bool `json:"IncrementScan,omitempty" xml:"IncrementScan,omitempty"`
	// The ID of the data asset instance. This operation returns the name of the bucket associated with the task.
	//
	// example:
	//
	// example-archive
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The saved immediate scan option. A value of true indicates that immediate scheduling is required when the configuration is saved.
	InstantlyScan *bool `json:"InstantlyScan,omitempty" xml:"InstantlyScan,omitempty"`
	// The end time of the last run. The value is a UNIX timestamp in milliseconds. This parameter is empty if the end time is not recorded.
	//
	// example:
	//
	// 1797555600000
	LastEndTime *int64 `json:"LastEndTime,omitempty" xml:"LastEndTime,omitempty"`
	// The end time of the last run, which corresponds to LastEndTime. The value is a UNIX timestamp in milliseconds. This parameter is empty if the end time is not recorded.
	//
	// example:
	//
	// 1797555600000
	LastFinishTime *int64 `json:"LastFinishTime,omitempty" xml:"LastFinishTime,omitempty"`
	// The start time of the last run. The value is a UNIX timestamp in milliseconds. This parameter is empty if no run records are available.
	//
	// example:
	//
	// 1797552000000
	LastStartTime *int64 `json:"LastStartTime,omitempty" xml:"LastStartTime,omitempty"`
	// The name of the identification task. The task name is the bucket name.
	//
	// example:
	//
	// example-archive
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the OSS region.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The saved periodic scheduling configuration, returned as a JSON object string. After parsing, intervalType is a string and can be `EveryDay` (daily), `EveryWeek` (weekly), or `EveryMonth` (monthly). runHour and runMinute are integers. intervalDate is the day value within the period, ranging from 1 to 7 for weekly and 1 to 28 for monthly. For complete rules, see ScanPeriodConfig in SddpCreateTask.
	//
	// ```json
	//
	// {
	//
	//   "intervalType": "EveryWeek",
	//
	//   "intervalDate": "1",
	//
	//   "runHour": 2,
	//
	//   "runMinute": 0
	//
	// }
	//
	// ```
	//
	// example:
	//
	// {"intervalType":"EveryDay","runHour":2,"runMinute":0}
	ScanPeriodConfig *string `json:"ScanPeriodConfig,omitempty" xml:"ScanPeriodConfig,omitempty"`
	// The scheduling status of the identification task. Valid values: `1` (Enabled, which allows periodic scheduling) and `2` (Paused, during which no subsequent periodic tasks are generated). You can call the SddpUpdateTaskStatus operation to modify the status.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The saved scan scope, returned as a JSON object string. After parsing, type is an integer. A value of `0` indicates the entire bucket, and `1` indicates filtering by condition. bucketList is a string array. include and exclude are optional objects that contain the string keys path, prefix, and fileType. sampleRate and depth are optional integers. instantlyScan and incrementScan are booleans that record the immediate scan and incremental scan settings saved when the task is created or updated. For complete rules, see UnStructIdentifyRange in SddpCreateTask.
	//
	// ```json
	//
	// {
	//
	//   "type": 1,
	//
	//   "bucketList": [
	//
	//     "example-archive"
	//
	//   ],
	//
	//   "include": {
	//
	//     "path": "reports",
	//
	//     "fileType": ".pdf,.csv"
	//
	//   },
	//
	//   "exclude": {
	//
	//     "path": "reports/archive"
	//
	//   },
	//
	//   "sampleRate": 100,
	//
	//   "depth": 3,
	//
	//   "instantlyScan": false,
	//
	//   "incrementScan": true
	//
	// }
	//
	// ```
	//
	// example:
	//
	// {"type":0,"bucketList":["example-archive"]}
	UnStructIdentifyRange *string `json:"UnStructIdentifyRange,omitempty" xml:"UnStructIdentifyRange,omitempty"`
}

func (s SddpListTasksResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s SddpListTasksResponseBodyItems) GoString() string {
	return s.String()
}

func (s *SddpListTasksResponseBodyItems) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *SddpListTasksResponseBodyItems) GetId() *int64 {
	return s.Id
}

func (s *SddpListTasksResponseBodyItems) GetIncrementScan() *bool {
	return s.IncrementScan
}

func (s *SddpListTasksResponseBodyItems) GetInstanceId() *string {
	return s.InstanceId
}

func (s *SddpListTasksResponseBodyItems) GetInstantlyScan() *bool {
	return s.InstantlyScan
}

func (s *SddpListTasksResponseBodyItems) GetLastEndTime() *int64 {
	return s.LastEndTime
}

func (s *SddpListTasksResponseBodyItems) GetLastFinishTime() *int64 {
	return s.LastFinishTime
}

func (s *SddpListTasksResponseBodyItems) GetLastStartTime() *int64 {
	return s.LastStartTime
}

func (s *SddpListTasksResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *SddpListTasksResponseBodyItems) GetRegionId() *string {
	return s.RegionId
}

func (s *SddpListTasksResponseBodyItems) GetScanPeriodConfig() *string {
	return s.ScanPeriodConfig
}

func (s *SddpListTasksResponseBodyItems) GetStatus() *int32 {
	return s.Status
}

func (s *SddpListTasksResponseBodyItems) GetUnStructIdentifyRange() *string {
	return s.UnStructIdentifyRange
}

func (s *SddpListTasksResponseBodyItems) SetGmtCreate(v int64) *SddpListTasksResponseBodyItems {
	s.GmtCreate = &v
	return s
}

func (s *SddpListTasksResponseBodyItems) SetId(v int64) *SddpListTasksResponseBodyItems {
	s.Id = &v
	return s
}

func (s *SddpListTasksResponseBodyItems) SetIncrementScan(v bool) *SddpListTasksResponseBodyItems {
	s.IncrementScan = &v
	return s
}

func (s *SddpListTasksResponseBodyItems) SetInstanceId(v string) *SddpListTasksResponseBodyItems {
	s.InstanceId = &v
	return s
}

func (s *SddpListTasksResponseBodyItems) SetInstantlyScan(v bool) *SddpListTasksResponseBodyItems {
	s.InstantlyScan = &v
	return s
}

func (s *SddpListTasksResponseBodyItems) SetLastEndTime(v int64) *SddpListTasksResponseBodyItems {
	s.LastEndTime = &v
	return s
}

func (s *SddpListTasksResponseBodyItems) SetLastFinishTime(v int64) *SddpListTasksResponseBodyItems {
	s.LastFinishTime = &v
	return s
}

func (s *SddpListTasksResponseBodyItems) SetLastStartTime(v int64) *SddpListTasksResponseBodyItems {
	s.LastStartTime = &v
	return s
}

func (s *SddpListTasksResponseBodyItems) SetName(v string) *SddpListTasksResponseBodyItems {
	s.Name = &v
	return s
}

func (s *SddpListTasksResponseBodyItems) SetRegionId(v string) *SddpListTasksResponseBodyItems {
	s.RegionId = &v
	return s
}

func (s *SddpListTasksResponseBodyItems) SetScanPeriodConfig(v string) *SddpListTasksResponseBodyItems {
	s.ScanPeriodConfig = &v
	return s
}

func (s *SddpListTasksResponseBodyItems) SetStatus(v int32) *SddpListTasksResponseBodyItems {
	s.Status = &v
	return s
}

func (s *SddpListTasksResponseBodyItems) SetUnStructIdentifyRange(v string) *SddpListTasksResponseBodyItems {
	s.UnStructIdentifyRange = &v
	return s
}

func (s *SddpListTasksResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
