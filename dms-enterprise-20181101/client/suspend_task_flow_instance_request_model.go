// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSuspendTaskFlowInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDagId(v int64) *SuspendTaskFlowInstanceRequest
	GetDagId() *int64
	SetDagInstanceId(v int64) *SuspendTaskFlowInstanceRequest
	GetDagInstanceId() *int64
	SetTid(v int64) *SuspendTaskFlowInstanceRequest
	GetTid() *int64
}

type SuspendTaskFlowInstanceRequest struct {
	// The task flow ID. You can obtain this parameter by calling the [ListTaskFlow](https://help.aliyun.com/document_detail/424565.html) or [ListLhTaskFlowAndScenario](https://help.aliyun.com/document_detail/426672.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7***
	DagId *int64 `json:"DagId,omitempty" xml:"DagId,omitempty"`
	// The ID of the task flow execution record. You can obtain this parameter by calling the [ListTaskFlowInstance](https://help.aliyun.com/document_detail/424689.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 47****
	DagInstanceId *int64 `json:"DagInstanceId,omitempty" xml:"DagInstanceId,omitempty"`
	// The tenant ID.
	//
	// > You can move the pointer over the profile picture in the upper-right corner and view the tenant ID. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s SuspendTaskFlowInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s SuspendTaskFlowInstanceRequest) GoString() string {
	return s.String()
}

func (s *SuspendTaskFlowInstanceRequest) GetDagId() *int64 {
	return s.DagId
}

func (s *SuspendTaskFlowInstanceRequest) GetDagInstanceId() *int64 {
	return s.DagInstanceId
}

func (s *SuspendTaskFlowInstanceRequest) GetTid() *int64 {
	return s.Tid
}

func (s *SuspendTaskFlowInstanceRequest) SetDagId(v int64) *SuspendTaskFlowInstanceRequest {
	s.DagId = &v
	return s
}

func (s *SuspendTaskFlowInstanceRequest) SetDagInstanceId(v int64) *SuspendTaskFlowInstanceRequest {
	s.DagInstanceId = &v
	return s
}

func (s *SuspendTaskFlowInstanceRequest) SetTid(v int64) *SuspendTaskFlowInstanceRequest {
	s.Tid = &v
	return s
}

func (s *SuspendTaskFlowInstanceRequest) Validate() error {
	return dara.Validate(s)
}
