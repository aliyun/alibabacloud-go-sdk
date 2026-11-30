// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iNodeExecutionStatusDTO interface {
	dara.Model
	String() string
	GoString() string
	SetExecutionId(v string) *NodeExecutionStatusDTO
	GetExecutionId() *string
	SetNamespace(v string) *NodeExecutionStatusDTO
	GetNamespace() *string
	SetResourceId(v string) *NodeExecutionStatusDTO
	GetResourceId() *string
	SetStatus(v string) *NodeExecutionStatusDTO
	GetStatus() *string
	SetType(v string) *NodeExecutionStatusDTO
	GetType() *string
	SetWorkspace(v string) *NodeExecutionStatusDTO
	GetWorkspace() *string
}

type NodeExecutionStatusDTO struct {
	// The ID of the execution instance for the workflow node.
	//
	// example:
	//
	// 00112233-4455-4677-8899-aabbccddeeff
	ExecutionId *string `json:"executionId,omitempty" xml:"executionId,omitempty"`
	// The name of the project workspace.
	//
	// example:
	//
	// test-flink-bigdata-default
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// The ID of the resource associated with the workflow node.
	//
	// example:
	//
	// 5a27a3aa-c5b9-4dc1-8c86-be57d2d6****
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// The execution status of the workflow node.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The type of the workflow node.
	//
	// example:
	//
	// MATERIALIZED_TABLE
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// 710d6a64d8****
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s NodeExecutionStatusDTO) String() string {
	return dara.Prettify(s)
}

func (s NodeExecutionStatusDTO) GoString() string {
	return s.String()
}

func (s *NodeExecutionStatusDTO) GetExecutionId() *string {
	return s.ExecutionId
}

func (s *NodeExecutionStatusDTO) GetNamespace() *string {
	return s.Namespace
}

func (s *NodeExecutionStatusDTO) GetResourceId() *string {
	return s.ResourceId
}

func (s *NodeExecutionStatusDTO) GetStatus() *string {
	return s.Status
}

func (s *NodeExecutionStatusDTO) GetType() *string {
	return s.Type
}

func (s *NodeExecutionStatusDTO) GetWorkspace() *string {
	return s.Workspace
}

func (s *NodeExecutionStatusDTO) SetExecutionId(v string) *NodeExecutionStatusDTO {
	s.ExecutionId = &v
	return s
}

func (s *NodeExecutionStatusDTO) SetNamespace(v string) *NodeExecutionStatusDTO {
	s.Namespace = &v
	return s
}

func (s *NodeExecutionStatusDTO) SetResourceId(v string) *NodeExecutionStatusDTO {
	s.ResourceId = &v
	return s
}

func (s *NodeExecutionStatusDTO) SetStatus(v string) *NodeExecutionStatusDTO {
	s.Status = &v
	return s
}

func (s *NodeExecutionStatusDTO) SetType(v string) *NodeExecutionStatusDTO {
	s.Type = &v
	return s
}

func (s *NodeExecutionStatusDTO) SetWorkspace(v string) *NodeExecutionStatusDTO {
	s.Workspace = &v
	return s
}

func (s *NodeExecutionStatusDTO) Validate() error {
	return dara.Validate(s)
}
