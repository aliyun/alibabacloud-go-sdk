// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDimTableShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *UpdateDimTableShrinkRequest
	GetCommandShrink() *string
	SetModelId(v int64) *UpdateDimTableShrinkRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *UpdateDimTableShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateDimTableShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateDimTableShrinkRequest
	GetProjectId() *int64
}

type UpdateDimTableShrinkRequest struct {
	// Required. Pass as a JSON object. Specify at least one item to be modified. Unpassed fields retain their original values. Example: {"Description":"Basic customer information"}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	CommandShrink *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// Required. The ModelId of the dimension table. You can obtain it from the DIM row in the response of CreateDimTable or ListLogicalTables.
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
	// Required. The positive integer ID of the target project. In basic mode, operations are performed in the production environment. In standard mode, operations are performed in the development environment. You do not need to pass Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdateDimTableShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateDimTableShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *UpdateDimTableShrinkRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *UpdateDimTableShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateDimTableShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateDimTableShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateDimTableShrinkRequest) SetCommandShrink(v string) *UpdateDimTableShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *UpdateDimTableShrinkRequest) SetModelId(v int64) *UpdateDimTableShrinkRequest {
	s.ModelId = &v
	return s
}

func (s *UpdateDimTableShrinkRequest) SetOpTenantId(v int64) *UpdateDimTableShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateDimTableShrinkRequest) SetOpUserId(v string) *UpdateDimTableShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateDimTableShrinkRequest) SetProjectId(v int64) *UpdateDimTableShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateDimTableShrinkRequest) Validate() error {
	return dara.Validate(s)
}
