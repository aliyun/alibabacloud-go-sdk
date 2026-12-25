// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMakeTaskFlowInstanceSuccessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDagId(v int64) *MakeTaskFlowInstanceSuccessRequest
	GetDagId() *int64
	SetDagInstanceId(v int64) *MakeTaskFlowInstanceSuccessRequest
	GetDagInstanceId() *int64
	SetTid(v int64) *MakeTaskFlowInstanceSuccessRequest
	GetTid() *int64
}

type MakeTaskFlowInstanceSuccessRequest struct {
	// The task flow ID. You can call the [ListTaskFlow](https://help.aliyun.com/document_detail/424565.html) or [ListLhTaskFlowAndScenario](https://help.aliyun.com/document_detail/426672.html) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7***
	DagId *int64 `json:"DagId,omitempty" xml:"DagId,omitempty"`
	// The task flow run record ID. You can call the [ListTaskFlowInstance](https://help.aliyun.com/document_detail/424689.html) operation to obtain this parameter.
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

func (s MakeTaskFlowInstanceSuccessRequest) String() string {
	return dara.Prettify(s)
}

func (s MakeTaskFlowInstanceSuccessRequest) GoString() string {
	return s.String()
}

func (s *MakeTaskFlowInstanceSuccessRequest) GetDagId() *int64 {
	return s.DagId
}

func (s *MakeTaskFlowInstanceSuccessRequest) GetDagInstanceId() *int64 {
	return s.DagInstanceId
}

func (s *MakeTaskFlowInstanceSuccessRequest) GetTid() *int64 {
	return s.Tid
}

func (s *MakeTaskFlowInstanceSuccessRequest) SetDagId(v int64) *MakeTaskFlowInstanceSuccessRequest {
	s.DagId = &v
	return s
}

func (s *MakeTaskFlowInstanceSuccessRequest) SetDagInstanceId(v int64) *MakeTaskFlowInstanceSuccessRequest {
	s.DagInstanceId = &v
	return s
}

func (s *MakeTaskFlowInstanceSuccessRequest) SetTid(v int64) *MakeTaskFlowInstanceSuccessRequest {
	s.Tid = &v
	return s
}

func (s *MakeTaskFlowInstanceSuccessRequest) Validate() error {
	return dara.Validate(s)
}
