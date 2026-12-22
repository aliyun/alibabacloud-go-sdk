// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAtomicIndexShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAtomicIndexId(v int64) *UpdateAtomicIndexShrinkRequest
	GetAtomicIndexId() *int64
	SetCommandShrink(v string) *UpdateAtomicIndexShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *UpdateAtomicIndexShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateAtomicIndexShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateAtomicIndexShrinkRequest
	GetProjectId() *int64
}

type UpdateAtomicIndexShrinkRequest struct {
	// Required. The ID of the native atomic metric returned by CreateAtomicIndex.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// Required. Pass the value as a JSON object. Specify at least one item to be modified. Unpassed fields retain their original values. The following example uses an event fact table. Example: {"Logics":[{"ModelId":301,"Expression":"SUM(net_amount)","IsAccSum":true}]}. Replace the IDs, names, and expressions in the example with actual values.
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

func (s UpdateAtomicIndexShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAtomicIndexShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateAtomicIndexShrinkRequest) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *UpdateAtomicIndexShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *UpdateAtomicIndexShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateAtomicIndexShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateAtomicIndexShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateAtomicIndexShrinkRequest) SetAtomicIndexId(v int64) *UpdateAtomicIndexShrinkRequest {
	s.AtomicIndexId = &v
	return s
}

func (s *UpdateAtomicIndexShrinkRequest) SetCommandShrink(v string) *UpdateAtomicIndexShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *UpdateAtomicIndexShrinkRequest) SetOpTenantId(v int64) *UpdateAtomicIndexShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateAtomicIndexShrinkRequest) SetOpUserId(v string) *UpdateAtomicIndexShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateAtomicIndexShrinkRequest) SetProjectId(v int64) *UpdateAtomicIndexShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateAtomicIndexShrinkRequest) Validate() error {
	return dara.Validate(s)
}
