// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDimTableShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *CreateDimTableShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *CreateDimTableShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateDimTableShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateDimTableShrinkRequest
	GetProjectId() *int64
}

type CreateDimTableShrinkRequest struct {
	// Required. Pass as a JSON object. Example: {"BizObjectId":101,"Name":"dim_customer","DisplayName":"Customer Dimension","PeriodType":"DAY"}. Replace the IDs, names, and expressions in the example with actual values.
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
	// The operator ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the destination project. Basic mode operates on the production environment, and standard mode operates on the development environment. You do not need to specify Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s CreateDimTableShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDimTableShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateDimTableShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *CreateDimTableShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateDimTableShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateDimTableShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateDimTableShrinkRequest) SetCommandShrink(v string) *CreateDimTableShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *CreateDimTableShrinkRequest) SetOpTenantId(v int64) *CreateDimTableShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateDimTableShrinkRequest) SetOpUserId(v string) *CreateDimTableShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateDimTableShrinkRequest) SetProjectId(v int64) *CreateDimTableShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateDimTableShrinkRequest) Validate() error {
	return dara.Validate(s)
}
