// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iParseLogicalTableDependencyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetModelId(v int64) *ParseLogicalTableDependencyRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *ParseLogicalTableDependencyRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ParseLogicalTableDependencyRequest
	GetOpUserId() *string
	SetProjectId(v int64) *ParseLogicalTableDependencyRequest
	GetProjectId() *int64
}

type ParseLogicalTableDependencyRequest struct {
	// Required. The ID of the common dimension table or fact table, which can be obtained from ListLogicalTables. Enumeration, virtual, and hierarchy dimension tables, as well as multi-transaction fact tables, are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223396
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the target project. Basic mode operates the production environment, and standard mode operates the development environment. You do not need to specify Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ParseLogicalTableDependencyRequest) String() string {
	return dara.Prettify(s)
}

func (s ParseLogicalTableDependencyRequest) GoString() string {
	return s.String()
}

func (s *ParseLogicalTableDependencyRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *ParseLogicalTableDependencyRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ParseLogicalTableDependencyRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ParseLogicalTableDependencyRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ParseLogicalTableDependencyRequest) SetModelId(v int64) *ParseLogicalTableDependencyRequest {
	s.ModelId = &v
	return s
}

func (s *ParseLogicalTableDependencyRequest) SetOpTenantId(v int64) *ParseLogicalTableDependencyRequest {
	s.OpTenantId = &v
	return s
}

func (s *ParseLogicalTableDependencyRequest) SetOpUserId(v string) *ParseLogicalTableDependencyRequest {
	s.OpUserId = &v
	return s
}

func (s *ParseLogicalTableDependencyRequest) SetProjectId(v int64) *ParseLogicalTableDependencyRequest {
	s.ProjectId = &v
	return s
}

func (s *ParseLogicalTableDependencyRequest) Validate() error {
	return dara.Validate(s)
}
