// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateBizConditionShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizConditionId(v int64) *UpdateBizConditionShrinkRequest
	GetBizConditionId() *int64
	SetCommandShrink(v string) *UpdateBizConditionShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *UpdateBizConditionShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateBizConditionShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateBizConditionShrinkRequest
	GetProjectId() *int64
}

type UpdateBizConditionShrinkRequest struct {
	// Required. The ID of the basic business condition. You can obtain this ID from the CreateBizCondition operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223532
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// Required. The command passed as a JSON object. You must provide at least one change in addition to BizEntityId. Example: {"BizEntityId":202,"Logics":[{"ModelId":301,"Expression":"pay_status = 1"}]}. Replace the IDs, names, and expressions in the example with actual values.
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
	// The ID of the user who performs the operation.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the target project. In Basic mode, this operation applies to the production environment. In Standard mode, it applies to the development environment. You do not need to pass the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdateBizConditionShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateBizConditionShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateBizConditionShrinkRequest) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *UpdateBizConditionShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *UpdateBizConditionShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateBizConditionShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateBizConditionShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateBizConditionShrinkRequest) SetBizConditionId(v int64) *UpdateBizConditionShrinkRequest {
	s.BizConditionId = &v
	return s
}

func (s *UpdateBizConditionShrinkRequest) SetCommandShrink(v string) *UpdateBizConditionShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *UpdateBizConditionShrinkRequest) SetOpTenantId(v int64) *UpdateBizConditionShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateBizConditionShrinkRequest) SetOpUserId(v string) *UpdateBizConditionShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateBizConditionShrinkRequest) SetProjectId(v int64) *UpdateBizConditionShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateBizConditionShrinkRequest) Validate() error {
	return dara.Validate(s)
}
