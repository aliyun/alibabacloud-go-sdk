// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetQuotaWorkloadDiagnosisResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDiagnosis(v *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis) *GetQuotaWorkloadDiagnosisResponseBody
	GetDiagnosis() *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis
	SetRequestId(v string) *GetQuotaWorkloadDiagnosisResponseBody
	GetRequestId() *string
	SetSchedulingDiagnosis(v *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) *GetQuotaWorkloadDiagnosisResponseBody
	GetSchedulingDiagnosis() *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis
}

type GetQuotaWorkloadDiagnosisResponseBody struct {
	// The diagnostic information.
	Diagnosis *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis `json:"Diagnosis,omitempty" xml:"Diagnosis,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 18D5A1C6-14B8-545E-8408-0A7DDB4C6B5E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The scheduling diagnostic information.
	SchedulingDiagnosis *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis `json:"SchedulingDiagnosis,omitempty" xml:"SchedulingDiagnosis,omitempty" type:"Struct"`
}

func (s GetQuotaWorkloadDiagnosisResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaWorkloadDiagnosisResponseBody) GoString() string {
	return s.String()
}

func (s *GetQuotaWorkloadDiagnosisResponseBody) GetDiagnosis() *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis {
	return s.Diagnosis
}

func (s *GetQuotaWorkloadDiagnosisResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetQuotaWorkloadDiagnosisResponseBody) GetSchedulingDiagnosis() *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis {
	return s.SchedulingDiagnosis
}

func (s *GetQuotaWorkloadDiagnosisResponseBody) SetDiagnosis(v *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis) *GetQuotaWorkloadDiagnosisResponseBody {
	s.Diagnosis = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBody) SetRequestId(v string) *GetQuotaWorkloadDiagnosisResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBody) SetSchedulingDiagnosis(v *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) *GetQuotaWorkloadDiagnosisResponseBody {
	s.SchedulingDiagnosis = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBody) Validate() error {
	if s.Diagnosis != nil {
		if err := s.Diagnosis.Validate(); err != nil {
			return err
		}
	}
	if s.SchedulingDiagnosis != nil {
		if err := s.SchedulingDiagnosis.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetQuotaWorkloadDiagnosisResponseBodyDiagnosis struct {
	// The resource diagnostic information.
	ResourceDiagnosis   *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis   `json:"ResourceDiagnosis,omitempty" xml:"ResourceDiagnosis,omitempty" type:"Struct"`
	SchedulingDiagnosis *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis `json:"SchedulingDiagnosis,omitempty" xml:"SchedulingDiagnosis,omitempty" type:"Struct"`
	// The workload ID.
	//
	// example:
	//
	// dlc123434555
	WorkloadId *string `json:"WorkloadId,omitempty" xml:"WorkloadId,omitempty"`
}

func (s GetQuotaWorkloadDiagnosisResponseBodyDiagnosis) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaWorkloadDiagnosisResponseBodyDiagnosis) GoString() string {
	return s.String()
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis) GetResourceDiagnosis() *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis {
	return s.ResourceDiagnosis
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis) GetSchedulingDiagnosis() *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis {
	return s.SchedulingDiagnosis
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis) GetWorkloadId() *string {
	return s.WorkloadId
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis) SetResourceDiagnosis(v *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis) *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis {
	s.ResourceDiagnosis = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis) SetSchedulingDiagnosis(v *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis {
	s.SchedulingDiagnosis = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis) SetWorkloadId(v string) *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis {
	s.WorkloadId = &v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosis) Validate() error {
	if s.ResourceDiagnosis != nil {
		if err := s.ResourceDiagnosis.Validate(); err != nil {
			return err
		}
	}
	if s.SchedulingDiagnosis != nil {
		if err := s.SchedulingDiagnosis.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis struct {
	AncestorQuotaLimit *ResourceDiagnosisDetail `json:"AncestorQuotaLimit,omitempty" xml:"AncestorQuotaLimit,omitempty"`
	QueueStrategyLimit *ResourceDiagnosisDetail `json:"QueueStrategyLimit,omitempty" xml:"QueueStrategyLimit,omitempty"`
	SelfQuotaLimit     *ResourceDiagnosisDetail `json:"SelfQuotaLimit,omitempty" xml:"SelfQuotaLimit,omitempty"`
	UserLimit          *ResourceDiagnosisDetail `json:"UserLimit,omitempty" xml:"UserLimit,omitempty"`
}

func (s GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis) GoString() string {
	return s.String()
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis) GetAncestorQuotaLimit() *ResourceDiagnosisDetail {
	return s.AncestorQuotaLimit
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis) GetQueueStrategyLimit() *ResourceDiagnosisDetail {
	return s.QueueStrategyLimit
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis) GetSelfQuotaLimit() *ResourceDiagnosisDetail {
	return s.SelfQuotaLimit
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis) GetUserLimit() *ResourceDiagnosisDetail {
	return s.UserLimit
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis) SetAncestorQuotaLimit(v *ResourceDiagnosisDetail) *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis {
	s.AncestorQuotaLimit = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis) SetQueueStrategyLimit(v *ResourceDiagnosisDetail) *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis {
	s.QueueStrategyLimit = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis) SetSelfQuotaLimit(v *ResourceDiagnosisDetail) *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis {
	s.SelfQuotaLimit = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis) SetUserLimit(v *ResourceDiagnosisDetail) *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis {
	s.UserLimit = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisResourceDiagnosis) Validate() error {
	if s.AncestorQuotaLimit != nil {
		if err := s.AncestorQuotaLimit.Validate(); err != nil {
			return err
		}
	}
	if s.QueueStrategyLimit != nil {
		if err := s.QueueStrategyLimit.Validate(); err != nil {
			return err
		}
	}
	if s.SelfQuotaLimit != nil {
		if err := s.SelfQuotaLimit.Validate(); err != nil {
			return err
		}
	}
	if s.UserLimit != nil {
		if err := s.UserLimit.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis struct {
	AvailableNodeNames []*string `json:"AvailableNodeNames,omitempty" xml:"AvailableNodeNames,omitempty" type:"Repeated"`
	// example:
	//
	// 1
	SchedulableNum *int32 `json:"SchedulableNum,omitempty" xml:"SchedulableNum,omitempty"`
	// example:
	//
	// 5
	TaskNum            *int32                     `json:"TaskNum,omitempty" xml:"TaskNum,omitempty"`
	TotalNodes         []*NodeSnapshot            `json:"TotalNodes,omitempty" xml:"TotalNodes,omitempty" type:"Repeated"`
	UnschedulableNodes []*UnschedulableNodeDetail `json:"UnschedulableNodes,omitempty" xml:"UnschedulableNodes,omitempty" type:"Repeated"`
}

func (s GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) GoString() string {
	return s.String()
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) GetAvailableNodeNames() []*string {
	return s.AvailableNodeNames
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) GetSchedulableNum() *int32 {
	return s.SchedulableNum
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) GetTaskNum() *int32 {
	return s.TaskNum
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) GetTotalNodes() []*NodeSnapshot {
	return s.TotalNodes
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) GetUnschedulableNodes() []*UnschedulableNodeDetail {
	return s.UnschedulableNodes
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) SetAvailableNodeNames(v []*string) *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis {
	s.AvailableNodeNames = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) SetSchedulableNum(v int32) *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis {
	s.SchedulableNum = &v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) SetTaskNum(v int32) *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis {
	s.TaskNum = &v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) SetTotalNodes(v []*NodeSnapshot) *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis {
	s.TotalNodes = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) SetUnschedulableNodes(v []*UnschedulableNodeDetail) *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis {
	s.UnschedulableNodes = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodyDiagnosisSchedulingDiagnosis) Validate() error {
	if s.TotalNodes != nil {
		for _, item := range s.TotalNodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.UnschedulableNodes != nil {
		for _, item := range s.UnschedulableNodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis struct {
	// The names of available nodes.
	AvailableNodeNames []*string `json:"AvailableNodeNames,omitempty" xml:"AvailableNodeNames,omitempty" type:"Repeated"`
	// The number of schedulable instances.
	//
	// example:
	//
	// 1
	SchedulableNum *int32 `json:"SchedulableNum,omitempty" xml:"SchedulableNum,omitempty"`
	// The number of instances.
	//
	// example:
	//
	// 2
	TaskNum *int32 `json:"TaskNum,omitempty" xml:"TaskNum,omitempty"`
	// The information about all nodes.
	TotalNodes []*NodeSnapshot `json:"TotalNodes,omitempty" xml:"TotalNodes,omitempty" type:"Repeated"`
	// The information about unschedulable nodes.
	UnschedulableNodes []*UnschedulableNodeDetail `json:"UnschedulableNodes,omitempty" xml:"UnschedulableNodes,omitempty" type:"Repeated"`
}

func (s GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) GoString() string {
	return s.String()
}

func (s *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) GetAvailableNodeNames() []*string {
	return s.AvailableNodeNames
}

func (s *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) GetSchedulableNum() *int32 {
	return s.SchedulableNum
}

func (s *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) GetTaskNum() *int32 {
	return s.TaskNum
}

func (s *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) GetTotalNodes() []*NodeSnapshot {
	return s.TotalNodes
}

func (s *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) GetUnschedulableNodes() []*UnschedulableNodeDetail {
	return s.UnschedulableNodes
}

func (s *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) SetAvailableNodeNames(v []*string) *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis {
	s.AvailableNodeNames = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) SetSchedulableNum(v int32) *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis {
	s.SchedulableNum = &v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) SetTaskNum(v int32) *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis {
	s.TaskNum = &v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) SetTotalNodes(v []*NodeSnapshot) *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis {
	s.TotalNodes = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) SetUnschedulableNodes(v []*UnschedulableNodeDetail) *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis {
	s.UnschedulableNodes = v
	return s
}

func (s *GetQuotaWorkloadDiagnosisResponseBodySchedulingDiagnosis) Validate() error {
	if s.TotalNodes != nil {
		for _, item := range s.TotalNodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.UnschedulableNodes != nil {
		for _, item := range s.UnschedulableNodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
