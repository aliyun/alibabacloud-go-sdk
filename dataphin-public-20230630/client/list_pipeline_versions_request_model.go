// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPipelineVersionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContext(v *ListPipelineVersionsRequestContext) *ListPipelineVersionsRequest
	GetContext() *ListPipelineVersionsRequestContext
	SetOpTenantId(v int64) *ListPipelineVersionsRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListPipelineVersionsRequest
	GetOpUserId() *string
	SetQueryId(v *ListPipelineVersionsRequestQueryId) *ListPipelineVersionsRequest
	GetQueryId() *ListPipelineVersionsRequestQueryId
}

type ListPipelineVersionsRequest struct {
	// The request context information.
	//
	// This parameter is required.
	Context *ListPipelineVersionsRequestContext `json:"Context,omitempty" xml:"Context,omitempty" type:"Struct"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operating user.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The task identifier used to query submit records. You must specify one and only one of PipelineId, FileId, or NodeId.
	//
	// This parameter is required.
	QueryId *ListPipelineVersionsRequestQueryId `json:"QueryId,omitempty" xml:"QueryId,omitempty" type:"Struct"`
}

func (s ListPipelineVersionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineVersionsRequest) GoString() string {
	return s.String()
}

func (s *ListPipelineVersionsRequest) GetContext() *ListPipelineVersionsRequestContext {
	return s.Context
}

func (s *ListPipelineVersionsRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListPipelineVersionsRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListPipelineVersionsRequest) GetQueryId() *ListPipelineVersionsRequestQueryId {
	return s.QueryId
}

func (s *ListPipelineVersionsRequest) SetContext(v *ListPipelineVersionsRequestContext) *ListPipelineVersionsRequest {
	s.Context = v
	return s
}

func (s *ListPipelineVersionsRequest) SetOpTenantId(v int64) *ListPipelineVersionsRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListPipelineVersionsRequest) SetOpUserId(v string) *ListPipelineVersionsRequest {
	s.OpUserId = &v
	return s
}

func (s *ListPipelineVersionsRequest) SetQueryId(v *ListPipelineVersionsRequestQueryId) *ListPipelineVersionsRequest {
	s.QueryId = v
	return s
}

func (s *ListPipelineVersionsRequest) Validate() error {
	if s.Context != nil {
		if err := s.Context.Validate(); err != nil {
			return err
		}
	}
	if s.QueryId != nil {
		if err := s.QueryId.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListPipelineVersionsRequestContext struct {
	// The current operating environment. Valid values: DEV: the development environment. PROD: the production environment.
	//
	// This parameter is required.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The ID of the project to which the task to be operated belongs. Workflows only support BASIC projects.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ListPipelineVersionsRequestContext) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineVersionsRequestContext) GoString() string {
	return s.String()
}

func (s *ListPipelineVersionsRequestContext) GetEnv() *string {
	return s.Env
}

func (s *ListPipelineVersionsRequestContext) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListPipelineVersionsRequestContext) SetEnv(v string) *ListPipelineVersionsRequestContext {
	s.Env = &v
	return s
}

func (s *ListPipelineVersionsRequestContext) SetProjectId(v int64) *ListPipelineVersionsRequestContext {
	s.ProjectId = &v
	return s
}

func (s *ListPipelineVersionsRequestContext) Validate() error {
	return dara.Validate(s)
}

type ListPipelineVersionsRequestQueryId struct {
	// The file ID corresponding to the task. This parameter is mutually exclusive with the other two task identifiers. Specify only one of the three.
	//
	// example:
	//
	// 23456
	FileId *int64 `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// The scheduling node ID corresponding to the task. This parameter is mutually exclusive with the other two task identifiers. Specify only one of the three.
	//
	// example:
	//
	// n_12345
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The pipeline ID of the task. This parameter is mutually exclusive with the other two task identifiers. Specify only one of the three.
	//
	// example:
	//
	// 12345
	PipelineId *int64 `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
}

func (s ListPipelineVersionsRequestQueryId) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineVersionsRequestQueryId) GoString() string {
	return s.String()
}

func (s *ListPipelineVersionsRequestQueryId) GetFileId() *int64 {
	return s.FileId
}

func (s *ListPipelineVersionsRequestQueryId) GetNodeId() *string {
	return s.NodeId
}

func (s *ListPipelineVersionsRequestQueryId) GetPipelineId() *int64 {
	return s.PipelineId
}

func (s *ListPipelineVersionsRequestQueryId) SetFileId(v int64) *ListPipelineVersionsRequestQueryId {
	s.FileId = &v
	return s
}

func (s *ListPipelineVersionsRequestQueryId) SetNodeId(v string) *ListPipelineVersionsRequestQueryId {
	s.NodeId = &v
	return s
}

func (s *ListPipelineVersionsRequestQueryId) SetPipelineId(v int64) *ListPipelineVersionsRequestQueryId {
	s.PipelineId = &v
	return s
}

func (s *ListPipelineVersionsRequestQueryId) Validate() error {
	return dara.Validate(s)
}
