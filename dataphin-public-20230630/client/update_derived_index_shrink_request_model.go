// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDerivedIndexShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *UpdateDerivedIndexShrinkRequest
	GetCommandShrink() *string
	SetDerivedIndexId(v int64) *UpdateDerivedIndexShrinkRequest
	GetDerivedIndexId() *int64
	SetOpTenantId(v int64) *UpdateDerivedIndexShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateDerivedIndexShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateDerivedIndexShrinkRequest
	GetProjectId() *int64
}

type UpdateDerivedIndexShrinkRequest struct {
	// Required. Pass this parameter as a JSON object. Specify at least one field to modify. Unspecified fields retain their original values. Example: {"MetricDefinition":"Statistics by actual paid amount"}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	CommandShrink *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// Required. The ID of a single automatically calculated derived metric. Obtain this value from Data.Items[].DerivedIndexId in the response of BatchCreateDerivedIndexes or from ListDerivedIndex.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223556
	DerivedIndexId *int64 `json:"DerivedIndexId,omitempty" xml:"DerivedIndexId,omitempty"`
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
	// Required. The positive integer ID of the target project. In basic mode, operations are performed in the production environment. In standard mode, operations are performed in the development environment. You do not need to specify the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdateDerivedIndexShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedIndexShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateDerivedIndexShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *UpdateDerivedIndexShrinkRequest) GetDerivedIndexId() *int64 {
	return s.DerivedIndexId
}

func (s *UpdateDerivedIndexShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateDerivedIndexShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateDerivedIndexShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateDerivedIndexShrinkRequest) SetCommandShrink(v string) *UpdateDerivedIndexShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *UpdateDerivedIndexShrinkRequest) SetDerivedIndexId(v int64) *UpdateDerivedIndexShrinkRequest {
	s.DerivedIndexId = &v
	return s
}

func (s *UpdateDerivedIndexShrinkRequest) SetOpTenantId(v int64) *UpdateDerivedIndexShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateDerivedIndexShrinkRequest) SetOpUserId(v string) *UpdateDerivedIndexShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateDerivedIndexShrinkRequest) SetProjectId(v int64) *UpdateDerivedIndexShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateDerivedIndexShrinkRequest) Validate() error {
	return dara.Validate(s)
}
