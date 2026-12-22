// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEnumDimTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *UpdateEnumDimTableRequestCommand) *UpdateEnumDimTableRequest
	GetCommand() *UpdateEnumDimTableRequestCommand
	SetModelId(v int64) *UpdateEnumDimTableRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *UpdateEnumDimTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateEnumDimTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateEnumDimTableRequest
	GetProjectId() *int64
}

type UpdateEnumDimTableRequest struct {
	// Required. Pass this parameter as a JSON object. Specify at least one field to be modified. Fields that are not passed retain their original values. Example: {"EnumValues":[{"Value":"1","Description":"Valid"},{"Value":"0","Description":"Invalid"}]}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	Command *UpdateEnumDimTableRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
	// Required. The ModelId of the enumeration dimension table. You can obtain this value from the DIM row in the response of CreateDimTable or ListLogicalTables. This parameter is only applicable to ENUM_DIM.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223501
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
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
	// Required. The positive integer ID of the target project. In basic mode, operations are performed in the production environment. In standard mode, operations are performed in the development environment. You do not need to pass the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdateEnumDimTableRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateEnumDimTableRequest) GoString() string {
	return s.String()
}

func (s *UpdateEnumDimTableRequest) GetCommand() *UpdateEnumDimTableRequestCommand {
	return s.Command
}

func (s *UpdateEnumDimTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *UpdateEnumDimTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateEnumDimTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateEnumDimTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateEnumDimTableRequest) SetCommand(v *UpdateEnumDimTableRequestCommand) *UpdateEnumDimTableRequest {
	s.Command = v
	return s
}

func (s *UpdateEnumDimTableRequest) SetModelId(v int64) *UpdateEnumDimTableRequest {
	s.ModelId = &v
	return s
}

func (s *UpdateEnumDimTableRequest) SetOpTenantId(v int64) *UpdateEnumDimTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateEnumDimTableRequest) SetOpUserId(v string) *UpdateEnumDimTableRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateEnumDimTableRequest) SetProjectId(v int64) *UpdateEnumDimTableRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateEnumDimTableRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateEnumDimTableRequestCommand struct {
	// Optional. The business meaning. If omitted, the current description is retained. You can pass an empty string to clear it. Maximum length: 1,000 characters.
	//
	// example:
	//
	// c21c3ac0a update
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Optional. The new Chinese name. If you only modify the Chinese name, you must still retain other required parameters. Maximum length: 128 characters.
	//
	// example:
	//
	// 更新c21c3ac0ae
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Optional. If omitted, the original values are retained. If passed, it must be non-empty and contain all values to be retained. Values not listed will be removed. Each item contains Value and Description, for example, [{"Value":"1","Description":"Valid"}].
	EnumValues []*UpdateEnumDimTableRequestCommandEnumValues `json:"EnumValues,omitempty" xml:"EnumValues,omitempty" type:"Repeated"`
}

func (s UpdateEnumDimTableRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s UpdateEnumDimTableRequestCommand) GoString() string {
	return s.String()
}

func (s *UpdateEnumDimTableRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *UpdateEnumDimTableRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateEnumDimTableRequestCommand) GetEnumValues() []*UpdateEnumDimTableRequestCommandEnumValues {
	return s.EnumValues
}

func (s *UpdateEnumDimTableRequestCommand) SetDescription(v string) *UpdateEnumDimTableRequestCommand {
	s.Description = &v
	return s
}

func (s *UpdateEnumDimTableRequestCommand) SetDisplayName(v string) *UpdateEnumDimTableRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *UpdateEnumDimTableRequestCommand) SetEnumValues(v []*UpdateEnumDimTableRequestCommandEnumValues) *UpdateEnumDimTableRequestCommand {
	s.EnumValues = v
	return s
}

func (s *UpdateEnumDimTableRequestCommand) Validate() error {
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

type UpdateEnumDimTableRequestCommandEnumValues struct {
	// Required. The non-empty business meaning of the current enumeration value, such as "Paid". Fill this in separately from the description of the dimension itself.
	//
	// This parameter is required.
	//
	// example:
	//
	// Value A
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Required. A non-empty and unique string for the enumeration value, such as "1". When updating the description of an existing value, retain the original Value.
	//
	// This parameter is required.
	//
	// example:
	//
	// A
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s UpdateEnumDimTableRequestCommandEnumValues) String() string {
	return dara.Prettify(s)
}

func (s UpdateEnumDimTableRequestCommandEnumValues) GoString() string {
	return s.String()
}

func (s *UpdateEnumDimTableRequestCommandEnumValues) GetDescription() *string {
	return s.Description
}

func (s *UpdateEnumDimTableRequestCommandEnumValues) GetValue() *string {
	return s.Value
}

func (s *UpdateEnumDimTableRequestCommandEnumValues) SetDescription(v string) *UpdateEnumDimTableRequestCommandEnumValues {
	s.Description = &v
	return s
}

func (s *UpdateEnumDimTableRequestCommandEnumValues) SetValue(v string) *UpdateEnumDimTableRequestCommandEnumValues {
	s.Value = &v
	return s
}

func (s *UpdateEnumDimTableRequestCommandEnumValues) Validate() error {
	return dara.Validate(s)
}
