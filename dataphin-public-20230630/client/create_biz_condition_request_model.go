// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBizConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *CreateBizConditionRequestCommand) *CreateBizConditionRequest
	GetCommand() *CreateBizConditionRequestCommand
	SetOpTenantId(v int64) *CreateBizConditionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateBizConditionRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateBizConditionRequest
	GetProjectId() *int64
}

type CreateBizConditionRequest struct {
	// Required. Pass the parameters as a JSON object. Example: {"Name":"is_paid","DisplayName":"Paid","BizEntityId":202,"Logics":[{"ModelId":301,"Expression":"pay_status = 1"}]}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	Command *CreateBizConditionRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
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

func (s CreateBizConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateBizConditionRequest) GoString() string {
	return s.String()
}

func (s *CreateBizConditionRequest) GetCommand() *CreateBizConditionRequestCommand {
	return s.Command
}

func (s *CreateBizConditionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateBizConditionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateBizConditionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateBizConditionRequest) SetCommand(v *CreateBizConditionRequestCommand) *CreateBizConditionRequest {
	s.Command = v
	return s
}

func (s *CreateBizConditionRequest) SetOpTenantId(v int64) *CreateBizConditionRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateBizConditionRequest) SetOpUserId(v string) *CreateBizConditionRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateBizConditionRequest) SetProjectId(v int64) *CreateBizConditionRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateBizConditionRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateBizConditionRequestCommand struct {
	// Required. The ID of the online business object or business activity in the current business unit. When a business object is selected, a dimension table is used. When a business activity is selected, a fact table is used.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223386
	BizEntityId *int64 `json:"BizEntityId,omitempty" xml:"BizEntityId,omitempty"`
	// Optional. The business description.
	//
	// example:
	//
	// c21c3ac0ax
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Required. The non-empty Chinese name. It is displayed in the product console and used for name-based searches.
	//
	// This parameter is required.
	//
	// example:
	//
	// Integration testing c21c3ac0ax
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Required. A non-empty array. Configure each timeliness only once. Only full-time filtering logic is supported. Segmented logic is not supported.
	//
	// This parameter is required.
	Logics []*CreateBizConditionRequestCommandLogics `json:"Logics,omitempty" xml:"Logics,omitempty" type:"Repeated"`
	// Required. The complete English name. Use a unique English name that complies with naming conventions. The English name is used for reference in subsequent expressions.
	//
	// This parameter is required.
	//
	// example:
	//
	// c21c3ac0ax
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateBizConditionRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s CreateBizConditionRequestCommand) GoString() string {
	return s.String()
}

func (s *CreateBizConditionRequestCommand) GetBizEntityId() *int64 {
	return s.BizEntityId
}

func (s *CreateBizConditionRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *CreateBizConditionRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateBizConditionRequestCommand) GetLogics() []*CreateBizConditionRequestCommandLogics {
	return s.Logics
}

func (s *CreateBizConditionRequestCommand) GetName() *string {
	return s.Name
}

func (s *CreateBizConditionRequestCommand) SetBizEntityId(v int64) *CreateBizConditionRequestCommand {
	s.BizEntityId = &v
	return s
}

func (s *CreateBizConditionRequestCommand) SetDescription(v string) *CreateBizConditionRequestCommand {
	s.Description = &v
	return s
}

func (s *CreateBizConditionRequestCommand) SetDisplayName(v string) *CreateBizConditionRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *CreateBizConditionRequestCommand) SetLogics(v []*CreateBizConditionRequestCommandLogics) *CreateBizConditionRequestCommand {
	s.Logics = v
	return s
}

func (s *CreateBizConditionRequestCommand) SetName(v string) *CreateBizConditionRequestCommand {
	s.Name = &v
	return s
}

func (s *CreateBizConditionRequestCommand) Validate() error {
	if s.Logics != nil {
		for _, item := range s.Logics {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateBizConditionRequestCommandLogics struct {
	// Required. The filter expression based on the source fields of this item, such as pay_status = 1. Do not include WHERE or a complete SELECT statement.
	//
	// This parameter is required.
	//
	// example:
	//
	// rpc_amount > 0
	Expression *string `json:"Expression,omitempty" xml:"Expression,omitempty"`
	// Required. For a business object, select its associated dimension table. For a business activity, select its associated fact table. Pass the ID of a submitted logical table that you have permissions to view. Configure one logic for each timeliness. Streaming tables are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
}

func (s CreateBizConditionRequestCommandLogics) String() string {
	return dara.Prettify(s)
}

func (s CreateBizConditionRequestCommandLogics) GoString() string {
	return s.String()
}

func (s *CreateBizConditionRequestCommandLogics) GetExpression() *string {
	return s.Expression
}

func (s *CreateBizConditionRequestCommandLogics) GetModelId() *int64 {
	return s.ModelId
}

func (s *CreateBizConditionRequestCommandLogics) SetExpression(v string) *CreateBizConditionRequestCommandLogics {
	s.Expression = &v
	return s
}

func (s *CreateBizConditionRequestCommandLogics) SetModelId(v int64) *CreateBizConditionRequestCommandLogics {
	s.ModelId = &v
	return s
}

func (s *CreateBizConditionRequestCommandLogics) Validate() error {
	return dara.Validate(s)
}
