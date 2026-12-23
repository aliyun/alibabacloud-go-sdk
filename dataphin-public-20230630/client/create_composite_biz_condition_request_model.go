// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCompositeBizConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *CreateCompositeBizConditionRequestCommand) *CreateCompositeBizConditionRequest
	GetCommand() *CreateCompositeBizConditionRequestCommand
	SetOpTenantId(v int64) *CreateCompositeBizConditionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateCompositeBizConditionRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateCompositeBizConditionRequest
	GetProjectId() *int64
}

type CreateCompositeBizConditionRequest struct {
	// Required. Pass this parameter as a JSON object. Example: {"Name":"paid_online","DisplayName":"Paid online","BizEntityId":202,"Expression":"is_paid AND is_online"}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	Command *CreateCompositeBizConditionRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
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

func (s CreateCompositeBizConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCompositeBizConditionRequest) GoString() string {
	return s.String()
}

func (s *CreateCompositeBizConditionRequest) GetCommand() *CreateCompositeBizConditionRequestCommand {
	return s.Command
}

func (s *CreateCompositeBizConditionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateCompositeBizConditionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateCompositeBizConditionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateCompositeBizConditionRequest) SetCommand(v *CreateCompositeBizConditionRequestCommand) *CreateCompositeBizConditionRequest {
	s.Command = v
	return s
}

func (s *CreateCompositeBizConditionRequest) SetOpTenantId(v int64) *CreateCompositeBizConditionRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateCompositeBizConditionRequest) SetOpUserId(v string) *CreateCompositeBizConditionRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateCompositeBizConditionRequest) SetProjectId(v int64) *CreateCompositeBizConditionRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateCompositeBizConditionRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCompositeBizConditionRequestCommand struct {
	// Required. The ID of the online business object or business activity in the current business unit. All conditions referenced in the expression must belong to this entity.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223386
	BizEntityId *int64 `json:"BizEntityId,omitempty" xml:"BizEntityId,omitempty"`
	// Optional. The business meaning of the condition.
	//
	// example:
	//
	// c21c3ac0az
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Required. A non-empty Chinese name used for display in the product console and for name-based searches.
	//
	// This parameter is required.
	//
	// example:
	//
	// Integration test c21c3ac0az
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Required. At least two unique, submitted condition English names that belong to the same entity, separated by spaces. Use only AND or only OR, such as is_paid AND is_online. Names are limited to 1 to 64 letters, digits, and underscores, and are case-insensitive. Do not mix operators, use parentheses, use NOT, or reference the condition itself. All conditions must share exactly one set of common source tables and timeliness.
	//
	// This parameter is required.
	//
	// example:
	//
	// c21c3ac0ax AND c21c3ac0ay
	Expression *string `json:"Expression,omitempty" xml:"Expression,omitempty"`
	// Required. The complete English name. Use a unique English name that complies with naming conventions. The English name is used for subsequent expression references.
	//
	// This parameter is required.
	//
	// example:
	//
	// c21c3ac0az
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateCompositeBizConditionRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s CreateCompositeBizConditionRequestCommand) GoString() string {
	return s.String()
}

func (s *CreateCompositeBizConditionRequestCommand) GetBizEntityId() *int64 {
	return s.BizEntityId
}

func (s *CreateCompositeBizConditionRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *CreateCompositeBizConditionRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateCompositeBizConditionRequestCommand) GetExpression() *string {
	return s.Expression
}

func (s *CreateCompositeBizConditionRequestCommand) GetName() *string {
	return s.Name
}

func (s *CreateCompositeBizConditionRequestCommand) SetBizEntityId(v int64) *CreateCompositeBizConditionRequestCommand {
	s.BizEntityId = &v
	return s
}

func (s *CreateCompositeBizConditionRequestCommand) SetDescription(v string) *CreateCompositeBizConditionRequestCommand {
	s.Description = &v
	return s
}

func (s *CreateCompositeBizConditionRequestCommand) SetDisplayName(v string) *CreateCompositeBizConditionRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *CreateCompositeBizConditionRequestCommand) SetExpression(v string) *CreateCompositeBizConditionRequestCommand {
	s.Expression = &v
	return s
}

func (s *CreateCompositeBizConditionRequestCommand) SetName(v string) *CreateCompositeBizConditionRequestCommand {
	s.Name = &v
	return s
}

func (s *CreateCompositeBizConditionRequestCommand) Validate() error {
	return dara.Validate(s)
}
