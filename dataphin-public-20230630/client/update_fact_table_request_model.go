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
	// 必填，以 JSON 对象传入。至少填写一项要修改的内容，未传的字段保留原值。以下示例会替换全部上游依赖。示例 {"Schedule":{"UpstreamNodes":[{"NodeId":"node_123"}]}}。示例中的 ID、名称和表达式请替换为实际值。
	//
	// This parameter is required.
	Command *UpdateFactTableRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
	// 必填，传事实表的 ModelId，可取自 CreateFactTable 或 ListLogicalTables 的 FACT 行。
	//
	// This parameter is required.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// 必填，操作所在的租户 ID。项目、业务板块及引用的模型必须属于该租户。后续查询和提交使用同一租户。
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// 选填，实际操作用户的 ID 字符串。操作后查询异步结果时，须保持操作用户一致。
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// 必填，传目标项目的正整数 ID。基础模式操作生产环境，标准模式操作开发环境，无需另传 Env。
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
	// 选填。省略保留字段，传入时必须是完整非空列表，遗漏的普通字段会被删除。保留系统分区的 ID、名称和类型。非分区和分区字段分别按数组相对顺序从 1 编号。事实表最多一个主键。
	Attributes []*UpdateFactTableRequestCommandAttributes `json:"Attributes,omitempty" xml:"Attributes,omitempty" type:"Repeated"`
	// 选填，填写业务含义。省略时保留当前描述。可传空字符串清空，最多 1000 个字符。
	//
	// example:
	//
	// c21c3ac0a编辑f
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// 选填，新的中文名。只修改中文名时也须保留其他必填参数。最多 128 个字符。
	//
	// example:
	//
	// 联调c21c3ac0af
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// 选填，按需更新已有调度配置，省略的子字段保留原值。
	Schedule *UpdateFactTableRequestCommandSchedule `json:"Schedule,omitempty" xml:"Schedule,omitempty" type:"Struct"`
	// 选填，省略保留，传入时全量替换。[] 清空全部来源，须同时清理字段中的来源引用。非空时每项填写 Primary 且恰有一个 true。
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
	// 普通字段可选 REF（普通属性，新增默认值）、MEASURE（度量）。事件表和流程表另支持 EVENT_TIME（事件时间）。仅流程表支持 BIZ_PROCESS_BEGIN_TIME（开始时间）和 BIZ_PROCESS_END_TIME（结束时间）。仅快照表支持 SNAP_TIME（快照时间）。保留系统分区时省略此项。主键用 PrimaryKey 标识。
	//
	// example:
	//
	// REF
	AttributeType *string `json:"AttributeType,omitempty" xml:"AttributeType,omitempty"`
	// 仅流程事实表的 EVENT_TIME 字段使用。新增该类字段时必填，已有字段可沿用原值，传已上线的事件业务活动 ID。其他字段不要传。
	//
	// example:
	//
	// 223386
	BizProcessId *int64 `json:"BizProcessId,omitempty" xml:"BizProcessId,omitempty"`
	// 新增字段必填，传计算引擎支持的数据类型，例如 BIGINT 或 STRING。修改已有字段时可省略，不可更改系统分区字段类型。
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// 本字段读取的来源字段清单。每项对应一个来源别名。传入时全量替换，[] 清空，省略保留。修改来源别名时同步更新这里的引用。
	Dependencies []*UpdateFactTableRequestCommandAttributesDependencies `json:"Dependencies,omitempty" xml:"Dependencies,omitempty" type:"Repeated"`
	// 选填，字段含义或使用说明，仅作用于当前字段。省略保留原值。
	//
	// example:
	//
	// 关联普通维度的主键
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// 选填，字段中文名。更新已有字段时省略保留原值。
	//
	// example:
	//
	// 关联普通维度
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// 目标字段的计算或取值表达式，如 src.order_id。引用来源字段时，别名须与 Sources 对应，并在 Dependencies 中列出用到的字段。省略保留原表达式。
	//
	// example:
	//
	// src.rpc_dim_id
	FieldLogicFragment *string `json:"FieldLogicFragment,omitempty" xml:"FieldLogicFragment,omitempty"`
	// 修改已有字段时必填，传草稿详情中的字段 ID，每个 ID 只能出现一次。新增字段省略 Id。不能用数组下标或字段名称代替 ID。
	//
	// example:
	//
	// 223521
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// 新增字段必填，已有字段省略沿用原名。表内字段名不区分大小写且必须唯一，不可重命名系统分区字段。
	//
	// example:
	//
	// rpc_dim_id
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 是否分区字段。系统分区必须保留原 ID，不可改为普通字段。分区字段不能设为主键或关联维度。
	//
	// example:
	//
	// false
	Partition *bool `json:"Partition,omitempty" xml:"Partition,omitempty"`
	// 是否主键。分区字段不可设为主键。新增时省略为 false，已有字段省略时保留原值。事实表最多一个主键。
	//
	// example:
	//
	// false
	PrimaryKey *bool `json:"PrimaryKey,omitempty" xml:"PrimaryKey,omitempty"`
	// 非分区字段可关联维度。传入时完整替换，省略保留，[] 移除所有关联。分区字段不可传非空关联。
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
	// 每个 Dependencies 元素必填，填写 Sources 中已定义的 AliasName，如 src。匹配时忽略大小写。
	//
	// example:
	//
	// src
	AliasName *string `json:"AliasName,omitempty" xml:"AliasName,omitempty"`
	// 每个 Dependencies 元素必填，非空的来源字段名数组，如 ["order_id","amount"]。填写源字段名，不含别名前缀，不接受空白项。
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
	// RelationType=USE_DEFAULT 时必填且不可为空白，用于未匹配的维度值。KEEP_ORIGINAL 时可省略。
	//
	// example:
	//
	// -1
	DefaultValue *string `json:"DefaultValue,omitempty" xml:"DefaultValue,omitempty"`
	// 选填。TIME_ALIGN 按时间对齐，默认使用此项。MAXPT_ALIGN 使用最新分区。引用小时维度时只允许小时或分钟表按时间对齐，引用分钟维度时只允许分钟表按时间对齐。
	//
	// example:
	//
	// TIME_ALIGN
	PartitionMappingType *string `json:"PartitionMappingType,omitempty" xml:"PartitionMappingType,omitempty"`
	// 每条关联必填，传有查看权限的被引用维度表 ModelId。可从 ListLogicalTables 的 DIM 结果中选取。
	//
	// example:
	//
	// 223396
	RefDimId *int64 `json:"RefDimId,omitempty" xml:"RefDimId,omitempty"`
	// 选填，未匹配到维度值时的处理方式。KEEP_ORIGINAL 保留原值，默认使用此项。USE_DEFAULT 使用指定默认值，须同时传 DefaultValue。
	//
	// example:
	//
	// USE_DEFAULT
	RelationType *string `json:"RelationType,omitempty" xml:"RelationType,omitempty"`
	// 每条关联必填，传非空维度角色标识，如 buyer。引用同一维度的不同业务角色应分别命名。
	//
	// example:
	//
	// dim_c21c3ac0an
	Role *string `json:"Role,omitempty" xml:"Role,omitempty"`
	// 选填，角色中文名，如买家。用于展示，不能代替 Role。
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
	// 选填。调整运行时间时填写 Cron 表达式，须与逻辑表已有的数据时效和项目调度规则一致。例如日表每天凌晨 2 点运行可传 0 0 2 	- 	- ?。仅调整资源组或上游依赖时省略。
	//
	// example:
	//
	// 0 0 0 	- 	- ?
	CronExpression *string `json:"CronExpression,omitempty" xml:"CronExpression,omitempty"`
	// 选填，调度资源组 ID 字符串。使用当前项目有权使用的资源组 ID，省略保留现有配置。
	//
	// example:
	//
	// 10001
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// 选填。保存草稿时，省略或传 null 保留现有依赖，传 [] 清空全部依赖，传非空数组全量替换。可使用 ParseLogicalTableDependency 返回的 Data.UpstreamNodes，也可按 NodeId 手动配置或与解析结果合并。提交时至少需要一个有效的本周期上游节点（DependencyPeriod.DependencyPeriodType=CURRENT_PERIOD）。仅配置跨周期依赖可能导致提交失败，错误码为 NONE_DEPENDENCY。若没有本周期业务上游且 Data.RootNode 可用，可将其作为本周期依赖加入数组，并保留所需的跨周期节点。项目根节点只能使用 CURRENT_PERIOD。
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
	// 是否需要手动补充产出任务。为 true 且缺少 NodeId 时，保留来源表名并核实上游。按已知 NodeId 手动关联时可省略。
	//
	// example:
	//
	// false
	AddManually *bool `json:"AddManually,omitempty" xml:"AddManually,omitempty"`
	// 是否为自动解析所得的依赖。复用结果时保留原值。手工指定 NodeId 时可直接省略，默认为 false。没有 NodeId 时默认 true。
	//
	// example:
	//
	// false
	AutoParse *bool `json:"AutoParse,omitempty" xml:"AutoParse,omitempty"`
	// 节点业务类型。SCRIPT 表示脚本节点，LOGICAL_TABLE 表示逻辑表节点。手动指定 NodeId 时可省略，若填写必须与节点实际类型相符。
	//
	// example:
	//
	// SCRIPT
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// 依赖的上游字段名数组。只依赖表时可以是空数组。填写时各字段名不可为空白。
	DependFields []*string `json:"DependFields,omitempty" xml:"DependFields,omitempty" type:"Repeated"`
	// 依赖哪个调度周期的上游实例。省略时按调度配置补齐。指定时必须填写 DependencyPeriodType，手动自依赖不能指向本周期。
	DependencyPeriod *UpdateFactTableRequestCommandScheduleUpstreamNodesDependencyPeriod `json:"DependencyPeriod,omitempty" xml:"DependencyPeriod,omitempty" type:"Struct"`
	// 上游实例选择策略。ALL 选全部，FIRST 选第一个，LAST 选最后一个，NEAR 选不早于下游的最近一个，NEAR_LAST 选不晚于下游的最近一个。根节点用 LAST，其他上游可省略以使用默认配置。
	//
	// example:
	//
	// LAST
	DependencyStrategy *string `json:"DependencyStrategy,omitempty" xml:"DependencyStrategy,omitempty"`
	// 触发条件。逻辑表上游使用 ALL_SUCCESS（全部成功）。对允许修改触发条件的脚本上游，还可用 ALL_FAILED（全部最终失败）或 ALL_COMPLETED（全部到达终态）。省略时使用默认配置。
	//
	// example:
	//
	// ALL_SUCCESS
	EdgeDependencyStrategy *string `json:"EdgeDependencyStrategy,omitempty" xml:"EdgeDependencyStrategy,omitempty"`
	// 受该依赖影响的当前表字段名数组。手动添加依赖时省略表示影响当前表所有非分区字段，数组元素不能是空白字符串。
	EffectFields []*string `json:"EffectFields,omitempty" xml:"EffectFields,omitempty" type:"Repeated"`
	// 调度节点的字符串 ID。手动指定上游时填写，可取解析结果或 RootNode.NodeId。解析不到产出任务时可为空，此时须保留 AddManually=true 和非空的 NodeOutputTableName。
	//
	// example:
	//
	// n_8189818084404887553
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// 调度节点名称，用于展示和排查依赖。手工录入可省略，不能用节点名称代替 NodeId。
	//
	// example:
	//
	// virtual_root_node_8189818084404887552
	NodeName *string `json:"NodeName,omitempty" xml:"NodeName,omitempty"`
	// 节点的调度输出名称。复用解析结果时保留，手动按 NodeId 关联时可省略。
	//
	// example:
	//
	// virtual_root_node_8189818084404887552
	NodeOutputName *string `json:"NodeOutputName,omitempty" xml:"NodeOutputName,omitempty"`
	// 节点产出的表名。逻辑表节点须能确定单张表，格式为 库名.表名，不要用逗号拼接多张表。未解析出节点 ID 时必填。
	//
	// example:
	//
	// odps_vvp_dev.ods_payment
	NodeOutputTableName *string `json:"NodeOutputTableName,omitempty" xml:"NodeOutputTableName,omitempty"`
	// 调度系统提供的节点类型标识，随具体任务类型变化。手动关联时只需传 NodeId，无需自行填写类型。
	//
	// example:
	//
	// DATA_PROCESS
	NodeType *string `json:"NodeType,omitempty" xml:"NodeType,omitempty"`
	// 是否依赖当前表自身。手动传 true 时 NodeId 必须是本表输出节点，且不可使用 CURRENT_PERIOD。普通外部依赖可省略。
	//
	// example:
	//
	// false
	SelfDepend *bool `json:"SelfDepend,omitempty" xml:"SelfDepend,omitempty"`
	// 是否为有效依赖。保存时省略默认为 true。解析结果为 false 时先检查节点，不能仅修改标记来修复缺失的上游。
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
	// 提供 DependencyPeriod 时必填。CURRENT_PERIOD 表示当日，LAST_PERIOD 表示前一日，LAST_N_PERIOD 表示前 N 日，LAST_24_HOUR 表示本次定时运行时间之前的 24 小时。自依赖不可选 CURRENT_PERIOD。项目根节点沿用 CURRENT_PERIOD。
	//
	// example:
	//
	// CURRENT_PERIOD
	DependencyPeriodType *string `json:"DependencyPeriodType,omitempty" xml:"DependencyPeriodType,omitempty"`
	// DependencyPeriodType=LAST_N_PERIOD 时必填，按天传偏移量，例如 3 表示向前偏移 3 天。与产品界面一致，建议传 1 至 15 的整数。其他类型省略。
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
	// 每个来源必填，表内别名不区分大小写且必须唯一。例如 src。用于 FieldLogicFragment 和 Dependencies 中的来源引用。
	//
	// example:
	//
	// src
	AliasName *string `json:"AliasName,omitempty" xml:"AliasName,omitempty"`
	// SourceTableType=CUSTOM_SQL 时必填，传可执行的来源查询 SQL，输出列需与字段映射一致。直接引用表时省略。
	//
	// example:
	//
	// SELECT CAST(1 AS BIGINT) AS rpc_id, CAST(1 AS BIGINT) AS rpc_dim_id, CAST(\"2026-12-19 00:00:00\" AS TIMESTAMP) AS rpc_time, CAST(10 AS BIGINT) AS rpc_amount
	CustomSql *string `json:"CustomSql,omitempty" xml:"CustomSql,omitempty"`
	// 选填，来源过滤条件。来源为分区表时，按项目提交规则配置必要的分区过滤。仅作用于这一项来源。
	//
	// example:
	//
	// ds = \"${bizdate}\"
	FilterClauses *string `json:"FilterClauses,omitempty" xml:"FilterClauses,omitempty"`
	// SourceTableType 为 PHYSICAL_TABLE 或 LOGICAL_TABLE 时必填，填写来源表全名，如库名.表名。CUSTOM_SQL 时可省略。
	//
	// example:
	//
	// odps_vvp_dev.ods_payment
	FullTableName *string `json:"FullTableName,omitempty" xml:"FullTableName,omitempty"`
	// 每个来源必填，显式传 true 或 false。非空 Sources 中必须恰有一个主来源，其余为 false。
	//
	// example:
	//
	// true
	Primary *bool `json:"Primary,omitempty" xml:"Primary,omitempty"`
	// 逻辑表有主键时，每个来源都要填写，包括唯一的主来源（Primary=true）。无主键时省略。填写当前来源中与逻辑表主键关联的字段名，不带别名，字段类型须与主键兼容。物理表和逻辑表填写来源列名，自定义 SQL 填写查询结果列名。例如主来源用 src.id、从来源用 ext.geo_id 关联时，分别填 id 和 geo_id。接口不会从 Attributes 中的 FieldLogicFragment 或 Dependencies 自动推导此值。
	//
	// example:
	//
	// rpc_id
	RefMainSourceFieldName *string `json:"RefMainSourceFieldName,omitempty" xml:"RefMainSourceFieldName,omitempty"`
	// 选填，当前来源的字段元数据。指定后按数组顺序保存，分区字段按出现顺序单独从 1 编号。每项都要填写 FieldName 和 DataType。
	SourceTableFields []*UpdateFactTableRequestCommandSourcesSourceTableFields `json:"SourceTableFields,omitempty" xml:"SourceTableFields,omitempty" type:"Repeated"`
	// 每个来源必填。PHYSICAL_TABLE 为物理表，LOGICAL_TABLE 为逻辑表，CUSTOM_SQL 为自定义 SQL。前两种填 FullTableName，最后一种填 CustomSql。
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
	// 传入来源字段时必填，填写实际列类型，例如 BIGINT。它描述来源列，目标字段的类型请填 Attributes[].DataType。
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// 传入来源字段时必填，使用表或 SQL 返回的实际列名，不含来源别名。
	//
	// example:
	//
	// rpc_dim_id
	FieldName *string `json:"FieldName,omitempty" xml:"FieldName,omitempty"`
	// 选填，true 表示来源分区字段。省略按普通字段处理。此标记只作用于来源列。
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
