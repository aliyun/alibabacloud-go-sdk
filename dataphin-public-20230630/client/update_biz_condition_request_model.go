// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateBizConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizConditionId(v int64) *UpdateBizConditionRequest
	GetBizConditionId() *int64
	SetCommand(v *UpdateBizConditionRequestCommand) *UpdateBizConditionRequest
	GetCommand() *UpdateBizConditionRequestCommand
	SetOpTenantId(v int64) *UpdateBizConditionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateBizConditionRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateBizConditionRequest
	GetProjectId() *int64
}

type UpdateBizConditionRequest struct {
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
	Command *UpdateBizConditionRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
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

func (s UpdateBizConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateBizConditionRequest) GoString() string {
	return s.String()
}

func (s *UpdateBizConditionRequest) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *UpdateBizConditionRequest) GetCommand() *UpdateBizConditionRequestCommand {
	return s.Command
}

func (s *UpdateBizConditionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateBizConditionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateBizConditionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateBizConditionRequest) SetBizConditionId(v int64) *UpdateBizConditionRequest {
	s.BizConditionId = &v
	return s
}

func (s *UpdateBizConditionRequest) SetCommand(v *UpdateBizConditionRequestCommand) *UpdateBizConditionRequest {
	s.Command = v
	return s
}

func (s *UpdateBizConditionRequest) SetOpTenantId(v int64) *UpdateBizConditionRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateBizConditionRequest) SetOpUserId(v string) *UpdateBizConditionRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateBizConditionRequest) SetProjectId(v int64) *UpdateBizConditionRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateBizConditionRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateBizConditionRequestCommand struct {
	// Required. The ID of the published business object or business activity in the current business unit. You must pass the original ID even if you only modify the description. You can switch entities only in the DRAFT state. When switching, you must pass the complete Logics.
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
	// c21c3ac0ax
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Optional. The new Chinese name. You must retain other required parameters even if you only modify the Chinese name.
	//
	// example:
	//
	// 编辑c21c3ac0ax
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Optional. If omitted, the current logic is retained. If provided, it must be non-empty and fully replace the logic for each time period. Configure each time period only once. Only full-time filter logic is supported. Segmented logic is not supported.
	Logics []*UpdateBizConditionRequestCommandLogics `json:"Logics,omitempty" xml:"Logics,omitempty" type:"Repeated"`
}

func (s UpdateBizConditionRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s UpdateBizConditionRequestCommand) GoString() string {
	return s.String()
}

func (s *UpdateBizConditionRequestCommand) GetBizEntityId() *int64 {
	return s.BizEntityId
}

func (s *UpdateBizConditionRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *UpdateBizConditionRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateBizConditionRequestCommand) GetLogics() []*UpdateBizConditionRequestCommandLogics {
	return s.Logics
}

func (s *UpdateBizConditionRequestCommand) SetBizEntityId(v int64) *UpdateBizConditionRequestCommand {
	s.BizEntityId = &v
	return s
}

func (s *UpdateBizConditionRequestCommand) SetDescription(v string) *UpdateBizConditionRequestCommand {
	s.Description = &v
	return s
}

func (s *UpdateBizConditionRequestCommand) SetDisplayName(v string) *UpdateBizConditionRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *UpdateBizConditionRequestCommand) SetLogics(v []*UpdateBizConditionRequestCommandLogics) *UpdateBizConditionRequestCommand {
	s.Logics = v
	return s
}

func (s *UpdateBizConditionRequestCommand) Validate() error {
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

type UpdateBizConditionRequestCommandLogics struct {
	// Required. The filter expression based on the source field of this item, such as pay_status = 1. Do not include WHERE or a complete SELECT statement.
	//
	// This parameter is required.
	//
	// example:
	//
	// rpc_amount > 10
	Expression *string `json:"Expression,omitempty" xml:"Expression,omitempty"`
	// Required. For a business object, select its associated dimension table. For a business activity, select its associated fact table. Pass the ID of a submitted logical table that you have permissions to view. Configure one logic for each time period. Streaming tables are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
}

func (s UpdateBizConditionRequestCommandLogics) String() string {
	return dara.Prettify(s)
}

func (s UpdateBizConditionRequestCommandLogics) GoString() string {
	return s.String()
}

func (s *UpdateBizConditionRequestCommandLogics) GetExpression() *string {
	return s.Expression
}

func (s *UpdateBizConditionRequestCommandLogics) GetModelId() *int64 {
	return s.ModelId
}

func (s *UpdateBizConditionRequestCommandLogics) SetExpression(v string) *UpdateBizConditionRequestCommandLogics {
	s.Expression = &v
	return s
}

func (s *UpdateBizConditionRequestCommandLogics) SetModelId(v int64) *UpdateBizConditionRequestCommandLogics {
	s.ModelId = &v
	return s
}

func (s *UpdateBizConditionRequestCommandLogics) Validate() error {
	return dara.Validate(s)
}
