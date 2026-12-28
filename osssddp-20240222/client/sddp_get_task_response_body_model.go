// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *SddpGetTaskResponseBody
	GetRequestId() *string
	SetTaskDetail(v *SddpGetTaskResponseBodyTaskDetail) *SddpGetTaskResponseBody
	GetTaskDetail() *SddpGetTaskResponseBodyTaskDetail
}

type SddpGetTaskResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The task details, including the scheduling configuration, scan scope, enabling status, and run time.
	TaskDetail *SddpGetTaskResponseBodyTaskDetail `json:"TaskDetail,omitempty" xml:"TaskDetail,omitempty" type:"Struct"`
}

func (s SddpGetTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpGetTaskResponseBody) GoString() string {
	return s.String()
}

func (s *SddpGetTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpGetTaskResponseBody) GetTaskDetail() *SddpGetTaskResponseBodyTaskDetail {
	return s.TaskDetail
}

func (s *SddpGetTaskResponseBody) SetRequestId(v string) *SddpGetTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpGetTaskResponseBody) SetTaskDetail(v *SddpGetTaskResponseBodyTaskDetail) *SddpGetTaskResponseBody {
	s.TaskDetail = v
	return s
}

func (s *SddpGetTaskResponseBody) Validate() error {
	if s.TaskDetail != nil {
		if err := s.TaskDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SddpGetTaskResponseBodyTaskDetail struct {
	// The number of concurrent scans configured for the task.
	//
	// example:
	//
	// 4
	Concurrency *int32 `json:"Concurrency,omitempty" xml:"Concurrency,omitempty"`
	// The time when the task was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1797552000000
	GmtCreate *int64 `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The ID of the recognition task.
	//
	// example:
	//
	// 452801
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Specifies whether incremental scan is enabled for the task. A value of true indicates that incremental scan is enabled. A value of false indicates that incremental scan is disabled.
	IncrementScan *bool `json:"IncrementScan,omitempty" xml:"IncrementScan,omitempty"`
	// The ID of the data asset instance. This operation returns the name of the bucket that corresponds to the task.
	//
	// example:
	//
	// example-archive
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The saved immediate scan option. A value of true indicates that immediate scheduling is required when the configuration is saved.
	InstantlyScan *bool `json:"InstantlyScan,omitempty" xml:"InstantlyScan,omitempty"`
	// The end time of the last run. The value is a UNIX timestamp in milliseconds. If the end time is not recorded, the value is empty.
	//
	// example:
	//
	// 1797555600000
	LastEndTime *int64 `json:"LastEndTime,omitempty" xml:"LastEndTime,omitempty"`
	// The completion time of the last run, which corresponds to LastEndTime. The value is a UNIX timestamp in milliseconds. If the completion time is not recorded, the value is empty.
	//
	// example:
	//
	// 1797555600000
	LastFinishTime *int64 `json:"LastFinishTime,omitempty" xml:"LastFinishTime,omitempty"`
	// The start time of the last run. The value is a UNIX timestamp in milliseconds. If no run records exist, the value is empty.
	//
	// example:
	//
	// 1797552000000
	LastStartTime *int64 `json:"LastStartTime,omitempty" xml:"LastStartTime,omitempty"`
	// The name of the recognition task, which is the bucket name.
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
	// The saved periodic scheduling configuration, returned as a JSON object string. After parsing, intervalType is a string and can be EveryDay, EveryWeek, or EveryMonth. runHour and runMinute are integers. intervalDate is the date value within the period, ranging from 1 to 7 for weekly schedules and 1 to 28 for monthly schedules. For complete rules, see ScanPeriodConfig in SddpCreateTask.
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
	// The scheduling switch of the recognition task. A value of 1 indicates that the task is enabled and allows periodic scheduling. A value of 2 indicates that the task is paused, and no subsequent periodic tasks are generated during the pause. You can modify the status by calling SddpUpdateTaskStatus.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The saved scan scope, returned as a JSON object string. After parsing, type is an integer. A value of 0 indicates the entire bucket, and 1 indicates filtering by conditions. bucketList is a string array. include and exclude are optional objects that contain the string keys path, prefix, and fileType. sampleRate and depth are optional integers. instantlyScan and incrementScan are booleans that record the immediate scan and incremental scan settings saved when the task is created or updated. For complete rules, see UnStructIdentifyRange in SddpCreateTask.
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

func (s SddpGetTaskResponseBodyTaskDetail) String() string {
	return dara.Prettify(s)
}

func (s SddpGetTaskResponseBodyTaskDetail) GoString() string {
	return s.String()
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetConcurrency() *int32 {
	return s.Concurrency
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetId() *int64 {
	return s.Id
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetIncrementScan() *bool {
	return s.IncrementScan
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetInstanceId() *string {
	return s.InstanceId
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetInstantlyScan() *bool {
	return s.InstantlyScan
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetLastEndTime() *int64 {
	return s.LastEndTime
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetLastFinishTime() *int64 {
	return s.LastFinishTime
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetLastStartTime() *int64 {
	return s.LastStartTime
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetName() *string {
	return s.Name
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetRegionId() *string {
	return s.RegionId
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetScanPeriodConfig() *string {
	return s.ScanPeriodConfig
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetStatus() *int32 {
	return s.Status
}

func (s *SddpGetTaskResponseBodyTaskDetail) GetUnStructIdentifyRange() *string {
	return s.UnStructIdentifyRange
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetConcurrency(v int32) *SddpGetTaskResponseBodyTaskDetail {
	s.Concurrency = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetGmtCreate(v int64) *SddpGetTaskResponseBodyTaskDetail {
	s.GmtCreate = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetId(v int64) *SddpGetTaskResponseBodyTaskDetail {
	s.Id = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetIncrementScan(v bool) *SddpGetTaskResponseBodyTaskDetail {
	s.IncrementScan = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetInstanceId(v string) *SddpGetTaskResponseBodyTaskDetail {
	s.InstanceId = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetInstantlyScan(v bool) *SddpGetTaskResponseBodyTaskDetail {
	s.InstantlyScan = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetLastEndTime(v int64) *SddpGetTaskResponseBodyTaskDetail {
	s.LastEndTime = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetLastFinishTime(v int64) *SddpGetTaskResponseBodyTaskDetail {
	s.LastFinishTime = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetLastStartTime(v int64) *SddpGetTaskResponseBodyTaskDetail {
	s.LastStartTime = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetName(v string) *SddpGetTaskResponseBodyTaskDetail {
	s.Name = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetRegionId(v string) *SddpGetTaskResponseBodyTaskDetail {
	s.RegionId = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetScanPeriodConfig(v string) *SddpGetTaskResponseBodyTaskDetail {
	s.ScanPeriodConfig = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetStatus(v int32) *SddpGetTaskResponseBodyTaskDetail {
	s.Status = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) SetUnStructIdentifyRange(v string) *SddpGetTaskResponseBodyTaskDetail {
	s.UnStructIdentifyRange = &v
	return s
}

func (s *SddpGetTaskResponseBodyTaskDetail) Validate() error {
	return dara.Validate(s)
}
