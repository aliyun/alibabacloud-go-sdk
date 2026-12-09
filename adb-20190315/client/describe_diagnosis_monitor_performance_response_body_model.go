// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDiagnosisMonitorPerformanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPerformances(v []*DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) *DescribeDiagnosisMonitorPerformanceResponseBody
	GetPerformances() []*DescribeDiagnosisMonitorPerformanceResponseBodyPerformances
	SetPerformancesThreshold(v int32) *DescribeDiagnosisMonitorPerformanceResponseBody
	GetPerformancesThreshold() *int32
	SetPerformancesTruncated(v bool) *DescribeDiagnosisMonitorPerformanceResponseBody
	GetPerformancesTruncated() *bool
	SetRequestId(v string) *DescribeDiagnosisMonitorPerformanceResponseBody
	GetRequestId() *string
}

type DescribeDiagnosisMonitorPerformanceResponseBody struct {
	// The data list used to draw the Gantt chart.
	Performances []*DescribeDiagnosisMonitorPerformanceResponseBodyPerformances `json:"Performances,omitempty" xml:"Performances,omitempty" type:"Repeated"`
	// The threshold for the number of queries used to draw a Gantt chart. Default value: 10000.
	//
	// > Even if the actual number of queries exceeds 10,000, only 10,000 queries are used to draw the Gantt chart.
	//
	// example:
	//
	// 10000
	PerformancesThreshold *int32 `json:"PerformancesThreshold,omitempty" xml:"PerformancesThreshold,omitempty"`
	// Indicates whether the returned queries include all queries. Valid values:
	//
	// - true: The returned queries include all queries.
	//
	// - false: The number of returned queries is limited by the backend, which means the returned queries do not include all queries.
	//
	// example:
	//
	// false
	PerformancesTruncated *bool `json:"PerformancesTruncated,omitempty" xml:"PerformancesTruncated,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0F1AC5FD-16E9-5399-B81F-5AC434B1D9F8
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeDiagnosisMonitorPerformanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDiagnosisMonitorPerformanceResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBody) GetPerformances() []*DescribeDiagnosisMonitorPerformanceResponseBodyPerformances {
	return s.Performances
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBody) GetPerformancesThreshold() *int32 {
	return s.PerformancesThreshold
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBody) GetPerformancesTruncated() *bool {
	return s.PerformancesTruncated
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBody) SetPerformances(v []*DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) *DescribeDiagnosisMonitorPerformanceResponseBody {
	s.Performances = v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBody) SetPerformancesThreshold(v int32) *DescribeDiagnosisMonitorPerformanceResponseBody {
	s.PerformancesThreshold = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBody) SetPerformancesTruncated(v bool) *DescribeDiagnosisMonitorPerformanceResponseBody {
	s.PerformancesTruncated = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBody) SetRequestId(v string) *DescribeDiagnosisMonitorPerformanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBody) Validate() error {
	if s.Performances != nil {
		for _, item := range s.Performances {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDiagnosisMonitorPerformanceResponseBodyPerformances struct {
	// The total execution duration of the query. Unit: milliseconds.
	//
	// > This metric is the sum of QueuedTime, TotalPlanningTime, and ExecutionTime.
	//
	// example:
	//
	// 252
	Cost *int64 `json:"Cost,omitempty" xml:"Cost,omitempty"`
	// The peak memory usage of the query. Unit: bytes.
	//
	// example:
	//
	// 123
	PeakMemory *int64 `json:"PeakMemory,omitempty" xml:"PeakMemory,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 202210311015270330101470300315153****
	ProcessId *string `json:"ProcessId,omitempty" xml:"ProcessId,omitempty"`
	// The IP address of the AnalyticDB for MySQL frontend node that executes the SQL statement.
	//
	// example:
	//
	// 192.168.XX.XX
	RcHost *string `json:"RcHost,omitempty" xml:"RcHost,omitempty"`
	// The number of scanned rows.
	//
	// example:
	//
	// 2345
	ScanRows *int64 `json:"ScanRows,omitempty" xml:"ScanRows,omitempty"`
	// The amount of scanned data. Unit: bytes.
	//
	// example:
	//
	// 123
	ScanSize *int64 `json:"ScanSize,omitempty" xml:"ScanSize,omitempty"`
	// The execution start time of the SQL statement. The time is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1669011260000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The status of the SQL statement. Valid values:
	//
	// - **running**: The SQL statement is running.
	//
	// - **finished**: The SQL statement is completed.
	//
	// - **failed**: The SQL statement failed.
	//
	// example:
	//
	// running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The username used to submit the query.
	//
	// example:
	//
	// rpt
	UserName *string `json:"UserName,omitempty" xml:"UserName,omitempty"`
}

func (s DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) String() string {
	return dara.Prettify(s)
}

func (s DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) GoString() string {
	return s.String()
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) GetCost() *int64 {
	return s.Cost
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) GetPeakMemory() *int64 {
	return s.PeakMemory
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) GetProcessId() *string {
	return s.ProcessId
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) GetRcHost() *string {
	return s.RcHost
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) GetScanRows() *int64 {
	return s.ScanRows
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) GetScanSize() *int64 {
	return s.ScanSize
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) GetStatus() *string {
	return s.Status
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) GetUserName() *string {
	return s.UserName
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) SetCost(v int64) *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances {
	s.Cost = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) SetPeakMemory(v int64) *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances {
	s.PeakMemory = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) SetProcessId(v string) *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances {
	s.ProcessId = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) SetRcHost(v string) *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances {
	s.RcHost = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) SetScanRows(v int64) *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances {
	s.ScanRows = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) SetScanSize(v int64) *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances {
	s.ScanSize = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) SetStartTime(v int64) *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances {
	s.StartTime = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) SetStatus(v string) *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances {
	s.Status = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) SetUserName(v string) *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances {
	s.UserName = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceResponseBodyPerformances) Validate() error {
	return dara.Validate(s)
}
