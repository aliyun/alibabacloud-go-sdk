// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFactTableShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *CreateFactTableShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *CreateFactTableShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateFactTableShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateFactTableShrinkRequest
	GetProjectId() *int64
}

type CreateFactTableShrinkRequest struct {
	// Required. Pass this parameter as a JSON object. Example: {"BizProcessId":202,"Name":"fct_payment","DisplayName":"Payment fact table","PeriodType":"DAY"}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	CommandShrink *string `json:"Command,omitempty" xml:"Command,omitempty"`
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
	// Required. The positive integer ID of the target project. In Basic mode, operations are performed in the production environment. In Standard mode, operations are performed in the development environment. You do not need to specify the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s CreateFactTableShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateFactTableShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateFactTableShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *CreateFactTableShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateFactTableShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateFactTableShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateFactTableShrinkRequest) SetCommandShrink(v string) *CreateFactTableShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *CreateFactTableShrinkRequest) SetOpTenantId(v int64) *CreateFactTableShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateFactTableShrinkRequest) SetOpUserId(v string) *CreateFactTableShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateFactTableShrinkRequest) SetProjectId(v int64) *CreateFactTableShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateFactTableShrinkRequest) Validate() error {
	return dara.Validate(s)
}
