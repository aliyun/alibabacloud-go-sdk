// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDerivedAtomicIndexShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAtomicIndexId(v int64) *UpdateDerivedAtomicIndexShrinkRequest
	GetAtomicIndexId() *int64
	SetCommandShrink(v string) *UpdateDerivedAtomicIndexShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *UpdateDerivedAtomicIndexShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateDerivedAtomicIndexShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateDerivedAtomicIndexShrinkRequest
	GetProjectId() *int64
}

type UpdateDerivedAtomicIndexShrinkRequest struct {
	// Required. The ID of the derived atomic metric returned by CreateDerivedAtomicIndex.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223538
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// Required. Pass a JSON object. Specify at least one field to modify. Unspecified fields retain their original values. Example: {"Expression":"pay_amount / pay_order_count"}. Replace the IDs, names, and expressions in the example with actual values.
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
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the target project. In Basic mode, operations are performed in the production environment. In Standard mode, operations are performed in the development environment. You do not need to pass the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdateDerivedAtomicIndexShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedAtomicIndexShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateDerivedAtomicIndexShrinkRequest) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *UpdateDerivedAtomicIndexShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *UpdateDerivedAtomicIndexShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateDerivedAtomicIndexShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateDerivedAtomicIndexShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateDerivedAtomicIndexShrinkRequest) SetAtomicIndexId(v int64) *UpdateDerivedAtomicIndexShrinkRequest {
	s.AtomicIndexId = &v
	return s
}

func (s *UpdateDerivedAtomicIndexShrinkRequest) SetCommandShrink(v string) *UpdateDerivedAtomicIndexShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *UpdateDerivedAtomicIndexShrinkRequest) SetOpTenantId(v int64) *UpdateDerivedAtomicIndexShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateDerivedAtomicIndexShrinkRequest) SetOpUserId(v string) *UpdateDerivedAtomicIndexShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateDerivedAtomicIndexShrinkRequest) SetProjectId(v int64) *UpdateDerivedAtomicIndexShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateDerivedAtomicIndexShrinkRequest) Validate() error {
	return dara.Validate(s)
}
