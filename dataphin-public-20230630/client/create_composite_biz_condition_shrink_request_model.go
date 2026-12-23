// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCompositeBizConditionShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *CreateCompositeBizConditionShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *CreateCompositeBizConditionShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateCompositeBizConditionShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateCompositeBizConditionShrinkRequest
	GetProjectId() *int64
}

type CreateCompositeBizConditionShrinkRequest struct {
	// Required. Pass this parameter as a JSON object. Example: {"Name":"paid_online","DisplayName":"Paid online","BizEntityId":202,"Expression":"is_paid AND is_online"}. Replace the IDs, names, and expressions in the example with actual values.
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
	// Required. The positive integer ID of the target project. In Basic mode, this operates on the production environment. In Standard mode, this operates on the development environment. You do not need to pass the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s CreateCompositeBizConditionShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCompositeBizConditionShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateCompositeBizConditionShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *CreateCompositeBizConditionShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateCompositeBizConditionShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateCompositeBizConditionShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateCompositeBizConditionShrinkRequest) SetCommandShrink(v string) *CreateCompositeBizConditionShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *CreateCompositeBizConditionShrinkRequest) SetOpTenantId(v int64) *CreateCompositeBizConditionShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateCompositeBizConditionShrinkRequest) SetOpUserId(v string) *CreateCompositeBizConditionShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateCompositeBizConditionShrinkRequest) SetProjectId(v int64) *CreateCompositeBizConditionShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateCompositeBizConditionShrinkRequest) Validate() error {
	return dara.Validate(s)
}
