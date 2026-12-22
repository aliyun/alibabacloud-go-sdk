// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCompositeBizConditionShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizConditionId(v int64) *UpdateCompositeBizConditionShrinkRequest
	GetBizConditionId() *int64
	SetCommandShrink(v string) *UpdateCompositeBizConditionShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *UpdateCompositeBizConditionShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateCompositeBizConditionShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateCompositeBizConditionShrinkRequest
	GetProjectId() *int64
}

type UpdateCompositeBizConditionShrinkRequest struct {
	// Required. The ID of the composite business condition. You can obtain this ID from CreateCompositeBizCondition.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223544
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// Required. Pass this parameter as a JSON object. You must provide at least one change in addition to BizEntityId. Example: {"BizEntityId":202,"Expression":"is_paid AND is_online"}. Replace the ID, name, and expression in the example with actual values.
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
	// Required. The positive integer ID of the target project. In Basic mode, operations are performed in the production environment. In Standard mode, operations are performed in the development environment. You do not need to pass Env separately.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdateCompositeBizConditionShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCompositeBizConditionShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateCompositeBizConditionShrinkRequest) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *UpdateCompositeBizConditionShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *UpdateCompositeBizConditionShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateCompositeBizConditionShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateCompositeBizConditionShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateCompositeBizConditionShrinkRequest) SetBizConditionId(v int64) *UpdateCompositeBizConditionShrinkRequest {
	s.BizConditionId = &v
	return s
}

func (s *UpdateCompositeBizConditionShrinkRequest) SetCommandShrink(v string) *UpdateCompositeBizConditionShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *UpdateCompositeBizConditionShrinkRequest) SetOpTenantId(v int64) *UpdateCompositeBizConditionShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateCompositeBizConditionShrinkRequest) SetOpUserId(v string) *UpdateCompositeBizConditionShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateCompositeBizConditionShrinkRequest) SetProjectId(v int64) *UpdateCompositeBizConditionShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateCompositeBizConditionShrinkRequest) Validate() error {
	return dara.Validate(s)
}
