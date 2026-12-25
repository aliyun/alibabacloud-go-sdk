// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTaskFlowCooperatorsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCooperatorIds(v []*string) *UpdateTaskFlowCooperatorsRequest
	GetCooperatorIds() []*string
	SetDagId(v int64) *UpdateTaskFlowCooperatorsRequest
	GetDagId() *int64
	SetTid(v int64) *UpdateTaskFlowCooperatorsRequest
	GetTid() *int64
}

type UpdateTaskFlowCooperatorsRequest struct {
	// The list of user IDs of the collaborators to update.
	CooperatorIds []*string `json:"CooperatorIds,omitempty" xml:"CooperatorIds,omitempty" type:"Repeated"`
	// The task flow ID. You can obtain this parameter by calling the [ListTaskFlow](https://help.aliyun.com/document_detail/424565.html) or [ListLhTaskFlowAndScenario](https://help.aliyun.com/document_detail/426672.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 11****
	DagId *int64 `json:"DagId,omitempty" xml:"DagId,omitempty"`
	// The tenant ID.
	//
	// > You can view the tenant ID by hovering over the profile icon in the upper-right corner of the console. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s UpdateTaskFlowCooperatorsRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTaskFlowCooperatorsRequest) GoString() string {
	return s.String()
}

func (s *UpdateTaskFlowCooperatorsRequest) GetCooperatorIds() []*string {
	return s.CooperatorIds
}

func (s *UpdateTaskFlowCooperatorsRequest) GetDagId() *int64 {
	return s.DagId
}

func (s *UpdateTaskFlowCooperatorsRequest) GetTid() *int64 {
	return s.Tid
}

func (s *UpdateTaskFlowCooperatorsRequest) SetCooperatorIds(v []*string) *UpdateTaskFlowCooperatorsRequest {
	s.CooperatorIds = v
	return s
}

func (s *UpdateTaskFlowCooperatorsRequest) SetDagId(v int64) *UpdateTaskFlowCooperatorsRequest {
	s.DagId = &v
	return s
}

func (s *UpdateTaskFlowCooperatorsRequest) SetTid(v int64) *UpdateTaskFlowCooperatorsRequest {
	s.Tid = &v
	return s
}

func (s *UpdateTaskFlowCooperatorsRequest) Validate() error {
	return dara.Validate(s)
}
