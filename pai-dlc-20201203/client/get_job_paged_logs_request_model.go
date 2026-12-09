// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobPagedLogsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContainers(v string) *GetJobPagedLogsRequest
	GetContainers() *string
	SetEndTime(v string) *GetJobPagedLogsRequest
	GetEndTime() *string
	SetIgnoreTruncate(v bool) *GetJobPagedLogsRequest
	GetIgnoreTruncate() *bool
	SetKeyWords(v string) *GetJobPagedLogsRequest
	GetKeyWords() *string
	SetMaxLines(v int32) *GetJobPagedLogsRequest
	GetMaxLines() *int32
	SetOffset(v int32) *GetJobPagedLogsRequest
	GetOffset() *int32
	SetPods(v string) *GetJobPagedLogsRequest
	GetPods() *string
	SetReverse(v bool) *GetJobPagedLogsRequest
	GetReverse() *bool
	SetSource(v string) *GetJobPagedLogsRequest
	GetSource() *string
	SetStartTime(v string) *GetJobPagedLogsRequest
	GetStartTime() *string
	SetToken(v string) *GetJobPagedLogsRequest
	GetToken() *string
}

type GetJobPagedLogsRequest struct {
	// The names of the containers whose logs you want to filter. Separate multiple container names with commas (,).
	//
	// example:
	//
	// pytorch,aimaster-worker
	Containers *string `json:"Containers,omitempty" xml:"Containers,omitempty"`
	// The end time of the time range for the query. The system queries logs within the [StartTime, EndTime) time range. The time must be in UTC.
	//
	// If the job is running, the default value is the current time. If the job is completed or stopped, the default value is the end time of the job.
	//
	// example:
	//
	// 2023-08-29T6:20:27Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// Specifies whether to ignore log truncation. If this parameter is set to false, single log entries that exceed a specific length threshold are truncated in the response. If this parameter is set to true, no logs are truncated, but the logs may be returned in advance.
	//
	// example:
	//
	// true
	IgnoreTruncate *bool `json:"IgnoreTruncate,omitempty" xml:"IgnoreTruncate,omitempty"`
	// The keyword used for search. If this parameter is not empty, only logs that contain the keyword are returned. The default value is empty, which means all logs are retrieved. For more information about search rules, see [View node logs](https://www.alibabacloud.com/help/en/pai/view-training-jobs#2d60e12b946si).
	//
	// example:
	//
	// Error
	KeyWords *string `json:"KeyWords,omitempty" xml:"KeyWords,omitempty"`
	// The number of log entries to return for paging in a paged query of logs. Valid values: 0 to 500. Default value: 100. A larger value results in a longer response time. The recommended value is 100.
	//
	// example:
	//
	// 100
	MaxLines *int32 `json:"MaxLines,omitempty" xml:"MaxLines,omitempty"`
	// The bias for paging in a paged query of logs. The starting value is 0. Default value: 0.
	//
	// example:
	//
	// 10
	Offset *int32 `json:"Offset,omitempty" xml:"Offset,omitempty"`
	// The IDs of the pods whose logs are to be aggregated. Separate multiple pod IDs with commas (,). If this parameter is left empty, the aggregated logs of all nodes are returned.
	//
	// example:
	//
	// dlcxxxxxxx-master-0,dlcxxxxxxx-worker-0
	Pods *string `json:"Pods,omitempty" xml:"Pods,omitempty"`
	// Specifies whether to search logs in reverse order. If this parameter is set to true, the system searches for logs with an offset less than the specified value and returns the logs in reverse chronological order. If this parameter is set to false, the logs are returned in normal chronological order.
	//
	// example:
	//
	// true
	Reverse *bool `json:"Reverse,omitempty" xml:"Reverse,omitempty"`
	// The log source. Valid values:
	//
	// - stdout: standard output.
	//
	// - stderr: standard error.
	//
	// - Empty: all sources.
	//
	// example:
	//
	// stdout
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The start time of the time range for the query. The system queries logs within the [StartTime, EndTime) time range. The time must be in UTC.
	//
	// If this parameter is left empty, the default value is the start time of the job.
	//
	// example:
	//
	// 2023-08-29T4:20:27Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The temporary token used for authentication.
	//
	// example:
	//
	// eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9*****
	Token *string `json:"Token,omitempty" xml:"Token,omitempty"`
}

func (s GetJobPagedLogsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetJobPagedLogsRequest) GoString() string {
	return s.String()
}

func (s *GetJobPagedLogsRequest) GetContainers() *string {
	return s.Containers
}

func (s *GetJobPagedLogsRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetJobPagedLogsRequest) GetIgnoreTruncate() *bool {
	return s.IgnoreTruncate
}

func (s *GetJobPagedLogsRequest) GetKeyWords() *string {
	return s.KeyWords
}

func (s *GetJobPagedLogsRequest) GetMaxLines() *int32 {
	return s.MaxLines
}

func (s *GetJobPagedLogsRequest) GetOffset() *int32 {
	return s.Offset
}

func (s *GetJobPagedLogsRequest) GetPods() *string {
	return s.Pods
}

func (s *GetJobPagedLogsRequest) GetReverse() *bool {
	return s.Reverse
}

func (s *GetJobPagedLogsRequest) GetSource() *string {
	return s.Source
}

func (s *GetJobPagedLogsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetJobPagedLogsRequest) GetToken() *string {
	return s.Token
}

func (s *GetJobPagedLogsRequest) SetContainers(v string) *GetJobPagedLogsRequest {
	s.Containers = &v
	return s
}

func (s *GetJobPagedLogsRequest) SetEndTime(v string) *GetJobPagedLogsRequest {
	s.EndTime = &v
	return s
}

func (s *GetJobPagedLogsRequest) SetIgnoreTruncate(v bool) *GetJobPagedLogsRequest {
	s.IgnoreTruncate = &v
	return s
}

func (s *GetJobPagedLogsRequest) SetKeyWords(v string) *GetJobPagedLogsRequest {
	s.KeyWords = &v
	return s
}

func (s *GetJobPagedLogsRequest) SetMaxLines(v int32) *GetJobPagedLogsRequest {
	s.MaxLines = &v
	return s
}

func (s *GetJobPagedLogsRequest) SetOffset(v int32) *GetJobPagedLogsRequest {
	s.Offset = &v
	return s
}

func (s *GetJobPagedLogsRequest) SetPods(v string) *GetJobPagedLogsRequest {
	s.Pods = &v
	return s
}

func (s *GetJobPagedLogsRequest) SetReverse(v bool) *GetJobPagedLogsRequest {
	s.Reverse = &v
	return s
}

func (s *GetJobPagedLogsRequest) SetSource(v string) *GetJobPagedLogsRequest {
	s.Source = &v
	return s
}

func (s *GetJobPagedLogsRequest) SetStartTime(v string) *GetJobPagedLogsRequest {
	s.StartTime = &v
	return s
}

func (s *GetJobPagedLogsRequest) SetToken(v string) *GetJobPagedLogsRequest {
	s.Token = &v
	return s
}

func (s *GetJobPagedLogsRequest) Validate() error {
	return dara.Validate(s)
}
