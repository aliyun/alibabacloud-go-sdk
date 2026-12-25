// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTaskFlowTimeVariablesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDagId(v int64) *ListTaskFlowTimeVariablesRequest
	GetDagId() *int64
	SetTid(v int64) *ListTaskFlowTimeVariablesRequest
	GetTid() *int64
}

type ListTaskFlowTimeVariablesRequest struct {
	// The task flow ID. You can call the [ListTaskFlow](https://help.aliyun.com/document_detail/424565.html) or [ListLhTaskFlowAndScenario](https://help.aliyun.com/document_detail/426672.html) operation to get this ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 11****
	DagId *int64 `json:"DagId,omitempty" xml:"DagId,omitempty"`
	// The tenant ID.
	//
	// > To view your tenant ID, hover over your profile picture in the upper-right corner of the Data Management (DMS) console. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s ListTaskFlowTimeVariablesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTaskFlowTimeVariablesRequest) GoString() string {
	return s.String()
}

func (s *ListTaskFlowTimeVariablesRequest) GetDagId() *int64 {
	return s.DagId
}

func (s *ListTaskFlowTimeVariablesRequest) GetTid() *int64 {
	return s.Tid
}

func (s *ListTaskFlowTimeVariablesRequest) SetDagId(v int64) *ListTaskFlowTimeVariablesRequest {
	s.DagId = &v
	return s
}

func (s *ListTaskFlowTimeVariablesRequest) SetTid(v int64) *ListTaskFlowTimeVariablesRequest {
	s.Tid = &v
	return s
}

func (s *ListTaskFlowTimeVariablesRequest) Validate() error {
	return dara.Validate(s)
}
