// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTaskFlowRelationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDagId(v int64) *UpdateTaskFlowRelationsRequest
	GetDagId() *int64
	SetEdges(v []*UpdateTaskFlowRelationsRequestEdges) *UpdateTaskFlowRelationsRequest
	GetEdges() []*UpdateTaskFlowRelationsRequestEdges
	SetTid(v int64) *UpdateTaskFlowRelationsRequest
	GetTid() *int64
}

type UpdateTaskFlowRelationsRequest struct {
	// The task flow ID. You can obtain this value by calling the [ListTaskFlow](https://help.aliyun.com/document_detail/424565.html) or [ListLhTaskFlowAndScenario](https://help.aliyun.com/document_detail/426672.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 15***
	DagId *int64 `json:"DagId,omitempty" xml:"DagId,omitempty"`
	// The list of task flow edges to update.
	Edges []*UpdateTaskFlowRelationsRequestEdges `json:"Edges,omitempty" xml:"Edges,omitempty" type:"Repeated"`
	// The tenant ID.
	//
	// > You can view the tenant ID by hovering over the profile icon in the upper-right corner of the console. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s UpdateTaskFlowRelationsRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTaskFlowRelationsRequest) GoString() string {
	return s.String()
}

func (s *UpdateTaskFlowRelationsRequest) GetDagId() *int64 {
	return s.DagId
}

func (s *UpdateTaskFlowRelationsRequest) GetEdges() []*UpdateTaskFlowRelationsRequestEdges {
	return s.Edges
}

func (s *UpdateTaskFlowRelationsRequest) GetTid() *int64 {
	return s.Tid
}

func (s *UpdateTaskFlowRelationsRequest) SetDagId(v int64) *UpdateTaskFlowRelationsRequest {
	s.DagId = &v
	return s
}

func (s *UpdateTaskFlowRelationsRequest) SetEdges(v []*UpdateTaskFlowRelationsRequestEdges) *UpdateTaskFlowRelationsRequest {
	s.Edges = v
	return s
}

func (s *UpdateTaskFlowRelationsRequest) SetTid(v int64) *UpdateTaskFlowRelationsRequest {
	s.Tid = &v
	return s
}

func (s *UpdateTaskFlowRelationsRequest) Validate() error {
	if s.Edges != nil {
		for _, item := range s.Edges {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateTaskFlowRelationsRequestEdges struct {
	// The task flow edge ID.
	//
	// example:
	//
	// 24***
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the end node of the edge.
	//
	// example:
	//
	// 44***
	NodeEnd *int64 `json:"NodeEnd,omitempty" xml:"NodeEnd,omitempty"`
	// The ID of the start node of the edge.
	//
	// example:
	//
	// 44***
	NodeFrom *int64 `json:"NodeFrom,omitempty" xml:"NodeFrom,omitempty"`
}

func (s UpdateTaskFlowRelationsRequestEdges) String() string {
	return dara.Prettify(s)
}

func (s UpdateTaskFlowRelationsRequestEdges) GoString() string {
	return s.String()
}

func (s *UpdateTaskFlowRelationsRequestEdges) GetId() *int64 {
	return s.Id
}

func (s *UpdateTaskFlowRelationsRequestEdges) GetNodeEnd() *int64 {
	return s.NodeEnd
}

func (s *UpdateTaskFlowRelationsRequestEdges) GetNodeFrom() *int64 {
	return s.NodeFrom
}

func (s *UpdateTaskFlowRelationsRequestEdges) SetId(v int64) *UpdateTaskFlowRelationsRequestEdges {
	s.Id = &v
	return s
}

func (s *UpdateTaskFlowRelationsRequestEdges) SetNodeEnd(v int64) *UpdateTaskFlowRelationsRequestEdges {
	s.NodeEnd = &v
	return s
}

func (s *UpdateTaskFlowRelationsRequestEdges) SetNodeFrom(v int64) *UpdateTaskFlowRelationsRequestEdges {
	s.NodeFrom = &v
	return s
}

func (s *UpdateTaskFlowRelationsRequestEdges) Validate() error {
	return dara.Validate(s)
}
