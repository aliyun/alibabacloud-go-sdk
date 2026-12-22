// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFactTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *CreateFactTableRequestCommand) *CreateFactTableRequest
	GetCommand() *CreateFactTableRequestCommand
	SetOpTenantId(v int64) *CreateFactTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateFactTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateFactTableRequest
	GetProjectId() *int64
}

type CreateFactTableRequest struct {
	// Required. Pass this parameter as a JSON object. Example: {"BizProcessId":202,"Name":"fct_payment","DisplayName":"Payment fact table","PeriodType":"DAY"}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	Command *CreateFactTableRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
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

func (s CreateFactTableRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateFactTableRequest) GoString() string {
	return s.String()
}

func (s *CreateFactTableRequest) GetCommand() *CreateFactTableRequestCommand {
	return s.Command
}

func (s *CreateFactTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateFactTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateFactTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateFactTableRequest) SetCommand(v *CreateFactTableRequestCommand) *CreateFactTableRequest {
	s.Command = v
	return s
}

func (s *CreateFactTableRequest) SetOpTenantId(v int64) *CreateFactTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateFactTableRequest) SetOpUserId(v string) *CreateFactTableRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateFactTableRequest) SetProjectId(v int64) *CreateFactTableRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateFactTableRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateFactTableRequestCommand struct {
	// Required. The ID of a single online event, snapshot, or process business activity in the current business unit. Combining multiple business activities to create a multi-transaction fact table is not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223386
	BizProcessId *int64 `json:"BizProcessId,omitempty" xml:"BizProcessId,omitempty"`
	// Optional. The business meaning of the fact table.
	//
	// example:
	//
	// c21c3ac0af
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Required. The non-empty Chinese name. This name is displayed in the product console and used for name-based searches.
	//
	// This parameter is required.
	//
	// example:
	//
	// 联调c21c3ac0af
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Required. The full English name. Follow the table naming conventions of the target project and include the required prefixes to avoid name conflicts with existing tables.
	//
	// This parameter is required.
	//
	// example:
	//
	// fct_c21c3ac0af
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Required. The time granularity. For event and snapshot tables, valid values are DAY, HOUR, and MINUTE. For process tables, only DAY is supported. AnalyticDB for PostgreSQL, OushuDB, and GaussDB support only DAY. SelectDB and Doris do not support MINUTE.
	//
	// This parameter is required.
	//
	// example:
	//
	// DAY
	PeriodType *string `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
}

func (s CreateFactTableRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s CreateFactTableRequestCommand) GoString() string {
	return s.String()
}

func (s *CreateFactTableRequestCommand) GetBizProcessId() *int64 {
	return s.BizProcessId
}

func (s *CreateFactTableRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *CreateFactTableRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateFactTableRequestCommand) GetName() *string {
	return s.Name
}

func (s *CreateFactTableRequestCommand) GetPeriodType() *string {
	return s.PeriodType
}

func (s *CreateFactTableRequestCommand) SetBizProcessId(v int64) *CreateFactTableRequestCommand {
	s.BizProcessId = &v
	return s
}

func (s *CreateFactTableRequestCommand) SetDescription(v string) *CreateFactTableRequestCommand {
	s.Description = &v
	return s
}

func (s *CreateFactTableRequestCommand) SetDisplayName(v string) *CreateFactTableRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *CreateFactTableRequestCommand) SetName(v string) *CreateFactTableRequestCommand {
	s.Name = &v
	return s
}

func (s *CreateFactTableRequestCommand) SetPeriodType(v string) *CreateFactTableRequestCommand {
	s.PeriodType = &v
	return s
}

func (s *CreateFactTableRequestCommand) Validate() error {
	return dara.Validate(s)
}
