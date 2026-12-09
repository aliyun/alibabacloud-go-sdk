// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobPagedLogsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetContainerInfo(v *ContainerInfo) *GetJobPagedLogsResponseBody
	GetContainerInfo() *ContainerInfo
	SetContainers(v string) *GetJobPagedLogsResponseBody
	GetContainers() *string
	SetEndTime(v string) *GetJobPagedLogsResponseBody
	GetEndTime() *string
	SetJobId(v string) *GetJobPagedLogsResponseBody
	GetJobId() *string
	SetLatestLogOffset(v int32) *GetJobPagedLogsResponseBody
	GetLatestLogOffset() *int32
	SetLogs(v []*LogInfo) *GetJobPagedLogsResponseBody
	GetLogs() []*LogInfo
	SetMaxLines(v int32) *GetJobPagedLogsResponseBody
	GetMaxLines() *int32
	SetPods(v []*string) *GetJobPagedLogsResponseBody
	GetPods() []*string
	SetRequestId(v string) *GetJobPagedLogsResponseBody
	GetRequestId() *string
	SetReverse(v bool) *GetJobPagedLogsResponseBody
	GetReverse() *bool
	SetStartTime(v string) *GetJobPagedLogsResponseBody
	GetStartTime() *string
	SetTotalLogsCount(v int32) *GetJobPagedLogsResponseBody
	GetTotalLogsCount() *int32
}

type GetJobPagedLogsResponseBody struct {
	// The information about the containers that may be involved in the node.
	ContainerInfo *ContainerInfo `json:"ContainerInfo,omitempty" xml:"ContainerInfo,omitempty"`
	// The names of the containers whose logs are filtered. Separate multiple container names with commas (,).
	//
	// example:
	//
	// pytorch,aimaster-worker
	Containers *string `json:"Containers,omitempty" xml:"Containers,omitempty"`
	// The end time of the current log query. The time is in UTC.
	//
	// example:
	//
	// 2023-08-29T6:20:27Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The job ID.
	//
	// example:
	//
	// dlcxxxxxx
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The offset of the last log entry in the current query.
	//
	// example:
	//
	// 109
	LatestLogOffset *int32 `json:"LatestLogOffset,omitempty" xml:"LatestLogOffset,omitempty"`
	// The list of DLC job logs returned in this query.
	Logs []*LogInfo `json:"Logs,omitempty" xml:"Logs,omitempty" type:"Repeated"`
	// The number of log entries returned in the current query.
	//
	// example:
	//
	// 100
	MaxLines *int32 `json:"MaxLines,omitempty" xml:"MaxLines,omitempty"`
	// The list of requested pod IDs.
	Pods []*string `json:"Pods,omitempty" xml:"Pods,omitempty" type:"Repeated"`
	// The request ID, which is used for diagnostics and troubleshooting.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Specifies whether the logs are sorted in descending order. Valid values:
	//
	// - **true**: The logs are sorted in descending order.
	//
	// - **false**: The logs are sorted in ascending order.
	//
	// example:
	//
	// true
	Reverse *bool `json:"Reverse,omitempty" xml:"Reverse,omitempty"`
	// The start time of the aggregated logs. The time is in UTC.
	//
	// example:
	//
	// 2023-08-29T4:20:27Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The total number of aggregated log entries that match the current query.
	//
	// example:
	//
	// 1000
	TotalLogsCount *int32 `json:"TotalLogsCount,omitempty" xml:"TotalLogsCount,omitempty"`
}

func (s GetJobPagedLogsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetJobPagedLogsResponseBody) GoString() string {
	return s.String()
}

func (s *GetJobPagedLogsResponseBody) GetContainerInfo() *ContainerInfo {
	return s.ContainerInfo
}

func (s *GetJobPagedLogsResponseBody) GetContainers() *string {
	return s.Containers
}

func (s *GetJobPagedLogsResponseBody) GetEndTime() *string {
	return s.EndTime
}

func (s *GetJobPagedLogsResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *GetJobPagedLogsResponseBody) GetLatestLogOffset() *int32 {
	return s.LatestLogOffset
}

func (s *GetJobPagedLogsResponseBody) GetLogs() []*LogInfo {
	return s.Logs
}

func (s *GetJobPagedLogsResponseBody) GetMaxLines() *int32 {
	return s.MaxLines
}

func (s *GetJobPagedLogsResponseBody) GetPods() []*string {
	return s.Pods
}

func (s *GetJobPagedLogsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetJobPagedLogsResponseBody) GetReverse() *bool {
	return s.Reverse
}

func (s *GetJobPagedLogsResponseBody) GetStartTime() *string {
	return s.StartTime
}

func (s *GetJobPagedLogsResponseBody) GetTotalLogsCount() *int32 {
	return s.TotalLogsCount
}

func (s *GetJobPagedLogsResponseBody) SetContainerInfo(v *ContainerInfo) *GetJobPagedLogsResponseBody {
	s.ContainerInfo = v
	return s
}

func (s *GetJobPagedLogsResponseBody) SetContainers(v string) *GetJobPagedLogsResponseBody {
	s.Containers = &v
	return s
}

func (s *GetJobPagedLogsResponseBody) SetEndTime(v string) *GetJobPagedLogsResponseBody {
	s.EndTime = &v
	return s
}

func (s *GetJobPagedLogsResponseBody) SetJobId(v string) *GetJobPagedLogsResponseBody {
	s.JobId = &v
	return s
}

func (s *GetJobPagedLogsResponseBody) SetLatestLogOffset(v int32) *GetJobPagedLogsResponseBody {
	s.LatestLogOffset = &v
	return s
}

func (s *GetJobPagedLogsResponseBody) SetLogs(v []*LogInfo) *GetJobPagedLogsResponseBody {
	s.Logs = v
	return s
}

func (s *GetJobPagedLogsResponseBody) SetMaxLines(v int32) *GetJobPagedLogsResponseBody {
	s.MaxLines = &v
	return s
}

func (s *GetJobPagedLogsResponseBody) SetPods(v []*string) *GetJobPagedLogsResponseBody {
	s.Pods = v
	return s
}

func (s *GetJobPagedLogsResponseBody) SetRequestId(v string) *GetJobPagedLogsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetJobPagedLogsResponseBody) SetReverse(v bool) *GetJobPagedLogsResponseBody {
	s.Reverse = &v
	return s
}

func (s *GetJobPagedLogsResponseBody) SetStartTime(v string) *GetJobPagedLogsResponseBody {
	s.StartTime = &v
	return s
}

func (s *GetJobPagedLogsResponseBody) SetTotalLogsCount(v int32) *GetJobPagedLogsResponseBody {
	s.TotalLogsCount = &v
	return s
}

func (s *GetJobPagedLogsResponseBody) Validate() error {
	if s.ContainerInfo != nil {
		if err := s.ContainerInfo.Validate(); err != nil {
			return err
		}
	}
	if s.Logs != nil {
		for _, item := range s.Logs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
