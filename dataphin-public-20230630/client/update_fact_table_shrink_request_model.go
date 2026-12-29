// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFactTableShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *UpdateFactTableShrinkRequest
	GetCommandShrink() *string
	SetModelId(v int64) *UpdateFactTableShrinkRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *UpdateFactTableShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateFactTableShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateFactTableShrinkRequest
	GetProjectId() *int64
}

type UpdateFactTableShrinkRequest struct {
	// Required. The command passed as a JSON object. Specify at least one item to be modified. Unspecified fields retain their original values. The following example replaces all upstream dependencies. Example: {"Schedule":{"UpstreamNodes":[{"NodeId":"node_123"}]}}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	CommandShrink *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// Required. The model ID of the fact table. You can obtain this value from the CreateFactTable operation or the FACT row in the response of the ListLogicalTables operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223390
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
	// Required. The positive integer ID of the target project. In Basic mode, operations are performed in the production environment. In Standard mode, operations are performed in the development environment. You do not need to specify the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdateFactTableShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateFactTableShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *UpdateFactTableShrinkRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *UpdateFactTableShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateFactTableShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateFactTableShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateFactTableShrinkRequest) SetCommandShrink(v string) *UpdateFactTableShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *UpdateFactTableShrinkRequest) SetModelId(v int64) *UpdateFactTableShrinkRequest {
	s.ModelId = &v
	return s
}

func (s *UpdateFactTableShrinkRequest) SetOpTenantId(v int64) *UpdateFactTableShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateFactTableShrinkRequest) SetOpUserId(v string) *UpdateFactTableShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateFactTableShrinkRequest) SetProjectId(v int64) *UpdateFactTableShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateFactTableShrinkRequest) Validate() error {
	return dara.Validate(s)
}
