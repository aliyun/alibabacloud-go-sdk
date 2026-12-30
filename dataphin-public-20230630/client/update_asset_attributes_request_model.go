// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAssetAttributesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *UpdateAssetAttributesRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateAssetAttributesRequest
	GetOpUserId() *string
	SetUpdateCommand(v *UpdateAssetAttributesRequestUpdateCommand) *UpdateAssetAttributesRequest
	GetUpdateCommand() *UpdateAssetAttributesRequestUpdateCommand
}

type UpdateAssetAttributesRequest struct {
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
	// The update command.
	//
	// This parameter is required.
	UpdateCommand *UpdateAssetAttributesRequestUpdateCommand `json:"UpdateCommand,omitempty" xml:"UpdateCommand,omitempty" type:"Struct"`
}

func (s UpdateAssetAttributesRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetAttributesRequest) GoString() string {
	return s.String()
}

func (s *UpdateAssetAttributesRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateAssetAttributesRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateAssetAttributesRequest) GetUpdateCommand() *UpdateAssetAttributesRequestUpdateCommand {
	return s.UpdateCommand
}

func (s *UpdateAssetAttributesRequest) SetOpTenantId(v int64) *UpdateAssetAttributesRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateAssetAttributesRequest) SetOpUserId(v string) *UpdateAssetAttributesRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateAssetAttributesRequest) SetUpdateCommand(v *UpdateAssetAttributesRequestUpdateCommand) *UpdateAssetAttributesRequest {
	s.UpdateCommand = v
	return s
}

func (s *UpdateAssetAttributesRequest) Validate() error {
	if s.UpdateCommand != nil {
		if err := s.UpdateCommand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAssetAttributesRequestUpdateCommand struct {
	// The list of asset attributes to update. You can update up to 50 assets at a time.
	//
	// This parameter is required.
	AssetAttributeUpdateList []*UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateList `json:"AssetAttributeUpdateList,omitempty" xml:"AssetAttributeUpdateList,omitempty" type:"Repeated"`
}

func (s UpdateAssetAttributesRequestUpdateCommand) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetAttributesRequestUpdateCommand) GoString() string {
	return s.String()
}

func (s *UpdateAssetAttributesRequestUpdateCommand) GetAssetAttributeUpdateList() []*UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateList {
	return s.AssetAttributeUpdateList
}

func (s *UpdateAssetAttributesRequestUpdateCommand) SetAssetAttributeUpdateList(v []*UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateList) *UpdateAssetAttributesRequestUpdateCommand {
	s.AssetAttributeUpdateList = v
	return s
}

func (s *UpdateAssetAttributesRequestUpdateCommand) Validate() error {
	if s.AssetAttributeUpdateList != nil {
		for _, item := range s.AssetAttributeUpdateList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateList struct {
	// The list of attributes to update. The same attribute code cannot be repeated. Asset and profiling report attributes are configured separately. When you modify one group, you must pass the scope options for that group. The unmodified group retains its original values.
	//
	// This parameter is required.
	AttributeList []*UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateListAttributeList `json:"AttributeList,omitempty" xml:"AttributeList,omitempty" type:"Repeated"`
	// The globally unique identifier (GUID) of the asset. You can obtain the GUID by calling operations such as ListCatalogAssets and GetTableColumnByTableGuids.
	//
	// This parameter is required.
	//
	// example:
	//
	// odps.project_a.table_orders
	Guid *string `json:"Guid,omitempty" xml:"Guid,omitempty"`
}

func (s UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateList) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateList) GoString() string {
	return s.String()
}

func (s *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateList) GetAttributeList() []*UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateListAttributeList {
	return s.AttributeList
}

func (s *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateList) GetGuid() *string {
	return s.Guid
}

func (s *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateList) SetAttributeList(v []*UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateListAttributeList) *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateList {
	s.AttributeList = v
	return s
}

func (s *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateList) SetGuid(v string) *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateList {
	s.Guid = &v
	return s
}

func (s *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateList) Validate() error {
	if s.AttributeList != nil {
		for _, item := range s.AttributeList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateListAttributeList struct {
	// The attribute code. The code is case-sensitive. You can query common attributes by calling GetAssetTypeAttributeCodes. The codes for the asset visibility scope options, user IDs, and user group IDs are shelve_view_scope_type, shelve_view_scope_user_ids, and shelve_view_scope_user_groups. The codes for the data profiling report visibility scope are profiling_report_view_scope_type, profiling_report_view_scope_user_ids, and profiling_report_view_scope_user_groups. The attribute code must match the AttributeCode returned by GetAssetTypeAttributeCodes.
	//
	// This parameter is required.
	//
	// example:
	//
	// data_level
	AttributeCode *string `json:"AttributeCode,omitempty" xml:"AttributeCode,omitempty"`
	// The list of attribute values. Pass values for common attributes according to the original rules. Pass only one value for scope options. Both assets and reports support ALL_USERS_CAN_VIEW (visible to all users) and PART_USERS_CAN_VIEW (visible to some users). Only assets support PART_USERS_CAN_NOT_VIEW (invisible to some users). Only reports support ALL_USERS_CAN_NOT_VIEW (invisible to all users). The list for each group is replaced as a whole. Omitting the user or user group list is equivalent to passing an empty array [], which clears the corresponding list. For the partial users option, you must specify at least one user or user group, with a maximum of 500 items in total for each group. The all users option does not allow a non-empty list. For single-value attributes, pass one element. For multi-value attributes, you can pass multiple elements. Pass an empty array [] to clear the attribute value.
	//
	// This parameter is required.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateListAttributeList) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateListAttributeList) GoString() string {
	return s.String()
}

func (s *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateListAttributeList) GetAttributeCode() *string {
	return s.AttributeCode
}

func (s *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateListAttributeList) GetValues() []*string {
	return s.Values
}

func (s *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateListAttributeList) SetAttributeCode(v string) *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateListAttributeList {
	s.AttributeCode = &v
	return s
}

func (s *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateListAttributeList) SetValues(v []*string) *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateListAttributeList {
	s.Values = v
	return s
}

func (s *UpdateAssetAttributesRequestUpdateCommandAssetAttributeUpdateListAttributeList) Validate() error {
	return dara.Validate(s)
}
