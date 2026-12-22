// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDimTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *UpdateDimTableRequestCommand) *UpdateDimTableRequest
	GetCommand() *UpdateDimTableRequestCommand
	SetModelId(v int64) *UpdateDimTableRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *UpdateDimTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateDimTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateDimTableRequest
	GetProjectId() *int64
}

type UpdateDimTableRequest struct {
	// Required. Pass as a JSON object. Specify at least one item to be modified. Unpassed fields retain their original values. Example: {"Description":"Basic customer information"}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	Command *UpdateDimTableRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
	// Required. The ModelId of the dimension table. You can obtain it from the DIM row in the response of CreateDimTable or ListLogicalTables.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223396
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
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
	// Required. The positive integer ID of the target project. In basic mode, operations are performed in the production environment. In standard mode, operations are performed in the development environment. You do not need to pass Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdateDimTableRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableRequest) GoString() string {
	return s.String()
}

func (s *UpdateDimTableRequest) GetCommand() *UpdateDimTableRequestCommand {
	return s.Command
}

func (s *UpdateDimTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *UpdateDimTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateDimTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateDimTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateDimTableRequest) SetCommand(v *UpdateDimTableRequestCommand) *UpdateDimTableRequest {
	s.Command = v
	return s
}

func (s *UpdateDimTableRequest) SetModelId(v int64) *UpdateDimTableRequest {
	s.ModelId = &v
	return s
}

func (s *UpdateDimTableRequest) SetOpTenantId(v int64) *UpdateDimTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateDimTableRequest) SetOpUserId(v string) *UpdateDimTableRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateDimTableRequest) SetProjectId(v int64) *UpdateDimTableRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateDimTableRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDimTableRequestCommand struct {
	// Optional. If omitted, the fields are retained. If passed, it must be a complete non-empty list, and omitted common fields will be deleted. Retain the ID, name, and type of the system partition. Non-partition and partition fields are numbered starting from 1 according to their relative order in the array. For common dimensions, you must pass the Id of the original primary key field. The system retains the primary key based on the Id, and you cannot change or add primary keys. Cannot be passed for virtual dimensions.
	Attributes []*UpdateDimTableRequestCommandAttributes `json:"Attributes,omitempty" xml:"Attributes,omitempty" type:"Repeated"`
	// Optional. The business meaning. If omitted, the current description is retained. You can pass an empty string to clear it. Maximum length: 1,000 characters.
	//
	// example:
	//
	// c21c3ac0a edit n
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Optional. The new Chinese name. If you only modify the Chinese name, you must still retain other required parameters. Maximum length: 128 characters.
	//
	// example:
	//
	// Integration testing c21c3ac0an
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Optional. Updates the existing schedule configuration as needed. Omitted sub-fields retain their original values. Do not specify this parameter for virtual dimensions.
	Schedule *UpdateDimTableRequestCommandSchedule `json:"Schedule,omitempty" xml:"Schedule,omitempty" type:"Struct"`
	// Optional. Omit to retain the existing value, or provide an array to replace all sources. An empty array clears all sources, and you must also clear source references in fields. If the array is not empty, specify the Primary property for each item and ensure exactly one is set to true. Do not specify this parameter for virtual dimensions.
	Sources []*UpdateDimTableRequestCommandSources `json:"Sources,omitempty" xml:"Sources,omitempty" type:"Repeated"`
}

func (s UpdateDimTableRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableRequestCommand) GoString() string {
	return s.String()
}

func (s *UpdateDimTableRequestCommand) GetAttributes() []*UpdateDimTableRequestCommandAttributes {
	return s.Attributes
}

func (s *UpdateDimTableRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *UpdateDimTableRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateDimTableRequestCommand) GetSchedule() *UpdateDimTableRequestCommandSchedule {
	return s.Schedule
}

func (s *UpdateDimTableRequestCommand) GetSources() []*UpdateDimTableRequestCommandSources {
	return s.Sources
}

func (s *UpdateDimTableRequestCommand) SetAttributes(v []*UpdateDimTableRequestCommandAttributes) *UpdateDimTableRequestCommand {
	s.Attributes = v
	return s
}

func (s *UpdateDimTableRequestCommand) SetDescription(v string) *UpdateDimTableRequestCommand {
	s.Description = &v
	return s
}

func (s *UpdateDimTableRequestCommand) SetDisplayName(v string) *UpdateDimTableRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *UpdateDimTableRequestCommand) SetSchedule(v *UpdateDimTableRequestCommandSchedule) *UpdateDimTableRequestCommand {
	s.Schedule = v
	return s
}

func (s *UpdateDimTableRequestCommand) SetSources(v []*UpdateDimTableRequestCommandSources) *UpdateDimTableRequestCommand {
	s.Sources = v
	return s
}

func (s *UpdateDimTableRequestCommand) Validate() error {
	if s.Attributes != nil {
		for _, item := range s.Attributes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Schedule != nil {
		if err := s.Schedule.Validate(); err != nil {
			return err
		}
	}
	if s.Sources != nil {
		for _, item := range s.Sources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateDimTableRequestCommandAttributes struct {
	// Required for new fields. The data type supported by the computing engine, such as BIGINT or STRING. Can be omitted when modifying an existing field. You cannot change the data type of a system partition field.
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// The list of source fields read by this field. Each item corresponds to a source alias. If passed, it fully replaces the existing list. Pass [] to clear it. If omitted, the existing list is retained. When modifying a source alias, synchronously update the references here.
	Dependencies []*UpdateDimTableRequestCommandAttributesDependencies `json:"Dependencies,omitempty" xml:"Dependencies,omitempty" type:"Repeated"`
	// Optional. The meaning or usage instructions of the field, which applies only to the current field. If omitted, the original value is retained.
	//
	// example:
	//
	// Common dimension primary key
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Optional. The Chinese name of the field. If omitted when updating an existing field, the original value is retained.
	//
	// example:
	//
	// c21c3ac0aon_primary key
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The calculation or value retrieval expression of the target field, such as src.order_id. When referencing source fields, the alias must correspond to Sources, and the used fields must be listed in Dependencies. If omitted, the original expression is retained.
	//
	// example:
	//
	// src.rpc_id
	FieldLogicFragment *string `json:"FieldLogicFragment,omitempty" xml:"FieldLogicFragment,omitempty"`
	// Required when modifying an existing field. The field ID in the draft details. Each ID can appear only once. Omit Id for new fields. You cannot use array indexes or field names instead of IDs.
	//
	// example:
	//
	// 223397
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Required for new fields. Omit for existing fields to keep the original name. Field names in the table are case-insensitive and must be unique. You cannot rename system partition fields.
	//
	// example:
	//
	// c21c3ac0aon_id
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether the field is a partition field. The original ID of a system partition must be retained and cannot be changed to a common field. Partition fields cannot be set as primary keys or associated dimensions.
	//
	// example:
	//
	// false
	Partition *bool `json:"Partition,omitempty" xml:"Partition,omitempty"`
	// Non-partition fields can be associated with dimensions. If passed, it fully replaces the existing associations. If omitted, the existing associations are retained. Pass [] to remove all associations. Non-empty associations cannot be passed for partition fields.
	Relations []*UpdateDimTableRequestCommandAttributesRelations `json:"Relations,omitempty" xml:"Relations,omitempty" type:"Repeated"`
}

func (s UpdateDimTableRequestCommandAttributes) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableRequestCommandAttributes) GoString() string {
	return s.String()
}

func (s *UpdateDimTableRequestCommandAttributes) GetDataType() *string {
	return s.DataType
}

func (s *UpdateDimTableRequestCommandAttributes) GetDependencies() []*UpdateDimTableRequestCommandAttributesDependencies {
	return s.Dependencies
}

func (s *UpdateDimTableRequestCommandAttributes) GetDescription() *string {
	return s.Description
}

func (s *UpdateDimTableRequestCommandAttributes) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateDimTableRequestCommandAttributes) GetFieldLogicFragment() *string {
	return s.FieldLogicFragment
}

func (s *UpdateDimTableRequestCommandAttributes) GetId() *int64 {
	return s.Id
}

func (s *UpdateDimTableRequestCommandAttributes) GetName() *string {
	return s.Name
}

func (s *UpdateDimTableRequestCommandAttributes) GetPartition() *bool {
	return s.Partition
}

func (s *UpdateDimTableRequestCommandAttributes) GetRelations() []*UpdateDimTableRequestCommandAttributesRelations {
	return s.Relations
}

func (s *UpdateDimTableRequestCommandAttributes) SetDataType(v string) *UpdateDimTableRequestCommandAttributes {
	s.DataType = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributes) SetDependencies(v []*UpdateDimTableRequestCommandAttributesDependencies) *UpdateDimTableRequestCommandAttributes {
	s.Dependencies = v
	return s
}

func (s *UpdateDimTableRequestCommandAttributes) SetDescription(v string) *UpdateDimTableRequestCommandAttributes {
	s.Description = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributes) SetDisplayName(v string) *UpdateDimTableRequestCommandAttributes {
	s.DisplayName = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributes) SetFieldLogicFragment(v string) *UpdateDimTableRequestCommandAttributes {
	s.FieldLogicFragment = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributes) SetId(v int64) *UpdateDimTableRequestCommandAttributes {
	s.Id = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributes) SetName(v string) *UpdateDimTableRequestCommandAttributes {
	s.Name = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributes) SetPartition(v bool) *UpdateDimTableRequestCommandAttributes {
	s.Partition = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributes) SetRelations(v []*UpdateDimTableRequestCommandAttributesRelations) *UpdateDimTableRequestCommandAttributes {
	s.Relations = v
	return s
}

func (s *UpdateDimTableRequestCommandAttributes) Validate() error {
	if s.Dependencies != nil {
		for _, item := range s.Dependencies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Relations != nil {
		for _, item := range s.Relations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateDimTableRequestCommandAttributesDependencies struct {
	// Required for each Dependencies element. The AliasName defined in Sources, such as src. Case-insensitive when matching.
	//
	// example:
	//
	// src
	AliasName *string `json:"AliasName,omitempty" xml:"AliasName,omitempty"`
	// Required for each Dependencies element. A non-empty array of source field names, such as ["order_id","amount"]. Specify the source field names without the alias prefix. Empty items are not accepted.
	FieldNames []*string `json:"FieldNames,omitempty" xml:"FieldNames,omitempty" type:"Repeated"`
}

func (s UpdateDimTableRequestCommandAttributesDependencies) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableRequestCommandAttributesDependencies) GoString() string {
	return s.String()
}

func (s *UpdateDimTableRequestCommandAttributesDependencies) GetAliasName() *string {
	return s.AliasName
}

func (s *UpdateDimTableRequestCommandAttributesDependencies) GetFieldNames() []*string {
	return s.FieldNames
}

func (s *UpdateDimTableRequestCommandAttributesDependencies) SetAliasName(v string) *UpdateDimTableRequestCommandAttributesDependencies {
	s.AliasName = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributesDependencies) SetFieldNames(v []*string) *UpdateDimTableRequestCommandAttributesDependencies {
	s.FieldNames = v
	return s
}

func (s *UpdateDimTableRequestCommandAttributesDependencies) Validate() error {
	return dara.Validate(s)
}

type UpdateDimTableRequestCommandAttributesRelations struct {
	// Required and cannot be empty when RelationType is USE_DEFAULT. Used for unmatched dimension values. Can be omitted when RelationType is KEEP_ORIGINAL.
	//
	// example:
	//
	// -1
	DefaultValue *string `json:"DefaultValue,omitempty" xml:"DefaultValue,omitempty"`
	// Optional. TIME_ALIGN aligns by time and is the default. MAXPT_ALIGN uses the latest partition. When referencing an hourly dimension, only hourly or minute tables can be aligned by time. When referencing a minute dimension, only minute tables can be aligned by time.
	//
	// example:
	//
	// TIME_ALIGN
	PartitionMappingType *string `json:"PartitionMappingType,omitempty" xml:"PartitionMappingType,omitempty"`
	// Required for each relation. The ModelId of the referenced dimension table that you have view permissions for. You can select it from the DIM results of ListLogicalTables.
	//
	// example:
	//
	// 223501
	RefDimId *int64 `json:"RefDimId,omitempty" xml:"RefDimId,omitempty"`
	// Optional. The processing method when a dimension value is not matched. KEEP_ORIGINAL retains the original value and is the default. USE_DEFAULT uses the specified default value, and DefaultValue must be passed at the same time.
	//
	// example:
	//
	// USE_DEFAULT
	RelationType *string `json:"RelationType,omitempty" xml:"RelationType,omitempty"`
	// Required for each relation. A non-empty dimension role identifier, such as buyer. Different business roles referencing the same dimension should be named separately.
	//
	// example:
	//
	// dim_c21c3ac0ae
	Role *string `json:"Role,omitempty" xml:"Role,omitempty"`
	// Optional. The Chinese name of the role, such as buyer. Used for display purposes and cannot replace Role.
	//
	// example:
	//
	// Update c21c3ac0ae
	RoleDisplayName *string `json:"RoleDisplayName,omitempty" xml:"RoleDisplayName,omitempty"`
}

func (s UpdateDimTableRequestCommandAttributesRelations) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableRequestCommandAttributesRelations) GoString() string {
	return s.String()
}

func (s *UpdateDimTableRequestCommandAttributesRelations) GetDefaultValue() *string {
	return s.DefaultValue
}

func (s *UpdateDimTableRequestCommandAttributesRelations) GetPartitionMappingType() *string {
	return s.PartitionMappingType
}

func (s *UpdateDimTableRequestCommandAttributesRelations) GetRefDimId() *int64 {
	return s.RefDimId
}

func (s *UpdateDimTableRequestCommandAttributesRelations) GetRelationType() *string {
	return s.RelationType
}

func (s *UpdateDimTableRequestCommandAttributesRelations) GetRole() *string {
	return s.Role
}

func (s *UpdateDimTableRequestCommandAttributesRelations) GetRoleDisplayName() *string {
	return s.RoleDisplayName
}

func (s *UpdateDimTableRequestCommandAttributesRelations) SetDefaultValue(v string) *UpdateDimTableRequestCommandAttributesRelations {
	s.DefaultValue = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributesRelations) SetPartitionMappingType(v string) *UpdateDimTableRequestCommandAttributesRelations {
	s.PartitionMappingType = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributesRelations) SetRefDimId(v int64) *UpdateDimTableRequestCommandAttributesRelations {
	s.RefDimId = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributesRelations) SetRelationType(v string) *UpdateDimTableRequestCommandAttributesRelations {
	s.RelationType = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributesRelations) SetRole(v string) *UpdateDimTableRequestCommandAttributesRelations {
	s.Role = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributesRelations) SetRoleDisplayName(v string) *UpdateDimTableRequestCommandAttributesRelations {
	s.RoleDisplayName = &v
	return s
}

func (s *UpdateDimTableRequestCommandAttributesRelations) Validate() error {
	return dara.Validate(s)
}

type UpdateDimTableRequestCommandSchedule struct {
	// Optional. The Cron expression used when adjusting the run time. It must be consistent with the existing data timeliness and project scheduling rules of the logical table. For example, to run a daily table at 2:00 AM every day, specify 0 0 2 	- 	- ?. Omit this parameter when only adjusting the resource group or upstream dependencies.
	//
	// example:
	//
	// 0 0 0 	- 	- ?
	CronExpression *string `json:"CronExpression,omitempty" xml:"CronExpression,omitempty"`
	// Optional. The ID string of the scheduling resource group. Use the ID of a resource group that the current project has permission to use. If omitted, the existing configuration is retained.
	//
	// example:
	//
	// 10001
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// Optional. When saving a draft, omit or pass null to retain existing dependencies, pass an empty array to clear all dependencies, or pass a non-empty array to replace all dependencies. You can use the Data.UpstreamNodes returned by ParseLogicalTableDependency, manually configure by NodeId, or merge with the parsing results. When submitting, at least one valid current-period upstream node is required, where DependencyPeriod.DependencyPeriodType is CURRENT_PERIOD. Configuring only cross-period dependencies may cause submission to fail with the error code NONE_DEPENDENCY. If there is no current-period business upstream and Data.RootNode is available, you can add it to the array as a current-period dependency and retain the required cross-period nodes. The project root node can only use CURRENT_PERIOD.
	UpstreamNodes []*UpdateDimTableRequestCommandScheduleUpstreamNodes `json:"UpstreamNodes,omitempty" xml:"UpstreamNodes,omitempty" type:"Repeated"`
}

func (s UpdateDimTableRequestCommandSchedule) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableRequestCommandSchedule) GoString() string {
	return s.String()
}

func (s *UpdateDimTableRequestCommandSchedule) GetCronExpression() *string {
	return s.CronExpression
}

func (s *UpdateDimTableRequestCommandSchedule) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *UpdateDimTableRequestCommandSchedule) GetUpstreamNodes() []*UpdateDimTableRequestCommandScheduleUpstreamNodes {
	return s.UpstreamNodes
}

func (s *UpdateDimTableRequestCommandSchedule) SetCronExpression(v string) *UpdateDimTableRequestCommandSchedule {
	s.CronExpression = &v
	return s
}

func (s *UpdateDimTableRequestCommandSchedule) SetResourceGroupId(v string) *UpdateDimTableRequestCommandSchedule {
	s.ResourceGroupId = &v
	return s
}

func (s *UpdateDimTableRequestCommandSchedule) SetUpstreamNodes(v []*UpdateDimTableRequestCommandScheduleUpstreamNodes) *UpdateDimTableRequestCommandSchedule {
	s.UpstreamNodes = v
	return s
}

func (s *UpdateDimTableRequestCommandSchedule) Validate() error {
	if s.UpstreamNodes != nil {
		for _, item := range s.UpstreamNodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateDimTableRequestCommandScheduleUpstreamNodes struct {
	// Specifies whether to manually supplement the output task. When set to true and NodeId is missing, the source table name is retained and the upstream node must be verified. This can be omitted when manually associating with a known NodeId.
	//
	// example:
	//
	// false
	AddManually *bool `json:"AddManually,omitempty" xml:"AddManually,omitempty"`
	// Specifies whether the dependency is obtained through automatic parsing. Retain the original value when reusing results. This can be omitted when manually specifying NodeId, and defaults to false. If NodeId is not provided, it defaults to true.
	//
	// example:
	//
	// false
	AutoParse *bool `json:"AutoParse,omitempty" xml:"AutoParse,omitempty"`
	// The business type of the node. Valid values: SCRIPT for script nodes and LOGICAL_TABLE for logical table nodes. This can be omitted when manually specifying NodeId. If specified, it must match the actual type of the node.
	//
	// example:
	//
	// SCRIPT
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The array of dependent upstream field names. This can be an empty array if the dependency is only on the table. When specified, field names cannot be blank.
	DependFields []*string `json:"DependFields,omitempty" xml:"DependFields,omitempty" type:"Repeated"`
	// The scheduling period of the dependent upstream instance. If omitted, it is populated based on the schedule configuration. When specified, DependencyPeriodType must be provided. Manual self-dependencies cannot point to the current period.
	DependencyPeriod *UpdateDimTableRequestCommandScheduleUpstreamNodesDependencyPeriod `json:"DependencyPeriod,omitempty" xml:"DependencyPeriod,omitempty" type:"Struct"`
	// The selection policy for upstream instances. Valid values: ALL, FIRST, LAST, NEAR, and NEAR_LAST. ALL selects all instances. FIRST selects the first instance. LAST selects the last instance. NEAR selects the nearest instance not earlier than the downstream node. NEAR_LAST selects the nearest instance not later than the downstream node. Use LAST for the root node. For other upstream nodes, this can be omitted to use the default configurations.
	//
	// example:
	//
	// LAST
	DependencyStrategy *string `json:"DependencyStrategy,omitempty" xml:"DependencyStrategy,omitempty"`
	// The trigger condition. Use ALL_SUCCESS for logical table upstream nodes, which means all instances are successful. For script upstream nodes that allow modifying the conditional trigger, the available options also include ALL_FAILED, which means all instances ultimately failed, or ALL_COMPLETED, which means all instances reached the desired state. If omitted, the default configuration is used.
	//
	// example:
	//
	// ALL_SUCCESS
	EdgeDependencyStrategy *string `json:"EdgeDependencyStrategy,omitempty" xml:"EdgeDependencyStrategy,omitempty"`
	// The array of current table field names affected by this dependency. When manually adding a dependency, omitting this parameter indicates that all non-partition fields of the current table are affected. Array elements cannot be blank strings.
	EffectFields []*string `json:"EffectFields,omitempty" xml:"EffectFields,omitempty" type:"Repeated"`
	// The string ID of the scheduling node. Specify this when manually configuring upstream nodes. You can use the parsing result or RootNode.NodeId. This can be empty if the output task cannot be parsed. In this case, you must retain AddManually as true and provide a non-empty NodeOutputTableName.
	//
	// example:
	//
	// n_8189818084404887553
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The name of the scheduling node, used for display and dependency troubleshooting. This can be omitted for manual entry. You cannot use the node name to replace NodeId.
	//
	// example:
	//
	// virtual_root_node_8189818084404887552
	NodeName *string `json:"NodeName,omitempty" xml:"NodeName,omitempty"`
	// The scheduling output name of the node. Retain this when reusing parsing results. It can be omitted when manually associating by NodeId.
	//
	// example:
	//
	// virtual_root_node_8189818084404887552
	NodeOutputName *string `json:"NodeOutputName,omitempty" xml:"NodeOutputName,omitempty"`
	// The name of the table produced by the node. For logical table nodes, a single table must be identified in the format of database_name.table_name. Do not concatenate multiple tables with commas. This is required when the node ID is not parsed.
	//
	// example:
	//
	// odps_vvp_dev.ods_payment
	NodeOutputTableName *string `json:"NodeOutputTableName,omitempty" xml:"NodeOutputTableName,omitempty"`
	// The node type identifier provided by the scheduling system, which varies with the specific task type. When manually associating nodes, you only need to pass NodeId and do not need to specify the type.
	//
	// example:
	//
	// DATA_PROCESS
	NodeType *string `json:"NodeType,omitempty" xml:"NodeType,omitempty"`
	// Specifies whether to depend on the current table itself. When manually set to true, NodeId must be the output node of the current table, and CURRENT_PERIOD cannot be used. This can be omitted for regular external dependencies.
	//
	// example:
	//
	// false
	SelfDepend *bool `json:"SelfDepend,omitempty" xml:"SelfDepend,omitempty"`
	// Specifies whether the dependency is valid. If omitted during saving, it defaults to true. If the parsing result is false, check the node first. You cannot fix missing upstream nodes by merely modifying this flag.
	//
	// example:
	//
	// true
	Valid *bool `json:"Valid,omitempty" xml:"Valid,omitempty"`
}

func (s UpdateDimTableRequestCommandScheduleUpstreamNodes) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableRequestCommandScheduleUpstreamNodes) GoString() string {
	return s.String()
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetAddManually() *bool {
	return s.AddManually
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetAutoParse() *bool {
	return s.AutoParse
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetBizType() *string {
	return s.BizType
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetDependFields() []*string {
	return s.DependFields
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetDependencyPeriod() *UpdateDimTableRequestCommandScheduleUpstreamNodesDependencyPeriod {
	return s.DependencyPeriod
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetDependencyStrategy() *string {
	return s.DependencyStrategy
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetEdgeDependencyStrategy() *string {
	return s.EdgeDependencyStrategy
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetEffectFields() []*string {
	return s.EffectFields
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetNodeId() *string {
	return s.NodeId
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetNodeName() *string {
	return s.NodeName
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetNodeOutputName() *string {
	return s.NodeOutputName
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetNodeOutputTableName() *string {
	return s.NodeOutputTableName
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetNodeType() *string {
	return s.NodeType
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetSelfDepend() *bool {
	return s.SelfDepend
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) GetValid() *bool {
	return s.Valid
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetAddManually(v bool) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.AddManually = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetAutoParse(v bool) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.AutoParse = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetBizType(v string) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.BizType = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetDependFields(v []*string) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.DependFields = v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetDependencyPeriod(v *UpdateDimTableRequestCommandScheduleUpstreamNodesDependencyPeriod) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.DependencyPeriod = v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetDependencyStrategy(v string) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.DependencyStrategy = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetEdgeDependencyStrategy(v string) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.EdgeDependencyStrategy = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetEffectFields(v []*string) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.EffectFields = v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetNodeId(v string) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.NodeId = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetNodeName(v string) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.NodeName = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetNodeOutputName(v string) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.NodeOutputName = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetNodeOutputTableName(v string) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.NodeOutputTableName = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetNodeType(v string) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.NodeType = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetSelfDepend(v bool) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.SelfDepend = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) SetValid(v bool) *UpdateDimTableRequestCommandScheduleUpstreamNodes {
	s.Valid = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodes) Validate() error {
	if s.DependencyPeriod != nil {
		if err := s.DependencyPeriod.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDimTableRequestCommandScheduleUpstreamNodesDependencyPeriod struct {
	// Required when DependencyPeriod is provided. Valid values: CURRENT_PERIOD for the current day, LAST_PERIOD for the previous day, LAST_N_PERIOD for the previous N days, and LAST_24_HOUR for the 24 hours before the current scheduled run time. CURRENT_PERIOD cannot be selected for self-dependencies. The project root node uses CURRENT_PERIOD.
	//
	// example:
	//
	// CURRENT_PERIOD
	DependencyPeriodType *string `json:"DependencyPeriodType,omitempty" xml:"DependencyPeriodType,omitempty"`
	// Required when DependencyPeriodType is LAST_N_PERIOD. Specify the offset in days. For example, 3 indicates an offset of 3 days backward. To align with the product console, specify an integer from 1 to 15. Omit this parameter for other types.
	//
	// example:
	//
	// 1
	PeriodOffset *int32 `json:"PeriodOffset,omitempty" xml:"PeriodOffset,omitempty"`
}

func (s UpdateDimTableRequestCommandScheduleUpstreamNodesDependencyPeriod) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableRequestCommandScheduleUpstreamNodesDependencyPeriod) GoString() string {
	return s.String()
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodesDependencyPeriod) GetDependencyPeriodType() *string {
	return s.DependencyPeriodType
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodesDependencyPeriod) GetPeriodOffset() *int32 {
	return s.PeriodOffset
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodesDependencyPeriod) SetDependencyPeriodType(v string) *UpdateDimTableRequestCommandScheduleUpstreamNodesDependencyPeriod {
	s.DependencyPeriodType = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodesDependencyPeriod) SetPeriodOffset(v int32) *UpdateDimTableRequestCommandScheduleUpstreamNodesDependencyPeriod {
	s.PeriodOffset = &v
	return s
}

func (s *UpdateDimTableRequestCommandScheduleUpstreamNodesDependencyPeriod) Validate() error {
	return dara.Validate(s)
}

type UpdateDimTableRequestCommandSources struct {
	// Required for each source. The alias is case-insensitive and must be unique within the table, such as src. It is used for source references in FieldLogicFragment and Dependencies.
	//
	// example:
	//
	// src
	AliasName *string `json:"AliasName,omitempty" xml:"AliasName,omitempty"`
	// Required when SourceTableType is CUSTOM_SQL. Provide an executable source query SQL statement. The output columns must match the field mappings. Omit this parameter when directly referencing a table.
	//
	// example:
	//
	// SELECT CAST(1 AS BIGINT) AS rpc_id
	CustomSql *string `json:"CustomSql,omitempty" xml:"CustomSql,omitempty"`
	// Optional. The filter conditions for the source. If the source is a partitioned table, configure the necessary partition filters according to the project submission rules. This applies only to the current source.
	//
	// example:
	//
	// ds = \"${bizdate}\"
	FilterClauses *string `json:"FilterClauses,omitempty" xml:"FilterClauses,omitempty"`
	// Required when SourceTableType is PHYSICAL_TABLE or LOGICAL_TABLE. Specify the full name of the source table, such as database_name.table_name. This parameter can be omitted when SourceTableType is CUSTOM_SQL.
	//
	// example:
	//
	// odps_vvp_dev.ods_payment
	FullTableName *string `json:"FullTableName,omitempty" xml:"FullTableName,omitempty"`
	// Required for each source. Explicitly set to true or false. In a non-empty Sources array, exactly one source must be the primary source, and the rest must be set to false.
	//
	// example:
	//
	// true
	Primary *bool `json:"Primary,omitempty" xml:"Primary,omitempty"`
	// The name of the referenced primary source field when a secondary source needs to reference a field from the primary source. This can be omitted for the primary source.
	//
	// example:
	//
	// rpc_id
	RefMainSourceFieldName *string `json:"RefMainSourceFieldName,omitempty" xml:"RefMainSourceFieldName,omitempty"`
	// Optional. The field metadata for the current source. If specified, the fields are saved in the order of the array. Partition fields are numbered separately starting from 1 based on their order of appearance. You must specify FieldName and DataType for each item.
	SourceTableFields []*UpdateDimTableRequestCommandSourcesSourceTableFields `json:"SourceTableFields,omitempty" xml:"SourceTableFields,omitempty" type:"Repeated"`
	// Required for each source. Valid values: PHYSICAL_TABLE for physical tables, LOGICAL_TABLE for logical tables, and CUSTOM_SQL for custom SQL statements. For the first two types, specify FullTableName. For the last type, specify CustomSql.
	//
	// example:
	//
	// CUSTOM_SQL
	SourceTableType *string `json:"SourceTableType,omitempty" xml:"SourceTableType,omitempty"`
}

func (s UpdateDimTableRequestCommandSources) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableRequestCommandSources) GoString() string {
	return s.String()
}

func (s *UpdateDimTableRequestCommandSources) GetAliasName() *string {
	return s.AliasName
}

func (s *UpdateDimTableRequestCommandSources) GetCustomSql() *string {
	return s.CustomSql
}

func (s *UpdateDimTableRequestCommandSources) GetFilterClauses() *string {
	return s.FilterClauses
}

func (s *UpdateDimTableRequestCommandSources) GetFullTableName() *string {
	return s.FullTableName
}

func (s *UpdateDimTableRequestCommandSources) GetPrimary() *bool {
	return s.Primary
}

func (s *UpdateDimTableRequestCommandSources) GetRefMainSourceFieldName() *string {
	return s.RefMainSourceFieldName
}

func (s *UpdateDimTableRequestCommandSources) GetSourceTableFields() []*UpdateDimTableRequestCommandSourcesSourceTableFields {
	return s.SourceTableFields
}

func (s *UpdateDimTableRequestCommandSources) GetSourceTableType() *string {
	return s.SourceTableType
}

func (s *UpdateDimTableRequestCommandSources) SetAliasName(v string) *UpdateDimTableRequestCommandSources {
	s.AliasName = &v
	return s
}

func (s *UpdateDimTableRequestCommandSources) SetCustomSql(v string) *UpdateDimTableRequestCommandSources {
	s.CustomSql = &v
	return s
}

func (s *UpdateDimTableRequestCommandSources) SetFilterClauses(v string) *UpdateDimTableRequestCommandSources {
	s.FilterClauses = &v
	return s
}

func (s *UpdateDimTableRequestCommandSources) SetFullTableName(v string) *UpdateDimTableRequestCommandSources {
	s.FullTableName = &v
	return s
}

func (s *UpdateDimTableRequestCommandSources) SetPrimary(v bool) *UpdateDimTableRequestCommandSources {
	s.Primary = &v
	return s
}

func (s *UpdateDimTableRequestCommandSources) SetRefMainSourceFieldName(v string) *UpdateDimTableRequestCommandSources {
	s.RefMainSourceFieldName = &v
	return s
}

func (s *UpdateDimTableRequestCommandSources) SetSourceTableFields(v []*UpdateDimTableRequestCommandSourcesSourceTableFields) *UpdateDimTableRequestCommandSources {
	s.SourceTableFields = v
	return s
}

func (s *UpdateDimTableRequestCommandSources) SetSourceTableType(v string) *UpdateDimTableRequestCommandSources {
	s.SourceTableType = &v
	return s
}

func (s *UpdateDimTableRequestCommandSources) Validate() error {
	if s.SourceTableFields != nil {
		for _, item := range s.SourceTableFields {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateDimTableRequestCommandSourcesSourceTableFields struct {
	// Required when passing source fields. Specify the actual column type, such as BIGINT. This describes the source column. For the target field type, specify Attributes[].DataType.
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// Required when passing source fields. Use the actual column name returned by the table or SQL statement, excluding the source alias.
	//
	// example:
	//
	// rpc_id
	FieldName *string `json:"FieldName,omitempty" xml:"FieldName,omitempty"`
	// Optional. Specifies whether the field is a source partition field. A value of true indicates a partition field. If omitted, the field is treated as a regular field. This flag applies only to source columns.
	//
	// example:
	//
	// false
	IsPartition *bool `json:"IsPartition,omitempty" xml:"IsPartition,omitempty"`
}

func (s UpdateDimTableRequestCommandSourcesSourceTableFields) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableRequestCommandSourcesSourceTableFields) GoString() string {
	return s.String()
}

func (s *UpdateDimTableRequestCommandSourcesSourceTableFields) GetDataType() *string {
	return s.DataType
}

func (s *UpdateDimTableRequestCommandSourcesSourceTableFields) GetFieldName() *string {
	return s.FieldName
}

func (s *UpdateDimTableRequestCommandSourcesSourceTableFields) GetIsPartition() *bool {
	return s.IsPartition
}

func (s *UpdateDimTableRequestCommandSourcesSourceTableFields) SetDataType(v string) *UpdateDimTableRequestCommandSourcesSourceTableFields {
	s.DataType = &v
	return s
}

func (s *UpdateDimTableRequestCommandSourcesSourceTableFields) SetFieldName(v string) *UpdateDimTableRequestCommandSourcesSourceTableFields {
	s.FieldName = &v
	return s
}

func (s *UpdateDimTableRequestCommandSourcesSourceTableFields) SetIsPartition(v bool) *UpdateDimTableRequestCommandSourcesSourceTableFields {
	s.IsPartition = &v
	return s
}

func (s *UpdateDimTableRequestCommandSourcesSourceTableFields) Validate() error {
	return dara.Validate(s)
}
