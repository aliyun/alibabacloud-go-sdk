// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAtomicIndexShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *CreateAtomicIndexShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *CreateAtomicIndexShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateAtomicIndexShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateAtomicIndexShrinkRequest
	GetProjectId() *int64
}

type CreateAtomicIndexShrinkRequest struct {
	// Required. Pass as a JSON object. The following example uses an event fact table. Example: {"Name":"pay_amount","DisplayName":"Payment amount","BizEntityId":202,"DataType":"DOUBLE","Logics":[{"ModelId":301,"Expression":"SUM(amount)","IsAccSum":true}]}. Replace the IDs, names, and expressions in the example with actual values.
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
	// Required. The positive integer ID of the destination project. Basic mode operates on the production environment, and standard mode operates on the development environment. You do not need to specify Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s CreateAtomicIndexShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAtomicIndexShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateAtomicIndexShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *CreateAtomicIndexShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateAtomicIndexShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateAtomicIndexShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateAtomicIndexShrinkRequest) SetCommandShrink(v string) *CreateAtomicIndexShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *CreateAtomicIndexShrinkRequest) SetOpTenantId(v int64) *CreateAtomicIndexShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateAtomicIndexShrinkRequest) SetOpUserId(v string) *CreateAtomicIndexShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateAtomicIndexShrinkRequest) SetProjectId(v int64) *CreateAtomicIndexShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateAtomicIndexShrinkRequest) Validate() error {
	return dara.Validate(s)
}
