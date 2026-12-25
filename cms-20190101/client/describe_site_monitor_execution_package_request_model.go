// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSiteMonitorExecutionPackageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v int64) *DescribeSiteMonitorExecutionPackageRequest
	GetEndTime() *int64
	SetProbeIp(v string) *DescribeSiteMonitorExecutionPackageRequest
	GetProbeIp() *string
	SetStartTime(v int64) *DescribeSiteMonitorExecutionPackageRequest
	GetStartTime() *int64
	SetTaskId(v string) *DescribeSiteMonitorExecutionPackageRequest
	GetTaskId() *string
	SetTransactionId(v string) *DescribeSiteMonitorExecutionPackageRequest
	GetTransactionId() *string
}

type DescribeSiteMonitorExecutionPackageRequest struct {
	// The end time of the query interval, specified as a UNIX timestamp in milliseconds. If either StartTime or EndTime is not specified, the data from the last 10 minutes is queried.
	//
	// example:
	//
	// 1798011060000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The source IP address of the detection point used for the task execution.
	//
	// example:
	//
	// 192.0.2.24
	ProbeIp *string `json:"ProbeIp,omitempty" xml:"ProbeIp,omitempty"`
	// The start time of the query interval, specified as a UNIX timestamp in milliseconds. If either StartTime or EndTime is not specified, the data from the last 10 minutes is queried.
	//
	// example:
	//
	// 1798011000000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The ID of the site monitoring task to query.
	//
	// example:
	//
	// 6f79d2a1-4b5c-48e2-9d13-0ac57f6b802e
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The transaction ID of a single execution of the site monitoring task.
	//
	// example:
	//
	// b2464c8e-91de-4a20-8f37-6c28e0a5791b
	TransactionId *string `json:"TransactionId,omitempty" xml:"TransactionId,omitempty"`
}

func (s DescribeSiteMonitorExecutionPackageRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSiteMonitorExecutionPackageRequest) GoString() string {
	return s.String()
}

func (s *DescribeSiteMonitorExecutionPackageRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeSiteMonitorExecutionPackageRequest) GetProbeIp() *string {
	return s.ProbeIp
}

func (s *DescribeSiteMonitorExecutionPackageRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeSiteMonitorExecutionPackageRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeSiteMonitorExecutionPackageRequest) GetTransactionId() *string {
	return s.TransactionId
}

func (s *DescribeSiteMonitorExecutionPackageRequest) SetEndTime(v int64) *DescribeSiteMonitorExecutionPackageRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeSiteMonitorExecutionPackageRequest) SetProbeIp(v string) *DescribeSiteMonitorExecutionPackageRequest {
	s.ProbeIp = &v
	return s
}

func (s *DescribeSiteMonitorExecutionPackageRequest) SetStartTime(v int64) *DescribeSiteMonitorExecutionPackageRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeSiteMonitorExecutionPackageRequest) SetTaskId(v string) *DescribeSiteMonitorExecutionPackageRequest {
	s.TaskId = &v
	return s
}

func (s *DescribeSiteMonitorExecutionPackageRequest) SetTransactionId(v string) *DescribeSiteMonitorExecutionPackageRequest {
	s.TransactionId = &v
	return s
}

func (s *DescribeSiteMonitorExecutionPackageRequest) Validate() error {
	return dara.Validate(s)
}
