// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEnumDimTableShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *UpdateEnumDimTableShrinkRequest
	GetCommandShrink() *string
	SetModelId(v int64) *UpdateEnumDimTableShrinkRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *UpdateEnumDimTableShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateEnumDimTableShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateEnumDimTableShrinkRequest
	GetProjectId() *int64
}

type UpdateEnumDimTableShrinkRequest struct {
	// Required. Pass this parameter as a JSON object. Specify at least one field to be modified. Fields that are not passed retain their original values. Example: {"EnumValues":[{"Value":"1","Description":"Valid"},{"Value":"0","Description":"Invalid"}]}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	CommandShrink *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// Required. The ModelId of the enumeration dimension table. You can obtain this value from the DIM row in the response of CreateDimTable or ListLogicalTables. This parameter is only applicable to ENUM_DIM.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223501
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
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
	// Required. The positive integer ID of the target project. In basic mode, operations are performed in the production environment. In standard mode, operations are performed in the development environment. You do not need to pass the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdateEnumDimTableShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateEnumDimTableShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateEnumDimTableShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *UpdateEnumDimTableShrinkRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *UpdateEnumDimTableShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateEnumDimTableShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateEnumDimTableShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateEnumDimTableShrinkRequest) SetCommandShrink(v string) *UpdateEnumDimTableShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *UpdateEnumDimTableShrinkRequest) SetModelId(v int64) *UpdateEnumDimTableShrinkRequest {
	s.ModelId = &v
	return s
}

func (s *UpdateEnumDimTableShrinkRequest) SetOpTenantId(v int64) *UpdateEnumDimTableShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateEnumDimTableShrinkRequest) SetOpUserId(v string) *UpdateEnumDimTableShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateEnumDimTableShrinkRequest) SetProjectId(v int64) *UpdateEnumDimTableShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateEnumDimTableShrinkRequest) Validate() error {
	return dara.Validate(s)
}
