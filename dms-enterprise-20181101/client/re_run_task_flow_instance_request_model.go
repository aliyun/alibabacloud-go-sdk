// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReRunTaskFlowInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDagId(v int64) *ReRunTaskFlowInstanceRequest
	GetDagId() *int64
	SetDagInstanceId(v int64) *ReRunTaskFlowInstanceRequest
	GetDagInstanceId() *int64
	SetDagVersion(v string) *ReRunTaskFlowInstanceRequest
	GetDagVersion() *string
	SetTid(v int64) *ReRunTaskFlowInstanceRequest
	GetTid() *int64
}

type ReRunTaskFlowInstanceRequest struct {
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
	// The task flow version number. You can obtain this parameter by calling the [ListDAGVersions](https://help.aliyun.com/document_detail/465989.html) operation.
	//
	// example:
	//
	// 2****
	DagVersion *string `json:"DagVersion,omitempty" xml:"DagVersion,omitempty"`
	// The tenant ID.
	//
	// > You can move the pointer over the profile picture in the upper-right corner and view the tenant ID. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s ReRunTaskFlowInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s ReRunTaskFlowInstanceRequest) GoString() string {
	return s.String()
}

func (s *ReRunTaskFlowInstanceRequest) GetDagId() *int64 {
	return s.DagId
}

func (s *ReRunTaskFlowInstanceRequest) GetDagInstanceId() *int64 {
	return s.DagInstanceId
}

func (s *ReRunTaskFlowInstanceRequest) GetDagVersion() *string {
	return s.DagVersion
}

func (s *ReRunTaskFlowInstanceRequest) GetTid() *int64 {
	return s.Tid
}

func (s *ReRunTaskFlowInstanceRequest) SetDagId(v int64) *ReRunTaskFlowInstanceRequest {
	s.DagId = &v
	return s
}

func (s *ReRunTaskFlowInstanceRequest) SetDagInstanceId(v int64) *ReRunTaskFlowInstanceRequest {
	s.DagInstanceId = &v
	return s
}

func (s *ReRunTaskFlowInstanceRequest) SetDagVersion(v string) *ReRunTaskFlowInstanceRequest {
	s.DagVersion = &v
	return s
}

func (s *ReRunTaskFlowInstanceRequest) SetTid(v int64) *ReRunTaskFlowInstanceRequest {
	s.Tid = &v
	return s
}

func (s *ReRunTaskFlowInstanceRequest) Validate() error {
	return dara.Validate(s)
}
