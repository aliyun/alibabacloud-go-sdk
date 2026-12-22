// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDimTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *CreateDimTableRequestCommand) *CreateDimTableRequest
	GetCommand() *CreateDimTableRequestCommand
	SetOpTenantId(v int64) *CreateDimTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateDimTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateDimTableRequest
	GetProjectId() *int64
}

type CreateDimTableRequest struct {
	// Required. Pass as a JSON object. Example: {"BizObjectId":101,"Name":"dim_customer","DisplayName":"Customer Dimension","PeriodType":"DAY"}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	Command *CreateDimTableRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operator ID.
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

func (s CreateDimTableRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDimTableRequest) GoString() string {
	return s.String()
}

func (s *CreateDimTableRequest) GetCommand() *CreateDimTableRequestCommand {
	return s.Command
}

func (s *CreateDimTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateDimTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateDimTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateDimTableRequest) SetCommand(v *CreateDimTableRequestCommand) *CreateDimTableRequest {
	s.Command = v
	return s
}

func (s *CreateDimTableRequest) SetOpTenantId(v int64) *CreateDimTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateDimTableRequest) SetOpUserId(v string) *CreateDimTableRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateDimTableRequest) SetProjectId(v int64) *CreateDimTableRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateDimTableRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateDimTableRequestCommand struct {
	// Required. The ID of an online common, enumeration, or virtual business object in the current business unit. Do not pass a dimension table ID or a hierarchical business object.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223387
	BizObjectId *int64 `json:"BizObjectId,omitempty" xml:"BizObjectId,omitempty"`
	// Optional. The business meaning.
	//
	// example:
	//
	// c21c3ac0an
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Required. A non-empty Chinese name used for display in the product interface and search by name.
	//
	// This parameter is required.
	//
	// example:
	//
	// 联调c21c3ac0an
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Required and non-empty for enumeration dimensions. Omit this parameter for common and virtual dimensions. Do not pass a non-empty list. Each item contains Value and Description. Example: [{"Value":"1","Description":"Valid"}].
	EnumValues []*CreateDimTableRequestCommandEnumValues `json:"EnumValues,omitempty" xml:"EnumValues,omitempty" type:"Repeated"`
	// Required. The complete English name. Use the table naming conventions of the destination project, include the required prefixes, and avoid duplicating existing table names.
	//
	// This parameter is required.
	//
	// example:
	//
	// dim_c21c3ac0an
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Required for common dimensions. Valid values: DAY, HOUR, and MINUTE. The actual valid values depend on the project settings. Enumeration and virtual dimensions only use DAY. We recommend that you omit this parameter for enumeration and virtual dimensions. Default value: DAY.
	//
	// example:
	//
	// DAY
	PeriodType *string `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
}

func (s CreateDimTableRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s CreateDimTableRequestCommand) GoString() string {
	return s.String()
}

func (s *CreateDimTableRequestCommand) GetBizObjectId() *int64 {
	return s.BizObjectId
}

func (s *CreateDimTableRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *CreateDimTableRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateDimTableRequestCommand) GetEnumValues() []*CreateDimTableRequestCommandEnumValues {
	return s.EnumValues
}

func (s *CreateDimTableRequestCommand) GetName() *string {
	return s.Name
}

func (s *CreateDimTableRequestCommand) GetPeriodType() *string {
	return s.PeriodType
}

func (s *CreateDimTableRequestCommand) SetBizObjectId(v int64) *CreateDimTableRequestCommand {
	s.BizObjectId = &v
	return s
}

func (s *CreateDimTableRequestCommand) SetDescription(v string) *CreateDimTableRequestCommand {
	s.Description = &v
	return s
}

func (s *CreateDimTableRequestCommand) SetDisplayName(v string) *CreateDimTableRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *CreateDimTableRequestCommand) SetEnumValues(v []*CreateDimTableRequestCommandEnumValues) *CreateDimTableRequestCommand {
	s.EnumValues = v
	return s
}

func (s *CreateDimTableRequestCommand) SetName(v string) *CreateDimTableRequestCommand {
	s.Name = &v
	return s
}

func (s *CreateDimTableRequestCommand) SetPeriodType(v string) *CreateDimTableRequestCommand {
	s.PeriodType = &v
	return s
}

func (s *CreateDimTableRequestCommand) Validate() error {
	if s.EnumValues != nil {
		for _, item := range s.EnumValues {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateDimTableRequestCommandEnumValues struct {
	// Required. The non-empty business meaning of the current enumeration value, such as "Paid". Enter this separately from the description of the dimension itself.
	//
	// This parameter is required.
	//
	// example:
	//
	// Value A
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Required. A non-empty and unique string for the enumeration value, such as "1". Retain the original Value when updating the description of an existing value.
	//
	// This parameter is required.
	//
	// example:
	//
	// A
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateDimTableRequestCommandEnumValues) String() string {
	return dara.Prettify(s)
}

func (s CreateDimTableRequestCommandEnumValues) GoString() string {
	return s.String()
}

func (s *CreateDimTableRequestCommandEnumValues) GetDescription() *string {
	return s.Description
}

func (s *CreateDimTableRequestCommandEnumValues) GetValue() *string {
	return s.Value
}

func (s *CreateDimTableRequestCommandEnumValues) SetDescription(v string) *CreateDimTableRequestCommandEnumValues {
	s.Description = &v
	return s
}

func (s *CreateDimTableRequestCommandEnumValues) SetValue(v string) *CreateDimTableRequestCommandEnumValues {
	s.Value = &v
	return s
}

func (s *CreateDimTableRequestCommandEnumValues) Validate() error {
	return dara.Validate(s)
}
