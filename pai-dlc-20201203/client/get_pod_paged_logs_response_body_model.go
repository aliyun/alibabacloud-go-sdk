// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPodPagedLogsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetContainer(v string) *GetPodPagedLogsResponseBody
	GetContainer() *string
	SetContainerInfo(v *ContainerInfo) *GetPodPagedLogsResponseBody
	GetContainerInfo() *ContainerInfo
	SetEndTime(v string) *GetPodPagedLogsResponseBody
	GetEndTime() *string
	SetJobId(v string) *GetPodPagedLogsResponseBody
	GetJobId() *string
	SetLatestLogOffset(v int32) *GetPodPagedLogsResponseBody
	GetLatestLogOffset() *int32
	SetLogs(v []*LogInfo) *GetPodPagedLogsResponseBody
	GetLogs() []*LogInfo
	SetMaxLines(v int32) *GetPodPagedLogsResponseBody
	GetMaxLines() *int32
	SetPodId(v string) *GetPodPagedLogsResponseBody
	GetPodId() *string
	SetPodUids(v []*string) *GetPodPagedLogsResponseBody
	GetPodUids() []*string
	SetRequestId(v string) *GetPodPagedLogsResponseBody
	GetRequestId() *string
	SetReverse(v bool) *GetPodPagedLogsResponseBody
	GetReverse() *bool
	SetStartTime(v string) *GetPodPagedLogsResponseBody
	GetStartTime() *string
	SetTotalLogsCount(v int32) *GetPodPagedLogsResponseBody
	GetTotalLogsCount() *int32
}

type GetPodPagedLogsResponseBody struct {
	// The name of the container used to filter logs.
	//
	// example:
	//
	// pytorch
	Container *string `json:"Container,omitempty" xml:"Container,omitempty"`
	// The information about the containers that may be associated with the node.
	ContainerInfo *ContainerInfo `json:"ContainerInfo,omitempty" xml:"ContainerInfo,omitempty"`
	// The end time of the current log query. The time is in UTC.
	//
	// example:
	//
	// 2023-11-09T16:00:00Z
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
	// The list of DLC job logs returned in the current query.
	Logs []*LogInfo `json:"Logs,omitempty" xml:"Logs,omitempty" type:"Repeated"`
	// The number of log entries returned in the current query.
	//
	// example:
	//
	// 100
	MaxLines *int32 `json:"MaxLines,omitempty" xml:"MaxLines,omitempty"`
	// The ID of the task node that contains the logs to query.
	//
	// example:
	//
	// dlcxxxxxx-master-0
	PodId *string `json:"PodId,omitempty" xml:"PodId,omitempty"`
	// The UIDs of the requested pods.
	PodUids []*string `json:"PodUids,omitempty" xml:"PodUids,omitempty" type:"Repeated"`
	// The request ID used for diagnostics and troubleshooting.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the logs are sorted in descending order. Valid values:
	//
	// - **true**: The logs are sorted in descending order.
	//
	// - **false**: The logs are sorted in ascending order.
	Reverse *bool `json:"Reverse,omitempty" xml:"Reverse,omitempty"`
	// The start time of the current log query. The time is in UTC.
	//
	// example:
	//
	// 2023-11-08T16:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The total number of aggregated log entries in the current query.
	//
	// example:
	//
	// 1000
	TotalLogsCount *int32 `json:"TotalLogsCount,omitempty" xml:"TotalLogsCount,omitempty"`
}

func (s GetPodPagedLogsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetPodPagedLogsResponseBody) GoString() string {
	return s.String()
}

func (s *GetPodPagedLogsResponseBody) GetContainer() *string {
	return s.Container
}

func (s *GetPodPagedLogsResponseBody) GetContainerInfo() *ContainerInfo {
	return s.ContainerInfo
}

func (s *GetPodPagedLogsResponseBody) GetEndTime() *string {
	return s.EndTime
}

func (s *GetPodPagedLogsResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *GetPodPagedLogsResponseBody) GetLatestLogOffset() *int32 {
	return s.LatestLogOffset
}

func (s *GetPodPagedLogsResponseBody) GetLogs() []*LogInfo {
	return s.Logs
}

func (s *GetPodPagedLogsResponseBody) GetMaxLines() *int32 {
	return s.MaxLines
}

func (s *GetPodPagedLogsResponseBody) GetPodId() *string {
	return s.PodId
}

func (s *GetPodPagedLogsResponseBody) GetPodUids() []*string {
	return s.PodUids
}

func (s *GetPodPagedLogsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetPodPagedLogsResponseBody) GetReverse() *bool {
	return s.Reverse
}

func (s *GetPodPagedLogsResponseBody) GetStartTime() *string {
	return s.StartTime
}

func (s *GetPodPagedLogsResponseBody) GetTotalLogsCount() *int32 {
	return s.TotalLogsCount
}

func (s *GetPodPagedLogsResponseBody) SetContainer(v string) *GetPodPagedLogsResponseBody {
	s.Container = &v
	return s
}

func (s *GetPodPagedLogsResponseBody) SetContainerInfo(v *ContainerInfo) *GetPodPagedLogsResponseBody {
	s.ContainerInfo = v
	return s
}

func (s *GetPodPagedLogsResponseBody) SetEndTime(v string) *GetPodPagedLogsResponseBody {
	s.EndTime = &v
	return s
}

func (s *GetPodPagedLogsResponseBody) SetJobId(v string) *GetPodPagedLogsResponseBody {
	s.JobId = &v
	return s
}

func (s *GetPodPagedLogsResponseBody) SetLatestLogOffset(v int32) *GetPodPagedLogsResponseBody {
	s.LatestLogOffset = &v
	return s
}

func (s *GetPodPagedLogsResponseBody) SetLogs(v []*LogInfo) *GetPodPagedLogsResponseBody {
	s.Logs = v
	return s
}

func (s *GetPodPagedLogsResponseBody) SetMaxLines(v int32) *GetPodPagedLogsResponseBody {
	s.MaxLines = &v
	return s
}

func (s *GetPodPagedLogsResponseBody) SetPodId(v string) *GetPodPagedLogsResponseBody {
	s.PodId = &v
	return s
}

func (s *GetPodPagedLogsResponseBody) SetPodUids(v []*string) *GetPodPagedLogsResponseBody {
	s.PodUids = v
	return s
}

func (s *GetPodPagedLogsResponseBody) SetRequestId(v string) *GetPodPagedLogsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetPodPagedLogsResponseBody) SetReverse(v bool) *GetPodPagedLogsResponseBody {
	s.Reverse = &v
	return s
}

func (s *GetPodPagedLogsResponseBody) SetStartTime(v string) *GetPodPagedLogsResponseBody {
	s.StartTime = &v
	return s
}

func (s *GetPodPagedLogsResponseBody) SetTotalLogsCount(v int32) *GetPodPagedLogsResponseBody {
	s.TotalLogsCount = &v
	return s
}

func (s *GetPodPagedLogsResponseBody) Validate() error {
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
