// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDBClusterHealthStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCS(v *DescribeDBClusterHealthStatusResponseBodyCS) *DescribeDBClusterHealthStatusResponseBody
	GetCS() *DescribeDBClusterHealthStatusResponseBodyCS
	SetExecutor(v *DescribeDBClusterHealthStatusResponseBodyExecutor) *DescribeDBClusterHealthStatusResponseBody
	GetExecutor() *DescribeDBClusterHealthStatusResponseBodyExecutor
	SetInstanceStatus(v string) *DescribeDBClusterHealthStatusResponseBody
	GetInstanceStatus() *string
	SetRequestId(v string) *DescribeDBClusterHealthStatusResponseBody
	GetRequestId() *string
	SetWorker(v *DescribeDBClusterHealthStatusResponseBodyWorker) *DescribeDBClusterHealthStatusResponseBody
	GetWorker() *DescribeDBClusterHealthStatusResponseBodyWorker
}

type DescribeDBClusterHealthStatusResponseBody struct {
	// The list of instance access node statuses.
	CS *DescribeDBClusterHealthStatusResponseBodyCS `json:"CS,omitempty" xml:"CS,omitempty" type:"Struct"`
	// The list of compute node group health statuses.
	Executor *DescribeDBClusterHealthStatusResponseBodyExecutor `json:"Executor,omitempty" xml:"Executor,omitempty" type:"Struct"`
	// The health status of the cluster. Valid values:
	//
	// - **RISK**: at risk
	//
	// - **NORMAL**: healthy
	//
	// - **UNAVAILABLE**: unavailable
	//
	// >If the instance access node status, compute node group health status, and storage node group health status are all **healthy*	- and the instance health check succeeds, the cluster health status is **healthy**. If any of the three statuses is **at risk**, the cluster health status is **at risk**. If any of the three statuses is **unavailable**, the cluster health status is **unavailable**.
	//
	// example:
	//
	// NORMAL
	InstanceStatus *string `json:"InstanceStatus,omitempty" xml:"InstanceStatus,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1AD222E9-E606-4A42-BF6D-8A4442913CEA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of storage node group health statuses.
	Worker *DescribeDBClusterHealthStatusResponseBodyWorker `json:"Worker,omitempty" xml:"Worker,omitempty" type:"Struct"`
}

func (s DescribeDBClusterHealthStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDBClusterHealthStatusResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDBClusterHealthStatusResponseBody) GetCS() *DescribeDBClusterHealthStatusResponseBodyCS {
	return s.CS
}

func (s *DescribeDBClusterHealthStatusResponseBody) GetExecutor() *DescribeDBClusterHealthStatusResponseBodyExecutor {
	return s.Executor
}

func (s *DescribeDBClusterHealthStatusResponseBody) GetInstanceStatus() *string {
	return s.InstanceStatus
}

func (s *DescribeDBClusterHealthStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDBClusterHealthStatusResponseBody) GetWorker() *DescribeDBClusterHealthStatusResponseBodyWorker {
	return s.Worker
}

func (s *DescribeDBClusterHealthStatusResponseBody) SetCS(v *DescribeDBClusterHealthStatusResponseBodyCS) *DescribeDBClusterHealthStatusResponseBody {
	s.CS = v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBody) SetExecutor(v *DescribeDBClusterHealthStatusResponseBodyExecutor) *DescribeDBClusterHealthStatusResponseBody {
	s.Executor = v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBody) SetInstanceStatus(v string) *DescribeDBClusterHealthStatusResponseBody {
	s.InstanceStatus = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBody) SetRequestId(v string) *DescribeDBClusterHealthStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBody) SetWorker(v *DescribeDBClusterHealthStatusResponseBodyWorker) *DescribeDBClusterHealthStatusResponseBody {
	s.Worker = v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBody) Validate() error {
	if s.CS != nil {
		if err := s.CS.Validate(); err != nil {
			return err
		}
	}
	if s.Executor != nil {
		if err := s.Executor.Validate(); err != nil {
			return err
		}
	}
	if s.Worker != nil {
		if err := s.Worker.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeDBClusterHealthStatusResponseBodyCS struct {
	// The number of healthy nodes.
	//
	// example:
	//
	// 2
	ActiveCount *int64 `json:"ActiveCount,omitempty" xml:"ActiveCount,omitempty"`
	// The total number of access nodes.
	//
	// example:
	//
	// 2
	ExpectedCount *int64 `json:"ExpectedCount,omitempty" xml:"ExpectedCount,omitempty"`
	// The number of at-risk nodes.
	//
	// example:
	//
	// 0
	RiskCount *int64 `json:"RiskCount,omitempty" xml:"RiskCount,omitempty"`
	// The status of the instance access node. Valid values:
	//
	// - **RISK**: at risk
	//
	// - **NORMAL**: healthy
	//
	// - **UNAVAILABLE**: unavailable
	//
	// example:
	//
	// NORMAL
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The number of unavailable nodes.
	//
	// example:
	//
	// 0
	UnavailableCount *int64 `json:"UnavailableCount,omitempty" xml:"UnavailableCount,omitempty"`
}

func (s DescribeDBClusterHealthStatusResponseBodyCS) String() string {
	return dara.Prettify(s)
}

func (s DescribeDBClusterHealthStatusResponseBodyCS) GoString() string {
	return s.String()
}

func (s *DescribeDBClusterHealthStatusResponseBodyCS) GetActiveCount() *int64 {
	return s.ActiveCount
}

func (s *DescribeDBClusterHealthStatusResponseBodyCS) GetExpectedCount() *int64 {
	return s.ExpectedCount
}

func (s *DescribeDBClusterHealthStatusResponseBodyCS) GetRiskCount() *int64 {
	return s.RiskCount
}

func (s *DescribeDBClusterHealthStatusResponseBodyCS) GetStatus() *string {
	return s.Status
}

func (s *DescribeDBClusterHealthStatusResponseBodyCS) GetUnavailableCount() *int64 {
	return s.UnavailableCount
}

func (s *DescribeDBClusterHealthStatusResponseBodyCS) SetActiveCount(v int64) *DescribeDBClusterHealthStatusResponseBodyCS {
	s.ActiveCount = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyCS) SetExpectedCount(v int64) *DescribeDBClusterHealthStatusResponseBodyCS {
	s.ExpectedCount = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyCS) SetRiskCount(v int64) *DescribeDBClusterHealthStatusResponseBodyCS {
	s.RiskCount = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyCS) SetStatus(v string) *DescribeDBClusterHealthStatusResponseBodyCS {
	s.Status = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyCS) SetUnavailableCount(v int64) *DescribeDBClusterHealthStatusResponseBodyCS {
	s.UnavailableCount = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyCS) Validate() error {
	return dara.Validate(s)
}

type DescribeDBClusterHealthStatusResponseBodyExecutor struct {
	// The number of healthy compute node groups.
	//
	// example:
	//
	// 2
	ActiveCount *int64 `json:"ActiveCount,omitempty" xml:"ActiveCount,omitempty"`
	// The total number of compute node groups.
	//
	// example:
	//
	// 2
	ExpectedCount *int64 `json:"ExpectedCount,omitempty" xml:"ExpectedCount,omitempty"`
	// The number of at-risk compute node groups.
	//
	// example:
	//
	// 0
	RiskCount *int64 `json:"RiskCount,omitempty" xml:"RiskCount,omitempty"`
	// The health status of the compute node group. Valid values:
	//
	// - **RISK**: at risk
	//
	// - **NORMAL**: healthy
	//
	// - **UNAVAILABLE**: unavailable
	//
	// example:
	//
	// NORMAL
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The number of unavailable compute node groups.
	//
	// example:
	//
	// 0
	UnavailableCount *int64 `json:"UnavailableCount,omitempty" xml:"UnavailableCount,omitempty"`
}

func (s DescribeDBClusterHealthStatusResponseBodyExecutor) String() string {
	return dara.Prettify(s)
}

func (s DescribeDBClusterHealthStatusResponseBodyExecutor) GoString() string {
	return s.String()
}

func (s *DescribeDBClusterHealthStatusResponseBodyExecutor) GetActiveCount() *int64 {
	return s.ActiveCount
}

func (s *DescribeDBClusterHealthStatusResponseBodyExecutor) GetExpectedCount() *int64 {
	return s.ExpectedCount
}

func (s *DescribeDBClusterHealthStatusResponseBodyExecutor) GetRiskCount() *int64 {
	return s.RiskCount
}

func (s *DescribeDBClusterHealthStatusResponseBodyExecutor) GetStatus() *string {
	return s.Status
}

func (s *DescribeDBClusterHealthStatusResponseBodyExecutor) GetUnavailableCount() *int64 {
	return s.UnavailableCount
}

func (s *DescribeDBClusterHealthStatusResponseBodyExecutor) SetActiveCount(v int64) *DescribeDBClusterHealthStatusResponseBodyExecutor {
	s.ActiveCount = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyExecutor) SetExpectedCount(v int64) *DescribeDBClusterHealthStatusResponseBodyExecutor {
	s.ExpectedCount = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyExecutor) SetRiskCount(v int64) *DescribeDBClusterHealthStatusResponseBodyExecutor {
	s.RiskCount = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyExecutor) SetStatus(v string) *DescribeDBClusterHealthStatusResponseBodyExecutor {
	s.Status = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyExecutor) SetUnavailableCount(v int64) *DescribeDBClusterHealthStatusResponseBodyExecutor {
	s.UnavailableCount = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyExecutor) Validate() error {
	return dara.Validate(s)
}

type DescribeDBClusterHealthStatusResponseBodyWorker struct {
	// The number of healthy storage node groups.
	//
	// example:
	//
	// 2
	ActiveCount *int64 `json:"ActiveCount,omitempty" xml:"ActiveCount,omitempty"`
	// The total number of storage node groups.
	//
	// example:
	//
	// 2
	ExpectedCount *int64 `json:"ExpectedCount,omitempty" xml:"ExpectedCount,omitempty"`
	// The number of at-risk storage node groups.
	//
	// example:
	//
	// 0
	RiskCount *int64 `json:"RiskCount,omitempty" xml:"RiskCount,omitempty"`
	// The health status of the storage node group. Valid values:
	//
	// - **RISK**: at risk
	//
	// - **NORMAL**: healthy
	//
	// - **UNAVAILABLE**: unavailable
	//
	// example:
	//
	// NORMAL
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The number of unavailable storage node groups.
	//
	// example:
	//
	// 0
	UnavailableCount *int64 `json:"UnavailableCount,omitempty" xml:"UnavailableCount,omitempty"`
}

func (s DescribeDBClusterHealthStatusResponseBodyWorker) String() string {
	return dara.Prettify(s)
}

func (s DescribeDBClusterHealthStatusResponseBodyWorker) GoString() string {
	return s.String()
}

func (s *DescribeDBClusterHealthStatusResponseBodyWorker) GetActiveCount() *int64 {
	return s.ActiveCount
}

func (s *DescribeDBClusterHealthStatusResponseBodyWorker) GetExpectedCount() *int64 {
	return s.ExpectedCount
}

func (s *DescribeDBClusterHealthStatusResponseBodyWorker) GetRiskCount() *int64 {
	return s.RiskCount
}

func (s *DescribeDBClusterHealthStatusResponseBodyWorker) GetStatus() *string {
	return s.Status
}

func (s *DescribeDBClusterHealthStatusResponseBodyWorker) GetUnavailableCount() *int64 {
	return s.UnavailableCount
}

func (s *DescribeDBClusterHealthStatusResponseBodyWorker) SetActiveCount(v int64) *DescribeDBClusterHealthStatusResponseBodyWorker {
	s.ActiveCount = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyWorker) SetExpectedCount(v int64) *DescribeDBClusterHealthStatusResponseBodyWorker {
	s.ExpectedCount = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyWorker) SetRiskCount(v int64) *DescribeDBClusterHealthStatusResponseBodyWorker {
	s.RiskCount = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyWorker) SetStatus(v string) *DescribeDBClusterHealthStatusResponseBodyWorker {
	s.Status = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyWorker) SetUnavailableCount(v int64) *DescribeDBClusterHealthStatusResponseBodyWorker {
	s.UnavailableCount = &v
	return s
}

func (s *DescribeDBClusterHealthStatusResponseBodyWorker) Validate() error {
	return dara.Validate(s)
}
