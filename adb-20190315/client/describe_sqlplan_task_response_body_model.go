// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSQLPlanTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeSQLPlanTaskResponseBody
	GetRequestId() *string
	SetTaskList(v []*DescribeSQLPlanTaskResponseBodyTaskList) *DescribeSQLPlanTaskResponseBody
	GetTaskList() []*DescribeSQLPlanTaskResponseBodyTaskList
}

type DescribeSQLPlanTaskResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// 1AD222E9-E606-4A42-BF6D-8A4442913CEF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of tasks.
	TaskList []*DescribeSQLPlanTaskResponseBodyTaskList `json:"TaskList,omitempty" xml:"TaskList,omitempty" type:"Repeated"`
}

func (s DescribeSQLPlanTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLPlanTaskResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSQLPlanTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSQLPlanTaskResponseBody) GetTaskList() []*DescribeSQLPlanTaskResponseBodyTaskList {
	return s.TaskList
}

func (s *DescribeSQLPlanTaskResponseBody) SetRequestId(v string) *DescribeSQLPlanTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSQLPlanTaskResponseBody) SetTaskList(v []*DescribeSQLPlanTaskResponseBodyTaskList) *DescribeSQLPlanTaskResponseBody {
	s.TaskList = v
	return s
}

func (s *DescribeSQLPlanTaskResponseBody) Validate() error {
	if s.TaskList != nil {
		for _, item := range s.TaskList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSQLPlanTaskResponseBodyTaskList struct {
	// The time elapsed from the creation to the completion of the task. Unit: milliseconds.
	//
	// example:
	//
	// 10
	ElapsedTime *int64 `json:"ElapsedTime,omitempty" xml:"ElapsedTime,omitempty"`
	// The number of input data rows for the task.
	//
	// example:
	//
	// 105
	InputRows *int64 `json:"InputRows,omitempty" xml:"InputRows,omitempty"`
	// The amount of input data for the task. Unit: bytes.
	//
	// example:
	//
	// 3763
	InputSize *int64 `json:"InputSize,omitempty" xml:"InputSize,omitempty"`
	// The total time consumed by operators of the task on a specific node. This is an accumulated value across multiple threads and can be used to determine whether long-tail computing exists. Unit: milliseconds.
	//
	// example:
	//
	// 3
	OperatorCost *int64 `json:"OperatorCost,omitempty" xml:"OperatorCost,omitempty"`
	// The number of output data rows for the task.
	//
	// example:
	//
	// 105
	OutputRows *int64 `json:"OutputRows,omitempty" xml:"OutputRows,omitempty"`
	// The amount of output data for the task. Unit: bytes.
	//
	// example:
	//
	// 945
	OutputSize *int64 `json:"OutputSize,omitempty" xml:"OutputSize,omitempty"`
	// The peak memory usage of the task on a specific node. Unit: bytes.
	//
	// example:
	//
	// 898576
	PeakMemory *int64 `json:"PeakMemory,omitempty" xml:"PeakMemory,omitempty"`
	// The time consumed to scan data for tasks with data sources. Unit: milliseconds.
	//
	// example:
	//
	// 0
	ScanCost *int64 `json:"ScanCost,omitempty" xml:"ScanCost,omitempty"`
	// The number of scanned data rows for tasks with data sources.
	//
	// example:
	//
	// 0
	ScanRows *int64 `json:"ScanRows,omitempty" xml:"ScanRows,omitempty"`
	// The amount of scanned data for tasks with data sources. Unit: bytes.
	//
	// example:
	//
	// 0
	ScanSize *int64 `json:"ScanSize,omitempty" xml:"ScanSize,omitempty"`
	// The final execution state of the task. Valid values:
	//
	// - FINISHED: The task is completed.
	//
	// - CANCELED: The task is canceled.
	//
	// - ABORTED: The task is aborted.
	//
	// - FAILED: The task failed.
	//
	// example:
	//
	// FINISHED
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The ID of the task.
	//
	// example:
	//
	// 198877623
	TaskId *int32 `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DescribeSQLPlanTaskResponseBodyTaskList) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLPlanTaskResponseBodyTaskList) GoString() string {
	return s.String()
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) GetElapsedTime() *int64 {
	return s.ElapsedTime
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) GetInputRows() *int64 {
	return s.InputRows
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) GetInputSize() *int64 {
	return s.InputSize
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) GetOperatorCost() *int64 {
	return s.OperatorCost
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) GetOutputRows() *int64 {
	return s.OutputRows
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) GetOutputSize() *int64 {
	return s.OutputSize
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) GetPeakMemory() *int64 {
	return s.PeakMemory
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) GetScanCost() *int64 {
	return s.ScanCost
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) GetScanRows() *int64 {
	return s.ScanRows
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) GetScanSize() *int64 {
	return s.ScanSize
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) GetState() *string {
	return s.State
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) GetTaskId() *int32 {
	return s.TaskId
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) SetElapsedTime(v int64) *DescribeSQLPlanTaskResponseBodyTaskList {
	s.ElapsedTime = &v
	return s
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) SetInputRows(v int64) *DescribeSQLPlanTaskResponseBodyTaskList {
	s.InputRows = &v
	return s
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) SetInputSize(v int64) *DescribeSQLPlanTaskResponseBodyTaskList {
	s.InputSize = &v
	return s
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) SetOperatorCost(v int64) *DescribeSQLPlanTaskResponseBodyTaskList {
	s.OperatorCost = &v
	return s
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) SetOutputRows(v int64) *DescribeSQLPlanTaskResponseBodyTaskList {
	s.OutputRows = &v
	return s
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) SetOutputSize(v int64) *DescribeSQLPlanTaskResponseBodyTaskList {
	s.OutputSize = &v
	return s
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) SetPeakMemory(v int64) *DescribeSQLPlanTaskResponseBodyTaskList {
	s.PeakMemory = &v
	return s
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) SetScanCost(v int64) *DescribeSQLPlanTaskResponseBodyTaskList {
	s.ScanCost = &v
	return s
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) SetScanRows(v int64) *DescribeSQLPlanTaskResponseBodyTaskList {
	s.ScanRows = &v
	return s
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) SetScanSize(v int64) *DescribeSQLPlanTaskResponseBodyTaskList {
	s.ScanSize = &v
	return s
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) SetState(v string) *DescribeSQLPlanTaskResponseBodyTaskList {
	s.State = &v
	return s
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) SetTaskId(v int32) *DescribeSQLPlanTaskResponseBodyTaskList {
	s.TaskId = &v
	return s
}

func (s *DescribeSQLPlanTaskResponseBodyTaskList) Validate() error {
	return dara.Validate(s)
}
