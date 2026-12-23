// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBizConditionShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *CreateBizConditionShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *CreateBizConditionShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateBizConditionShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateBizConditionShrinkRequest
	GetProjectId() *int64
}

type CreateBizConditionShrinkRequest struct {
	// Required. Pass the parameters as a JSON object. Example: {"Name":"is_paid","DisplayName":"Paid","BizEntityId":202,"Logics":[{"ModelId":301,"Expression":"pay_status = 1"}]}. Replace the IDs, names, and expressions in the example with actual values.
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
	// The operator user ID.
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

func (s CreateBizConditionShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateBizConditionShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateBizConditionShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *CreateBizConditionShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateBizConditionShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateBizConditionShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateBizConditionShrinkRequest) SetCommandShrink(v string) *CreateBizConditionShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *CreateBizConditionShrinkRequest) SetOpTenantId(v int64) *CreateBizConditionShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateBizConditionShrinkRequest) SetOpUserId(v string) *CreateBizConditionShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateBizConditionShrinkRequest) SetProjectId(v int64) *CreateBizConditionShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateBizConditionShrinkRequest) Validate() error {
	return dara.Validate(s)
}
