// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFactTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *UpdateFactTableRequestCommand) *UpdateFactTableRequest
	GetCommand() *UpdateFactTableRequestCommand
	SetModelId(v int64) *UpdateFactTableRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *UpdateFactTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateFactTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateFactTableRequest
	GetProjectId() *int64
}

type UpdateFactTableRequest struct {
	// Required. The command passed as a JSON object. Specify at least one item to be modified. Unspecified fields retain their original values. The following example replaces all upstream dependencies. Example: {"Schedule":{"UpstreamNodes":[{"NodeId":"node_123"}]}}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	Command *UpdateFactTableRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
	// Required. The model ID of the fact table. You can obtain this value from the CreateFactTable operation or the FACT row in the response of the ListLogicalTables operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223390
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
	// Required. The positive integer ID of the target project. In Basic mode, operations are performed in the production environment. In Standard mode, operations are performed in the development environment. You do not need to specify the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdateFactTableRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableRequest) GoString() string {
	return s.String()
}

func (s *UpdateFactTableRequest) GetCommand() *UpdateFactTableRequestCommand {
	return s.Command
}

func (s *UpdateFactTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *UpdateFactTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateFactTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateFactTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateFactTableRequest) SetCommand(v *UpdateFactTableRequestCommand) *UpdateFactTableRequest {
	s.Command = v
	return s
}

func (s *UpdateFactTableRequest) SetModelId(v int64) *UpdateFactTableRequest {
	s.ModelId = &v
	return s
}

func (s *UpdateFactTableRequest) SetOpTenantId(v int64) *UpdateFactTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateFactTableRequest) SetOpUserId(v string) *UpdateFactTableRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateFactTableRequest) SetProjectId(v int64) *UpdateFactTableRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateFactTableRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateFactTableRequestCommand struct {
	// Optional. If omitted, the fields are retained. If specified, it must be a complete and non-empty list. Omitted common fields will be deleted. Retain the ID, name, and type of system partitions. Non-partition and partition fields are numbered starting from 1 based on their relative order in the array. A fact table can have at most one primary key.
	Attributes []*UpdateFactTableRequestCommandAttributes `json:"Attributes,omitempty" xml:"Attributes,omitempty" type:"Repeated"`
	// Optional. The business meaning. If omitted, the current description is retained. You can pass an empty string to clear it. Maximum length: 1,000 characters.
	//
	// example:
	//
	// c21c3ac0a edit f
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Optional. The new Chinese name. If you only modify the Chinese name, you must still retain other required parameters. Maximum length: 128 characters.
	//
	// example:
	//
	// 联调c21c3ac0af
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Optional. Updates the existing scheduling configuration as needed. Omitted sub-fields retain their original values.
	Schedule *UpdateFactTableRequestCommandSchedule `json:"Schedule,omitempty" xml:"Schedule,omitempty" type:"Struct"`
	// Optional. If omitted, the existing value is retained. If provided, it fully replaces the existing value. An empty array clears all sources, and you must also clear source references in fields. If the array is not empty, each item must specify Primary, and exactly one item must be set to true.
	Sources []*UpdateFactTableRequestCommandSources `json:"Sources,omitempty" xml:"Sources,omitempty" type:"Repeated"`
}

func (s UpdateFactTableRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableRequestCommand) GoString() string {
	return s.String()
}

func (s *UpdateFactTableRequestCommand) GetAttributes() []*UpdateFactTableRequestCommandAttributes {
	return s.Attributes
}

func (s *UpdateFactTableRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *UpdateFactTableRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateFactTableRequestCommand) GetSchedule() *UpdateFactTableRequestCommandSchedule {
	return s.Schedule
}

func (s *UpdateFactTableRequestCommand) GetSources() []*UpdateFactTableRequestCommandSources {
	return s.Sources
}

func (s *UpdateFactTableRequestCommand) SetAttributes(v []*UpdateFactTableRequestCommandAttributes) *UpdateFactTableRequestCommand {
	s.Attributes = v
	return s
}

func (s *UpdateFactTableRequestCommand) SetDescription(v string) *UpdateFactTableRequestCommand {
	s.Description = &v
	return s
}

func (s *UpdateFactTableRequestCommand) SetDisplayName(v string) *UpdateFactTableRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *UpdateFactTableRequestCommand) SetSchedule(v *UpdateFactTableRequestCommandSchedule) *UpdateFactTableRequestCommand {
	s.Schedule = v
	return s
}

func (s *UpdateFactTableRequestCommand) SetSources(v []*UpdateFactTableRequestCommandSources) *UpdateFactTableRequestCommand {
	s.Sources = v
	return s
}

func (s *UpdateFactTableRequestCommand) Validate() error {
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

type UpdateFactTableRequestCommandAttributes struct {
	// The attribute type for common fields. Valid values:
	//
	// - REF: Common attribute. This is the default value for new fields.
	//
	// - MEASURE: Measure.
	//
	// - EVENT_TIME: Event time. Supported by event and process tables.
	//
	// - BIZ_PROCESS_BEGIN_TIME: Start time. Supported only by process tables.
	//
	// - BIZ_PROCESS_END_TIME: End time. Supported only by process tables.
	//
	// - SNAP_TIME: Snapshot time. Supported only by snapshot tables.
	//
	// Omit this parameter when retaining system partitions. Primary keys are identified by the PrimaryKey parameter.
	//
	// example:
	//
	// REF
	AttributeType *string `json:"AttributeType,omitempty" xml:"AttributeType,omitempty"`
	// Used only for the EVENT_TIME field of process fact tables. Required when adding such a field. For existing fields, you can retain the original value. Pass the ID of an online event business process. Do not pass this parameter for other fields.
	//
	// example:
	//
	// 223386
	BizProcessId *int64 `json:"BizProcessId,omitempty" xml:"BizProcessId,omitempty"`
	// Required for new fields. The data type supported by the computing engine, such as BIGINT or STRING. Can be omitted when modifying existing fields. You cannot change the data type of system partition fields.
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// The list of source fields read by this field. Each item corresponds to a source alias. If specified, the list is fully replaced. Pass [] to clear it. If omitted, the original list is retained. When modifying a source alias, update the references here accordingly.
	Dependencies []*UpdateFactTableRequestCommandAttributesDependencies `json:"Dependencies,omitempty" xml:"Dependencies,omitempty" type:"Repeated"`
	// Optional. The meaning or usage instructions of the field, applicable only to the current field. If omitted, the original value is retained.
	//
	// example:
	//
	// Primary key of the associated common dimension
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Optional. The Chinese name of the field. If omitted when updating an existing field, the original value is retained.
	//
	// example:
	//
	// 关联普通维度
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The calculation or value retrieval expression for the target field, such as src.order_id. When referencing source fields, the alias must correspond to Sources, and the referenced fields must be listed in Dependencies. If omitted, the original expression is retained.
	//
	// example:
	//
	// src.rpc_dim_id
	FieldLogicFragment *string `json:"FieldLogicFragment,omitempty" xml:"FieldLogicFragment,omitempty"`
	// Required when modifying an existing field. The field ID from the draft details. Each ID can appear only once. Omit Id for new fields. You cannot use array subscripts or field names instead of IDs.
	//
	// example:
	//
	// 223521
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Required for new fields. Omit for existing fields to retain the original name. Field names in the table are case-insensitive and must be unique. You cannot rename system partition fields.
	//
	// example:
	//
	// rpc_dim_id
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether the field is a partition field. System partitions must retain their original IDs and cannot be changed to common fields. Partition fields cannot be set as primary keys or associated with dimensions.
	//
	// example:
	//
	// false
	Partition *bool `json:"Partition,omitempty" xml:"Partition,omitempty"`
	// Specifies whether the field is a primary key. Partition fields cannot be set as primary keys. If omitted for new fields, the default value is false. If omitted for existing fields, the original value is retained. A fact table can have at most one primary key.
	//
	// example:
	//
	// false
	PrimaryKey *bool `json:"PrimaryKey,omitempty" xml:"PrimaryKey,omitempty"`
	// Non-partition fields can be associated with dimensions. If specified, the list is fully replaced. If omitted, the original list is retained. Pass [] to remove all associations. Partition fields cannot have non-empty associations.
	Relations []*UpdateFactTableRequestCommandAttributesRelations `json:"Relations,omitempty" xml:"Relations,omitempty" type:"Repeated"`
}

func (s UpdateFactTableRequestCommandAttributes) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableRequestCommandAttributes) GoString() string {
	return s.String()
}

func (s *UpdateFactTableRequestCommandAttributes) GetAttributeType() *string {
	return s.AttributeType
}

func (s *UpdateFactTableRequestCommandAttributes) GetBizProcessId() *int64 {
	return s.BizProcessId
}

func (s *UpdateFactTableRequestCommandAttributes) GetDataType() *string {
	return s.DataType
}

func (s *UpdateFactTableRequestCommandAttributes) GetDependencies() []*UpdateFactTableRequestCommandAttributesDependencies {
	return s.Dependencies
}

func (s *UpdateFactTableRequestCommandAttributes) GetDescription() *string {
	return s.Description
}

func (s *UpdateFactTableRequestCommandAttributes) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateFactTableRequestCommandAttributes) GetFieldLogicFragment() *string {
	return s.FieldLogicFragment
}

func (s *UpdateFactTableRequestCommandAttributes) GetId() *int64 {
	return s.Id
}

func (s *UpdateFactTableRequestCommandAttributes) GetName() *string {
	return s.Name
}

func (s *UpdateFactTableRequestCommandAttributes) GetPartition() *bool {
	return s.Partition
}

func (s *UpdateFactTableRequestCommandAttributes) GetPrimaryKey() *bool {
	return s.PrimaryKey
}

func (s *UpdateFactTableRequestCommandAttributes) GetRelations() []*UpdateFactTableRequestCommandAttributesRelations {
	return s.Relations
}

func (s *UpdateFactTableRequestCommandAttributes) SetAttributeType(v string) *UpdateFactTableRequestCommandAttributes {
	s.AttributeType = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributes) SetBizProcessId(v int64) *UpdateFactTableRequestCommandAttributes {
	s.BizProcessId = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributes) SetDataType(v string) *UpdateFactTableRequestCommandAttributes {
	s.DataType = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributes) SetDependencies(v []*UpdateFactTableRequestCommandAttributesDependencies) *UpdateFactTableRequestCommandAttributes {
	s.Dependencies = v
	return s
}

func (s *UpdateFactTableRequestCommandAttributes) SetDescription(v string) *UpdateFactTableRequestCommandAttributes {
	s.Description = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributes) SetDisplayName(v string) *UpdateFactTableRequestCommandAttributes {
	s.DisplayName = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributes) SetFieldLogicFragment(v string) *UpdateFactTableRequestCommandAttributes {
	s.FieldLogicFragment = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributes) SetId(v int64) *UpdateFactTableRequestCommandAttributes {
	s.Id = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributes) SetName(v string) *UpdateFactTableRequestCommandAttributes {
	s.Name = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributes) SetPartition(v bool) *UpdateFactTableRequestCommandAttributes {
	s.Partition = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributes) SetPrimaryKey(v bool) *UpdateFactTableRequestCommandAttributes {
	s.PrimaryKey = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributes) SetRelations(v []*UpdateFactTableRequestCommandAttributesRelations) *UpdateFactTableRequestCommandAttributes {
	s.Relations = v
	return s
}

func (s *UpdateFactTableRequestCommandAttributes) Validate() error {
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

type UpdateFactTableRequestCommandAttributesDependencies struct {
	// Required for each Dependencies element. The AliasName defined in Sources, such as src. Matching is case-insensitive.
	//
	// example:
	//
	// src
	AliasName *string `json:"AliasName,omitempty" xml:"AliasName,omitempty"`
	// Required for each Dependencies element. A non-empty array of source field names, such as ["order_id","amount"]. Specify the source field names without alias prefixes. Empty items are not accepted.
	FieldNames []*string `json:"FieldNames,omitempty" xml:"FieldNames,omitempty" type:"Repeated"`
}

func (s UpdateFactTableRequestCommandAttributesDependencies) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableRequestCommandAttributesDependencies) GoString() string {
	return s.String()
}

func (s *UpdateFactTableRequestCommandAttributesDependencies) GetAliasName() *string {
	return s.AliasName
}

func (s *UpdateFactTableRequestCommandAttributesDependencies) GetFieldNames() []*string {
	return s.FieldNames
}

func (s *UpdateFactTableRequestCommandAttributesDependencies) SetAliasName(v string) *UpdateFactTableRequestCommandAttributesDependencies {
	s.AliasName = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributesDependencies) SetFieldNames(v []*string) *UpdateFactTableRequestCommandAttributesDependencies {
	s.FieldNames = v
	return s
}

func (s *UpdateFactTableRequestCommandAttributesDependencies) Validate() error {
	return dara.Validate(s)
}

type UpdateFactTableRequestCommandAttributesRelations struct {
	// Required and cannot be empty when RelationType is set to USE_DEFAULT. Used for unmatched dimension values. Can be omitted when RelationType is set to KEEP_ORIGINAL.
	//
	// example:
	//
	// -1
	DefaultValue *string `json:"DefaultValue,omitempty" xml:"DefaultValue,omitempty"`
	// Optional. The partition mapping type. Valid values:
	//
	// - TIME_ALIGN: Aligns by time. This is the default value.
	//
	// - MAXPT_ALIGN: Uses the latest partition.
	//
	// When referencing an hourly dimension, only hourly or minute tables can be aligned by time. When referencing a minute dimension, only minute tables can be aligned by time.
	//
	// example:
	//
	// TIME_ALIGN
	PartitionMappingType *string `json:"PartitionMappingType,omitempty" xml:"PartitionMappingType,omitempty"`
	// Required for each relation. The model ID of the referenced dimension table that you have view permissions for. You can select it from the DIM results of the ListLogicalTables operation.
	//
	// example:
	//
	// 223396
	RefDimId *int64 `json:"RefDimId,omitempty" xml:"RefDimId,omitempty"`
	// Optional. The processing method when a dimension value is not matched. Valid values:
	//
	// - KEEP_ORIGINAL: Retains the original value. This is the default value.
	//
	// - USE_DEFAULT: Uses the specified default value. You must also specify DefaultValue.
	//
	// example:
	//
	// USE_DEFAULT
	RelationType *string `json:"RelationType,omitempty" xml:"RelationType,omitempty"`
	// Required for each relation. A non-empty dimension role identifier, such as buyer. Different business roles referencing the same dimension should be named separately.
	//
	// example:
	//
	// dim_c21c3ac0an
	Role *string `json:"Role,omitempty" xml:"Role,omitempty"`
	// Optional. The Chinese name of the role, such as 买家. Used for display purposes only and cannot replace Role.
	//
	// example:
	//
	// 关联普通维度
	RoleDisplayName *string `json:"RoleDisplayName,omitempty" xml:"RoleDisplayName,omitempty"`
}

func (s UpdateFactTableRequestCommandAttributesRelations) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableRequestCommandAttributesRelations) GoString() string {
	return s.String()
}

func (s *UpdateFactTableRequestCommandAttributesRelations) GetDefaultValue() *string {
	return s.DefaultValue
}

func (s *UpdateFactTableRequestCommandAttributesRelations) GetPartitionMappingType() *string {
	return s.PartitionMappingType
}

func (s *UpdateFactTableRequestCommandAttributesRelations) GetRefDimId() *int64 {
	return s.RefDimId
}

func (s *UpdateFactTableRequestCommandAttributesRelations) GetRelationType() *string {
	return s.RelationType
}

func (s *UpdateFactTableRequestCommandAttributesRelations) GetRole() *string {
	return s.Role
}

func (s *UpdateFactTableRequestCommandAttributesRelations) GetRoleDisplayName() *string {
	return s.RoleDisplayName
}

func (s *UpdateFactTableRequestCommandAttributesRelations) SetDefaultValue(v string) *UpdateFactTableRequestCommandAttributesRelations {
	s.DefaultValue = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributesRelations) SetPartitionMappingType(v string) *UpdateFactTableRequestCommandAttributesRelations {
	s.PartitionMappingType = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributesRelations) SetRefDimId(v int64) *UpdateFactTableRequestCommandAttributesRelations {
	s.RefDimId = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributesRelations) SetRelationType(v string) *UpdateFactTableRequestCommandAttributesRelations {
	s.RelationType = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributesRelations) SetRole(v string) *UpdateFactTableRequestCommandAttributesRelations {
	s.Role = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributesRelations) SetRoleDisplayName(v string) *UpdateFactTableRequestCommandAttributesRelations {
	s.RoleDisplayName = &v
	return s
}

func (s *UpdateFactTableRequestCommandAttributesRelations) Validate() error {
	return dara.Validate(s)
}

type UpdateFactTableRequestCommandSchedule struct {
	// Optional. The cron expression used to adjust the run time. It must be consistent with the existing data timeliness and project scheduling rules of the logical table. For example, to run a daily table at 02:00 every day, pass 0 0 2 	- 	- ?. This parameter can be omitted when only adjusting the resource group or upstream dependencies.
	//
	// example:
	//
	// 0 0 0 	- 	- ?
	CronExpression *string `json:"CronExpression,omitempty" xml:"CronExpression,omitempty"`
	// Optional. The character string ID of the scheduling resource group. Use the ID of a resource group that the current project has permissions to use. If omitted, the existing configuration is retained.
	//
	// example:
	//
	// 10001
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// Optional. When saving a draft, omitting this parameter or passing null retains the existing dependencies. Passing an empty array clears all dependencies. Passing a non-empty array fully replaces the dependencies. You can use the Data.UpstreamNodes returned by ParseLogicalTableDependency, manually configure dependencies by NodeId, or merge manual configurations with parsed results. When submitting, at least one valid upstream node for the current period (DependencyPeriod.DependencyPeriodType=CURRENT_PERIOD) is required. Configuring only cross-period dependencies may cause submission to fail with the error code NONE_DEPENDENCY. If there is no business upstream node for the current period and Data.RootNode is available, you can add it to the array as a current-period dependency while retaining the required cross-period nodes. The project root node can only use CURRENT_PERIOD.
	UpstreamNodes []*UpdateFactTableRequestCommandScheduleUpstreamNodes `json:"UpstreamNodes,omitempty" xml:"UpstreamNodes,omitempty" type:"Repeated"`
}

func (s UpdateFactTableRequestCommandSchedule) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableRequestCommandSchedule) GoString() string {
	return s.String()
}

func (s *UpdateFactTableRequestCommandSchedule) GetCronExpression() *string {
	return s.CronExpression
}

func (s *UpdateFactTableRequestCommandSchedule) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *UpdateFactTableRequestCommandSchedule) GetUpstreamNodes() []*UpdateFactTableRequestCommandScheduleUpstreamNodes {
	return s.UpstreamNodes
}

func (s *UpdateFactTableRequestCommandSchedule) SetCronExpression(v string) *UpdateFactTableRequestCommandSchedule {
	s.CronExpression = &v
	return s
}

func (s *UpdateFactTableRequestCommandSchedule) SetResourceGroupId(v string) *UpdateFactTableRequestCommandSchedule {
	s.ResourceGroupId = &v
	return s
}

func (s *UpdateFactTableRequestCommandSchedule) SetUpstreamNodes(v []*UpdateFactTableRequestCommandScheduleUpstreamNodes) *UpdateFactTableRequestCommandSchedule {
	s.UpstreamNodes = v
	return s
}

func (s *UpdateFactTableRequestCommandSchedule) Validate() error {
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

type UpdateFactTableRequestCommandScheduleUpstreamNodes struct {
	// Specifies whether to manually supplement the output task. When this parameter is set to true and NodeId is missing, the source table name is retained and the upstream node must be verified. This parameter can be omitted when manually associating a node by a known NodeId.
	//
	// example:
	//
	// false
	AddManually *bool `json:"AddManually,omitempty" xml:"AddManually,omitempty"`
	// Specifies whether the dependency is obtained through automatic parsing. Retain the original value when reusing results. This parameter can be omitted when manually specifying NodeId, and the default value is false. If NodeId is not provided, the default value is true.
	//
	// example:
	//
	// false
	AutoParse *bool `json:"AutoParse,omitempty" xml:"AutoParse,omitempty"`
	// The business type of the node. SCRIPT indicates a script node, and LOGICAL_TABLE indicates a logical table node. This parameter can be omitted when manually specifying NodeId. If specified, it must match the actual type of the node.
	//
	// example:
	//
	// SCRIPT
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The array of upstream field names that the node depends on. This can be an empty array if the dependency is only on the table. When specified, field names cannot be blank.
	DependFields []*string `json:"DependFields,omitempty" xml:"DependFields,omitempty" type:"Repeated"`
	// The scheduling period of the upstream instance that the node depends on. If omitted, it is populated based on the scheduling configuration. If specified, DependencyPeriodType must be provided. A manual self-dependency cannot point to the current period.
	DependencyPeriod *UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod `json:"DependencyPeriod,omitempty" xml:"DependencyPeriod,omitempty" type:"Struct"`
	// The selection policy for upstream instances. ALL selects all instances. FIRST selects the first instance. LAST selects the last instance. NEAR selects the nearest instance that is not earlier than the downstream instance. NEAR_LAST selects the nearest instance that is not later than the downstream instance. Use LAST for the root node. This parameter can be omitted for other upstream nodes to use the default configurations.
	//
	// example:
	//
	// LAST
	DependencyStrategy *string `json:"DependencyStrategy,omitempty" xml:"DependencyStrategy,omitempty"`
	// The trigger condition. Use ALL_SUCCESS (all successful) for logical table upstream nodes. For script upstream nodes that allow modifying the trigger condition, ALL_FAILED (all ultimately failed) or ALL_COMPLETED (all reached the desired state) are also available. If omitted, the default configurations are used.
	//
	// example:
	//
	// ALL_SUCCESS
	EdgeDependencyStrategy *string `json:"EdgeDependencyStrategy,omitempty" xml:"EdgeDependencyStrategy,omitempty"`
	// The array of current table field names affected by this dependency. When manually adding a dependency, omitting this parameter indicates that all non-partition fields of the current table are affected. Array elements cannot be blank strings.
	EffectFields []*string `json:"EffectFields,omitempty" xml:"EffectFields,omitempty" type:"Repeated"`
	// The string ID of the scheduling node. Specify this parameter when manually configuring an upstream node. You can use the parsed result or RootNode.NodeId. This parameter can be empty if the output task cannot be parsed. In this case, you must retain AddManually=true and a non-empty NodeOutputTableName.
	//
	// example:
	//
	// n_8189818084404887553
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The name of the scheduling node, used for display and dependency troubleshooting. This parameter can be omitted for manual entry. You cannot use the node name to replace NodeId.
	//
	// example:
	//
	// virtual_root_node_8189818084404887552
	NodeName *string `json:"NodeName,omitempty" xml:"NodeName,omitempty"`
	// The scheduling output name of the node. Retain this parameter when reusing parsed results. It can be omitted when manually associating a node by NodeId.
	//
	// example:
	//
	// virtual_root_node_8189818084404887552
	NodeOutputName *string `json:"NodeOutputName,omitempty" xml:"NodeOutputName,omitempty"`
	// The name of the table generated by the node. For a logical table node, a single table must be identified in the format of database_name.table_name. Do not concatenate multiple tables with commas. This parameter is required when the node ID is not parsed.
	//
	// example:
	//
	// odps_vvp_dev.ods_payment
	NodeOutputTableName *string `json:"NodeOutputTableName,omitempty" xml:"NodeOutputTableName,omitempty"`
	// The node type identifier provided by the scheduling system, which varies with the specific task type. When manually associating a node, you only need to pass NodeId. You do not need to specify the type.
	//
	// example:
	//
	// DATA_PROCESS
	NodeType *string `json:"NodeType,omitempty" xml:"NodeType,omitempty"`
	// Specifies whether the node depends on the current table itself. When manually passing true, NodeId must be the output node of the current table, and CURRENT_PERIOD cannot be used. This parameter can be omitted for regular external dependencies.
	//
	// example:
	//
	// false
	SelfDepend *bool `json:"SelfDepend,omitempty" xml:"SelfDepend,omitempty"`
	// Specifies whether the dependency is valid. If omitted during saving, the default value is true. If the parsing result is false, check the node first. You cannot fix a missing upstream node by simply modifying this flag.
	//
	// example:
	//
	// true
	Valid *bool `json:"Valid,omitempty" xml:"Valid,omitempty"`
}

func (s UpdateFactTableRequestCommandScheduleUpstreamNodes) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableRequestCommandScheduleUpstreamNodes) GoString() string {
	return s.String()
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetAddManually() *bool {
	return s.AddManually
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetAutoParse() *bool {
	return s.AutoParse
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetBizType() *string {
	return s.BizType
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetDependFields() []*string {
	return s.DependFields
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetDependencyPeriod() *UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod {
	return s.DependencyPeriod
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetDependencyStrategy() *string {
	return s.DependencyStrategy
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetEdgeDependencyStrategy() *string {
	return s.EdgeDependencyStrategy
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetEffectFields() []*string {
	return s.EffectFields
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetNodeId() *string {
	return s.NodeId
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetNodeName() *string {
	return s.NodeName
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetNodeOutputName() *string {
	return s.NodeOutputName
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetNodeOutputTableName() *string {
	return s.NodeOutputTableName
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetNodeType() *string {
	return s.NodeType
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetSelfDepend() *bool {
	return s.SelfDepend
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) GetValid() *bool {
	return s.Valid
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetAddManually(v bool) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.AddManually = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetAutoParse(v bool) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.AutoParse = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetBizType(v string) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.BizType = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetDependFields(v []*string) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.DependFields = v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetDependencyPeriod(v *UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.DependencyPeriod = v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetDependencyStrategy(v string) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.DependencyStrategy = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetEdgeDependencyStrategy(v string) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.EdgeDependencyStrategy = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetEffectFields(v []*string) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.EffectFields = v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetNodeId(v string) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.NodeId = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetNodeName(v string) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.NodeName = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetNodeOutputName(v string) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.NodeOutputName = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetNodeOutputTableName(v string) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.NodeOutputTableName = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetNodeType(v string) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.NodeType = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetSelfDepend(v bool) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.SelfDepend = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) SetValid(v bool) *UpdateFactTableRequestCommandScheduleUpstreamNodes {
	s.Valid = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodes) Validate() error {
	if s.DependencyPeriod != nil {
		if err := s.DependencyPeriod.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod struct {
	// Required when DependencyPeriod is provided. CURRENT_PERIOD indicates the current day. LAST_PERIOD indicates the previous day. LAST_N_PERIOD indicates the previous N days. LAST_24_HOUR indicates the 24 hours before the current scheduled run time. CURRENT_PERIOD cannot be selected for self-dependencies. The project root node uses CURRENT_PERIOD.
	//
	// example:
	//
	// CURRENT_PERIOD
	DependencyPeriodType *string `json:"DependencyPeriodType,omitempty" xml:"DependencyPeriodType,omitempty"`
	// Required when DependencyPeriodType is LAST_N_PERIOD. Pass the offset in days. For example, 3 indicates an offset of 3 days backward. To align with the product console, we recommend passing an integer from 1 to 15. This parameter can be omitted for other types.
	//
	// example:
	//
	// 1
	PeriodOffset *int32 `json:"PeriodOffset,omitempty" xml:"PeriodOffset,omitempty"`
}

func (s UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod) GoString() string {
	return s.String()
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod) GetDependencyPeriodType() *string {
	return s.DependencyPeriodType
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod) GetPeriodOffset() *int32 {
	return s.PeriodOffset
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod) SetDependencyPeriodType(v string) *UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod {
	s.DependencyPeriodType = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod) SetPeriodOffset(v int32) *UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod {
	s.PeriodOffset = &v
	return s
}

func (s *UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod) Validate() error {
	return dara.Validate(s)
}

type UpdateFactTableRequestCommandSources struct {
	// Required for each source. The alias is case-insensitive and must be unique within the table, such as src. It is used for source references in FieldLogicFragment and Dependencies.
	//
	// example:
	//
	// src
	AliasName *string `json:"AliasName,omitempty" xml:"AliasName,omitempty"`
	// Required when SourceTableType is CUSTOM_SQL. Pass an executable source query SQL statement. The output columns must match the field mapping. This parameter can be omitted when a table is directly referenced.
	//
	// example:
	//
	// SELECT CAST(1 AS BIGINT) AS rpc_id, CAST(1 AS BIGINT) AS rpc_dim_id, CAST(\"2026-12-19 00:00:00\" AS TIMESTAMP) AS rpc_time, CAST(10 AS BIGINT) AS rpc_amount
	CustomSql *string `json:"CustomSql,omitempty" xml:"CustomSql,omitempty"`
	// Optional. The filter conditions for the source. If the source is a partitioned table, configure the necessary partition filters according to the project submission rules. This applies only to this specific source.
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
	// Required for each source. Explicitly pass true or false. In a non-empty Sources array, exactly one primary source must exist, and the rest must be set to false.
	//
	// example:
	//
	// true
	Primary *bool `json:"Primary,omitempty" xml:"Primary,omitempty"`
	// When a secondary source needs to reference a field from the primary source, specify the name of the referenced primary source field. This parameter can be omitted for the primary source.
	//
	// example:
	//
	// rpc_id
	RefMainSourceFieldName *string `json:"RefMainSourceFieldName,omitempty" xml:"RefMainSourceFieldName,omitempty"`
	// Optional. The field metadata of the current source. If specified, the fields are saved in the array order. Partition fields are numbered separately starting from 1 based on their order of appearance. Each item must include FieldName and DataType.
	SourceTableFields []*UpdateFactTableRequestCommandSourcesSourceTableFields `json:"SourceTableFields,omitempty" xml:"SourceTableFields,omitempty" type:"Repeated"`
	// Required for each source. PHYSICAL_TABLE indicates a physical table, LOGICAL_TABLE indicates a logical table, and CUSTOM_SQL indicates custom SQL. For the first two types, specify FullTableName. For the last type, specify CustomSql.
	//
	// example:
	//
	// CUSTOM_SQL
	SourceTableType *string `json:"SourceTableType,omitempty" xml:"SourceTableType,omitempty"`
}

func (s UpdateFactTableRequestCommandSources) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableRequestCommandSources) GoString() string {
	return s.String()
}

func (s *UpdateFactTableRequestCommandSources) GetAliasName() *string {
	return s.AliasName
}

func (s *UpdateFactTableRequestCommandSources) GetCustomSql() *string {
	return s.CustomSql
}

func (s *UpdateFactTableRequestCommandSources) GetFilterClauses() *string {
	return s.FilterClauses
}

func (s *UpdateFactTableRequestCommandSources) GetFullTableName() *string {
	return s.FullTableName
}

func (s *UpdateFactTableRequestCommandSources) GetPrimary() *bool {
	return s.Primary
}

func (s *UpdateFactTableRequestCommandSources) GetRefMainSourceFieldName() *string {
	return s.RefMainSourceFieldName
}

func (s *UpdateFactTableRequestCommandSources) GetSourceTableFields() []*UpdateFactTableRequestCommandSourcesSourceTableFields {
	return s.SourceTableFields
}

func (s *UpdateFactTableRequestCommandSources) GetSourceTableType() *string {
	return s.SourceTableType
}

func (s *UpdateFactTableRequestCommandSources) SetAliasName(v string) *UpdateFactTableRequestCommandSources {
	s.AliasName = &v
	return s
}

func (s *UpdateFactTableRequestCommandSources) SetCustomSql(v string) *UpdateFactTableRequestCommandSources {
	s.CustomSql = &v
	return s
}

func (s *UpdateFactTableRequestCommandSources) SetFilterClauses(v string) *UpdateFactTableRequestCommandSources {
	s.FilterClauses = &v
	return s
}

func (s *UpdateFactTableRequestCommandSources) SetFullTableName(v string) *UpdateFactTableRequestCommandSources {
	s.FullTableName = &v
	return s
}

func (s *UpdateFactTableRequestCommandSources) SetPrimary(v bool) *UpdateFactTableRequestCommandSources {
	s.Primary = &v
	return s
}

func (s *UpdateFactTableRequestCommandSources) SetRefMainSourceFieldName(v string) *UpdateFactTableRequestCommandSources {
	s.RefMainSourceFieldName = &v
	return s
}

func (s *UpdateFactTableRequestCommandSources) SetSourceTableFields(v []*UpdateFactTableRequestCommandSourcesSourceTableFields) *UpdateFactTableRequestCommandSources {
	s.SourceTableFields = v
	return s
}

func (s *UpdateFactTableRequestCommandSources) SetSourceTableType(v string) *UpdateFactTableRequestCommandSources {
	s.SourceTableType = &v
	return s
}

func (s *UpdateFactTableRequestCommandSources) Validate() error {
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

type UpdateFactTableRequestCommandSourcesSourceTableFields struct {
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
	// rpc_dim_id
	FieldName *string `json:"FieldName,omitempty" xml:"FieldName,omitempty"`
	// Optional. Specifies whether the field is a source partition field. A value of true indicates a partition field. If omitted, the field is processed as a regular field. This flag applies only to source columns.
	//
	// example:
	//
	// false
	IsPartition *bool `json:"IsPartition,omitempty" xml:"IsPartition,omitempty"`
}

func (s UpdateFactTableRequestCommandSourcesSourceTableFields) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableRequestCommandSourcesSourceTableFields) GoString() string {
	return s.String()
}

func (s *UpdateFactTableRequestCommandSourcesSourceTableFields) GetDataType() *string {
	return s.DataType
}

func (s *UpdateFactTableRequestCommandSourcesSourceTableFields) GetFieldName() *string {
	return s.FieldName
}

func (s *UpdateFactTableRequestCommandSourcesSourceTableFields) GetIsPartition() *bool {
	return s.IsPartition
}

func (s *UpdateFactTableRequestCommandSourcesSourceTableFields) SetDataType(v string) *UpdateFactTableRequestCommandSourcesSourceTableFields {
	s.DataType = &v
	return s
}

func (s *UpdateFactTableRequestCommandSourcesSourceTableFields) SetFieldName(v string) *UpdateFactTableRequestCommandSourcesSourceTableFields {
	s.FieldName = &v
	return s
}

func (s *UpdateFactTableRequestCommandSourcesSourceTableFields) SetIsPartition(v bool) *UpdateFactTableRequestCommandSourcesSourceTableFields {
	s.IsPartition = &v
	return s
}

func (s *UpdateFactTableRequestCommandSourcesSourceTableFields) Validate() error {
	return dara.Validate(s)
}
