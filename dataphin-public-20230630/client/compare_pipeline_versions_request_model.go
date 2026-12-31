// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iComparePipelineVersionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCompareCommand(v *ComparePipelineVersionsRequestCompareCommand) *ComparePipelineVersionsRequest
	GetCompareCommand() *ComparePipelineVersionsRequestCompareCommand
	SetContext(v *ComparePipelineVersionsRequestContext) *ComparePipelineVersionsRequest
	GetContext() *ComparePipelineVersionsRequestContext
	SetOpTenantId(v int64) *ComparePipelineVersionsRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ComparePipelineVersionsRequest
	GetOpUserId() *string
}

type ComparePipelineVersionsRequest struct {
	// Specifies the pipeline and version numbers to be compared. If only PipelineId is provided, the current draft and the online version are compared.
	//
	// This parameter is required.
	CompareCommand *ComparePipelineVersionsRequestCompareCommand `json:"CompareCommand,omitempty" xml:"CompareCommand,omitempty" type:"Struct"`
	// The request context information.
	//
	// This parameter is required.
	Context *ComparePipelineVersionsRequestContext `json:"Context,omitempty" xml:"Context,omitempty" type:"Struct"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operator user ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
}

func (s ComparePipelineVersionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ComparePipelineVersionsRequest) GoString() string {
	return s.String()
}

func (s *ComparePipelineVersionsRequest) GetCompareCommand() *ComparePipelineVersionsRequestCompareCommand {
	return s.CompareCommand
}

func (s *ComparePipelineVersionsRequest) GetContext() *ComparePipelineVersionsRequestContext {
	return s.Context
}

func (s *ComparePipelineVersionsRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ComparePipelineVersionsRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ComparePipelineVersionsRequest) SetCompareCommand(v *ComparePipelineVersionsRequestCompareCommand) *ComparePipelineVersionsRequest {
	s.CompareCommand = v
	return s
}

func (s *ComparePipelineVersionsRequest) SetContext(v *ComparePipelineVersionsRequestContext) *ComparePipelineVersionsRequest {
	s.Context = v
	return s
}

func (s *ComparePipelineVersionsRequest) SetOpTenantId(v int64) *ComparePipelineVersionsRequest {
	s.OpTenantId = &v
	return s
}

func (s *ComparePipelineVersionsRequest) SetOpUserId(v string) *ComparePipelineVersionsRequest {
	s.OpUserId = &v
	return s
}

func (s *ComparePipelineVersionsRequest) Validate() error {
	if s.CompareCommand != nil {
		if err := s.CompareCommand.Validate(); err != nil {
			return err
		}
	}
	if s.Context != nil {
		if err := s.Context.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ComparePipelineVersionsRequestCompareCommand struct {
	// The left commit version number, which is obtained from the Version parameter of ListPipelineVersions. If this parameter is omitted, the current draft is used.
	//
	// example:
	//
	// 7
	LeftVersion *int32 `json:"LeftVersion,omitempty" xml:"LeftVersion,omitempty"`
	// The pipeline ID of the task.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	PipelineId *int64 `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	// The right commit version number. If this parameter is omitted, the latest submitted version is used for BASIC projects, and the latest published version is used for dual-environment projects. Specify this parameter when no online version is available.
	//
	// example:
	//
	// 8
	RightVersion *int32 `json:"RightVersion,omitempty" xml:"RightVersion,omitempty"`
}

func (s ComparePipelineVersionsRequestCompareCommand) String() string {
	return dara.Prettify(s)
}

func (s ComparePipelineVersionsRequestCompareCommand) GoString() string {
	return s.String()
}

func (s *ComparePipelineVersionsRequestCompareCommand) GetLeftVersion() *int32 {
	return s.LeftVersion
}

func (s *ComparePipelineVersionsRequestCompareCommand) GetPipelineId() *int64 {
	return s.PipelineId
}

func (s *ComparePipelineVersionsRequestCompareCommand) GetRightVersion() *int32 {
	return s.RightVersion
}

func (s *ComparePipelineVersionsRequestCompareCommand) SetLeftVersion(v int32) *ComparePipelineVersionsRequestCompareCommand {
	s.LeftVersion = &v
	return s
}

func (s *ComparePipelineVersionsRequestCompareCommand) SetPipelineId(v int64) *ComparePipelineVersionsRequestCompareCommand {
	s.PipelineId = &v
	return s
}

func (s *ComparePipelineVersionsRequestCompareCommand) SetRightVersion(v int32) *ComparePipelineVersionsRequestCompareCommand {
	s.RightVersion = &v
	return s
}

func (s *ComparePipelineVersionsRequestCompareCommand) Validate() error {
	return dara.Validate(s)
}

type ComparePipelineVersionsRequestContext struct {
	// The current operation environment. DEV indicates the development environment, and PROD indicates the production environment.
	//
	// This parameter is required.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The ID of the project to which the task to be operated belongs. Workflows support only BASIC projects.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ComparePipelineVersionsRequestContext) String() string {
	return dara.Prettify(s)
}

func (s ComparePipelineVersionsRequestContext) GoString() string {
	return s.String()
}

func (s *ComparePipelineVersionsRequestContext) GetEnv() *string {
	return s.Env
}

func (s *ComparePipelineVersionsRequestContext) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ComparePipelineVersionsRequestContext) SetEnv(v string) *ComparePipelineVersionsRequestContext {
	s.Env = &v
	return s
}

func (s *ComparePipelineVersionsRequestContext) SetProjectId(v int64) *ComparePipelineVersionsRequestContext {
	s.ProjectId = &v
	return s
}

func (s *ComparePipelineVersionsRequestContext) Validate() error {
	return dara.Validate(s)
}
