// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPodPagedLogsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContainers(v string) *GetPodPagedLogsRequest
	GetContainers() *string
	SetEndTime(v string) *GetPodPagedLogsRequest
	GetEndTime() *string
	SetIgnoreTruncate(v bool) *GetPodPagedLogsRequest
	GetIgnoreTruncate() *bool
	SetKeyWords(v string) *GetPodPagedLogsRequest
	GetKeyWords() *string
	SetMaxLines(v int32) *GetPodPagedLogsRequest
	GetMaxLines() *int32
	SetOffset(v int32) *GetPodPagedLogsRequest
	GetOffset() *int32
	SetPodUids(v string) *GetPodPagedLogsRequest
	GetPodUids() *string
	SetReverse(v bool) *GetPodPagedLogsRequest
	GetReverse() *bool
	SetSource(v string) *GetPodPagedLogsRequest
	GetSource() *string
	SetStartTime(v string) *GetPodPagedLogsRequest
	GetStartTime() *string
	SetToken(v string) *GetPodPagedLogsRequest
	GetToken() *string
}

type GetPodPagedLogsRequest struct {
	// The names of the containers whose logs you want to filter. Separate multiple container names with commas (,).
	//
	// example:
	//
	// pytorch,aimaster-worker
	Containers *string `json:"Containers,omitempty" xml:"Containers,omitempty"`
	// The end time of the time range for the query. Logs within the [StartTime, EndTime) range are queried. The time is in UTC. If the task is running, the default value is the current time. If the task has finished or stopped, the default value is the end time of the task.
	//
	// example:
	//
	// 2026-11-09T16:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// Specifies whether to ignore log truncation. If you set this parameter to false, single log entries that exceed a specific length threshold are truncated in the response. If you set this parameter to true, no log entries are truncated, but the logs may be returned in advance.
	//
	// example:
	//
	// true
	IgnoreTruncate *bool `json:"IgnoreTruncate,omitempty" xml:"IgnoreTruncate,omitempty"`
	// The search keyword. If this parameter is specified, only logs that contain the keyword are returned. By default, this parameter is left empty and all logs are retrieved. For more information about search rules, see [View task logs](https://www.alibabacloud.com/help/en/pai/view-training-jobs#2d60e12b946si).
	//
	// example:
	//
	// Error
	KeyWords *string `json:"KeyWords,omitempty" xml:"KeyWords,omitempty"`
	// The number of log lines to return for the paging query of logs. Valid values: 0 to 500. Default value: 100. A larger value results in a longer response time. Recommended value: 100.
	//
	// example:
	//
	// 100
	MaxLines *int32 `json:"MaxLines,omitempty" xml:"MaxLines,omitempty"`
	// The offset for the paging query of logs. The starting value is 0. Default value: 0.
	//
	// example:
	//
	// 10
	Offset *int32 `json:"Offset,omitempty" xml:"Offset,omitempty"`
	// The list of UIDs of historical nodes to be aggregated. If this parameter is left empty, the aggregated logs of the current pod and historical pods are queried by default. Separate multiple UIDs with commas (,).
	//
	// example:
	//
	// 5e4afefa-cc1e-49cf-bc87-xxxx,3ba4f9de-c4a8-45d3-972a-75645bxxxx
	PodUids *string `json:"PodUids,omitempty" xml:"PodUids,omitempty"`
	// Specifies whether to search logs in reverse order. If you set this parameter to true, logs with an offset less than the specified value are searched, and the returned logs are sorted in reverse chronological order. If you set this parameter to false, logs are returned in normal chronological order.
	//
	// example:
	//
	// false
	Reverse *bool `json:"Reverse,omitempty" xml:"Reverse,omitempty"`
	// The log source. Valid values:
	//
	// - stdout: Standard output.
	//
	// - stderr: Standard error.
	//
	// If this parameter is left empty, logs from all sources are queried.
	//
	// example:
	//
	// stderr
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The start time of the time range for the query. Logs within the [StartTime, EndTime) range are queried. If this parameter is left empty, the start time of the task is used by default.
	//
	// example:
	//
	// 2026-11-08T16:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The temporary token used for authentication.
	//
	// example:
	//
	// eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9*****
	Token *string `json:"Token,omitempty" xml:"Token,omitempty"`
}

func (s GetPodPagedLogsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetPodPagedLogsRequest) GoString() string {
	return s.String()
}

func (s *GetPodPagedLogsRequest) GetContainers() *string {
	return s.Containers
}

func (s *GetPodPagedLogsRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetPodPagedLogsRequest) GetIgnoreTruncate() *bool {
	return s.IgnoreTruncate
}

func (s *GetPodPagedLogsRequest) GetKeyWords() *string {
	return s.KeyWords
}

func (s *GetPodPagedLogsRequest) GetMaxLines() *int32 {
	return s.MaxLines
}

func (s *GetPodPagedLogsRequest) GetOffset() *int32 {
	return s.Offset
}

func (s *GetPodPagedLogsRequest) GetPodUids() *string {
	return s.PodUids
}

func (s *GetPodPagedLogsRequest) GetReverse() *bool {
	return s.Reverse
}

func (s *GetPodPagedLogsRequest) GetSource() *string {
	return s.Source
}

func (s *GetPodPagedLogsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetPodPagedLogsRequest) GetToken() *string {
	return s.Token
}

func (s *GetPodPagedLogsRequest) SetContainers(v string) *GetPodPagedLogsRequest {
	s.Containers = &v
	return s
}

func (s *GetPodPagedLogsRequest) SetEndTime(v string) *GetPodPagedLogsRequest {
	s.EndTime = &v
	return s
}

func (s *GetPodPagedLogsRequest) SetIgnoreTruncate(v bool) *GetPodPagedLogsRequest {
	s.IgnoreTruncate = &v
	return s
}

func (s *GetPodPagedLogsRequest) SetKeyWords(v string) *GetPodPagedLogsRequest {
	s.KeyWords = &v
	return s
}

func (s *GetPodPagedLogsRequest) SetMaxLines(v int32) *GetPodPagedLogsRequest {
	s.MaxLines = &v
	return s
}

func (s *GetPodPagedLogsRequest) SetOffset(v int32) *GetPodPagedLogsRequest {
	s.Offset = &v
	return s
}

func (s *GetPodPagedLogsRequest) SetPodUids(v string) *GetPodPagedLogsRequest {
	s.PodUids = &v
	return s
}

func (s *GetPodPagedLogsRequest) SetReverse(v bool) *GetPodPagedLogsRequest {
	s.Reverse = &v
	return s
}

func (s *GetPodPagedLogsRequest) SetSource(v string) *GetPodPagedLogsRequest {
	s.Source = &v
	return s
}

func (s *GetPodPagedLogsRequest) SetStartTime(v string) *GetPodPagedLogsRequest {
	s.StartTime = &v
	return s
}

func (s *GetPodPagedLogsRequest) SetToken(v string) *GetPodPagedLogsRequest {
	s.Token = &v
	return s
}

func (s *GetPodPagedLogsRequest) Validate() error {
	return dara.Validate(s)
}
