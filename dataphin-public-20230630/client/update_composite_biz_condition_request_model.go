// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCompositeBizConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizConditionId(v int64) *UpdateCompositeBizConditionRequest
	GetBizConditionId() *int64
	SetCommand(v *UpdateCompositeBizConditionRequestCommand) *UpdateCompositeBizConditionRequest
	GetCommand() *UpdateCompositeBizConditionRequestCommand
	SetOpTenantId(v int64) *UpdateCompositeBizConditionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateCompositeBizConditionRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateCompositeBizConditionRequest
	GetProjectId() *int64
}

type UpdateCompositeBizConditionRequest struct {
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
	Command *UpdateCompositeBizConditionRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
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

func (s UpdateCompositeBizConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCompositeBizConditionRequest) GoString() string {
	return s.String()
}

func (s *UpdateCompositeBizConditionRequest) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *UpdateCompositeBizConditionRequest) GetCommand() *UpdateCompositeBizConditionRequestCommand {
	return s.Command
}

func (s *UpdateCompositeBizConditionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateCompositeBizConditionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateCompositeBizConditionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateCompositeBizConditionRequest) SetBizConditionId(v int64) *UpdateCompositeBizConditionRequest {
	s.BizConditionId = &v
	return s
}

func (s *UpdateCompositeBizConditionRequest) SetCommand(v *UpdateCompositeBizConditionRequestCommand) *UpdateCompositeBizConditionRequest {
	s.Command = v
	return s
}

func (s *UpdateCompositeBizConditionRequest) SetOpTenantId(v int64) *UpdateCompositeBizConditionRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateCompositeBizConditionRequest) SetOpUserId(v string) *UpdateCompositeBizConditionRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateCompositeBizConditionRequest) SetProjectId(v int64) *UpdateCompositeBizConditionRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateCompositeBizConditionRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateCompositeBizConditionRequestCommand struct {
	// Required. The ID of the online business object or business activity in the current business unit. You must pass the original ID even if you only modify the description. You can switch entities only when the status is DRAFT. When switching, you must also pass a new Expression.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223386
	BizEntityId *int64 `json:"BizEntityId,omitempty" xml:"BizEntityId,omitempty"`
	// Optional. The business meaning. If omitted, the current description is retained.
	//
	// example:
	//
	// c21c3ac0az
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Optional. The new Chinese name. If you only modify the Chinese name, you must still retain other required parameters.
	//
	// example:
	//
	// Edit c21c3ac0az
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Optional when modifying only basic information. Required when switching business entities. Specify at least two submitted, unique English names of conditions that belong to the same entity, separated by spaces. Use only AND or only OR, such as is_paid AND is_online. Each name must be 1 to 64 characters in length and can contain only letters, digits, and underscores. It is case-insensitive. Do not mix operators, use parentheses, use NOT, or reference the condition itself. All conditions must have exactly one set of common source tables and validity periods.
	//
	// example:
	//
	// c21c3ac0ax OR c21c3ac0ay
	Expression *string `json:"Expression,omitempty" xml:"Expression,omitempty"`
}

func (s UpdateCompositeBizConditionRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s UpdateCompositeBizConditionRequestCommand) GoString() string {
	return s.String()
}

func (s *UpdateCompositeBizConditionRequestCommand) GetBizEntityId() *int64 {
	return s.BizEntityId
}

func (s *UpdateCompositeBizConditionRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *UpdateCompositeBizConditionRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateCompositeBizConditionRequestCommand) GetExpression() *string {
	return s.Expression
}

func (s *UpdateCompositeBizConditionRequestCommand) SetBizEntityId(v int64) *UpdateCompositeBizConditionRequestCommand {
	s.BizEntityId = &v
	return s
}

func (s *UpdateCompositeBizConditionRequestCommand) SetDescription(v string) *UpdateCompositeBizConditionRequestCommand {
	s.Description = &v
	return s
}

func (s *UpdateCompositeBizConditionRequestCommand) SetDisplayName(v string) *UpdateCompositeBizConditionRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *UpdateCompositeBizConditionRequestCommand) SetExpression(v string) *UpdateCompositeBizConditionRequestCommand {
	s.Expression = &v
	return s
}

func (s *UpdateCompositeBizConditionRequestCommand) Validate() error {
	return dara.Validate(s)
}
