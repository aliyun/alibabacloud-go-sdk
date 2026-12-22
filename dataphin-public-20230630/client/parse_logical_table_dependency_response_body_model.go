// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iParseLogicalTableDependencyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ParseLogicalTableDependencyResponseBody
	GetCode() *string
	SetData(v *ParseLogicalTableDependencyResponseBodyData) *ParseLogicalTableDependencyResponseBody
	GetData() *ParseLogicalTableDependencyResponseBodyData
	SetHttpStatusCode(v int32) *ParseLogicalTableDependencyResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ParseLogicalTableDependencyResponseBody
	GetMessage() *string
	SetRequestId(v string) *ParseLogicalTableDependencyResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ParseLogicalTableDependencyResponseBody
	GetSuccess() *bool
}

type ParseLogicalTableDependencyResponseBody struct {
	// The result code of the request. If the request fails, use this code together with Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The parsing result and optional root node of the current working version. This data is not written to the scheduling configuration.
	Data *ParseLogicalTableDependencyResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the current request. The business success depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The description of the request result. If the request fails, use this message together with Code and RequestId to locate the issue.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The trace ID of the current request. Provide this value when troubleshooting API errors. Do not use it as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the current request is successful. If the value is false, check Code and Message. If the value is true, read Data.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ParseLogicalTableDependencyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ParseLogicalTableDependencyResponseBody) GoString() string {
	return s.String()
}

func (s *ParseLogicalTableDependencyResponseBody) GetCode() *string {
	return s.Code
}

func (s *ParseLogicalTableDependencyResponseBody) GetData() *ParseLogicalTableDependencyResponseBodyData {
	return s.Data
}

func (s *ParseLogicalTableDependencyResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ParseLogicalTableDependencyResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ParseLogicalTableDependencyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ParseLogicalTableDependencyResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ParseLogicalTableDependencyResponseBody) SetCode(v string) *ParseLogicalTableDependencyResponseBody {
	s.Code = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBody) SetData(v *ParseLogicalTableDependencyResponseBodyData) *ParseLogicalTableDependencyResponseBody {
	s.Data = v
	return s
}

func (s *ParseLogicalTableDependencyResponseBody) SetHttpStatusCode(v int32) *ParseLogicalTableDependencyResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBody) SetMessage(v string) *ParseLogicalTableDependencyResponseBody {
	s.Message = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBody) SetRequestId(v string) *ParseLogicalTableDependencyResponseBody {
	s.RequestId = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBody) SetSuccess(v bool) *ParseLogicalTableDependencyResponseBody {
	s.Success = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ParseLogicalTableDependencyResponseBodyData struct {
	// The root node object of the current project. This parameter can be empty. If you need to add a root node, place this object in an array and pass it to Command.Schedule.UpstreamNodes. Do not pass a single object directly.
	RootNode *ParseLogicalTableDependencyResponseBodyDataRootNode `json:"RootNode,omitempty" xml:"RootNode,omitempty" type:"Struct"`
	// The array of upstream dependencies obtained from parsing. The root node is not automatically added. After confirmation, pass the entire array to Command.Schedule.UpstreamNodes. Passing an empty array directly clears existing dependencies.
	UpstreamNodes []*ParseLogicalTableDependencyResponseBodyDataUpstreamNodes `json:"UpstreamNodes,omitempty" xml:"UpstreamNodes,omitempty" type:"Repeated"`
}

func (s ParseLogicalTableDependencyResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ParseLogicalTableDependencyResponseBodyData) GoString() string {
	return s.String()
}

func (s *ParseLogicalTableDependencyResponseBodyData) GetRootNode() *ParseLogicalTableDependencyResponseBodyDataRootNode {
	return s.RootNode
}

func (s *ParseLogicalTableDependencyResponseBodyData) GetUpstreamNodes() []*ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	return s.UpstreamNodes
}

func (s *ParseLogicalTableDependencyResponseBodyData) SetRootNode(v *ParseLogicalTableDependencyResponseBodyDataRootNode) *ParseLogicalTableDependencyResponseBodyData {
	s.RootNode = v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyData) SetUpstreamNodes(v []*ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) *ParseLogicalTableDependencyResponseBodyData {
	s.UpstreamNodes = v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyData) Validate() error {
	if s.RootNode != nil {
		if err := s.RootNode.Validate(); err != nil {
			return err
		}
	}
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

type ParseLogicalTableDependencyResponseBodyDataRootNode struct {
	// Fixed to false. To add a root dependency, place the entire RootNode into the upstream array.
	//
	// example:
	//
	// false
	AddManually *bool `json:"AddManually,omitempty" xml:"AddManually,omitempty"`
	// Fixed to false. The root node is added by the caller as needed.
	//
	// example:
	//
	// false
	AutoParse *bool `json:"AutoParse,omitempty" xml:"AutoParse,omitempty"`
	// The business type of the root node. The root node is provided by the scheduling system. Retain the returned business type. You do not need to select it.
	//
	// example:
	//
	// SCRIPT
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The dependent fields of the root node. You do not need to specify source fields for the root node. Retain the returned value.
	DependFields []*string `json:"DependFields,omitempty" xml:"DependFields,omitempty" type:"Repeated"`
	// The dependency period of the root node. The root node depends on the current period. Use the returned object directly.
	DependencyPeriod *ParseLogicalTableDependencyResponseBodyDataRootNodeDependencyPeriod `json:"DependencyPeriod,omitempty" xml:"DependencyPeriod,omitempty" type:"Struct"`
	// The dependency strategy of the root node. The value is fixed to LAST, which indicates the last instance.
	//
	// example:
	//
	// LAST
	DependencyStrategy *string `json:"DependencyStrategy,omitempty" xml:"DependencyStrategy,omitempty"`
	// The edge dependency strategy of the root node. The value is fixed to ALL_SUCCESS.
	//
	// example:
	//
	// ALL_SUCCESS
	EdgeDependencyStrategy *string `json:"EdgeDependencyStrategy,omitempty" xml:"EdgeDependencyStrategy,omitempty"`
	// The affected fields of the root node. When adding a root node, this parameter applies to all non-partition fields of the current table by default.
	EffectFields []*string `json:"EffectFields,omitempty" xml:"EffectFields,omitempty" type:"Repeated"`
	// The ID of the root node available for the current project. Retain the original value when adding a root node.
	//
	// example:
	//
	// n_8189818084404887553
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The display name of the root node.
	//
	// example:
	//
	// virtual_root_node_8189818084404887552
	NodeName *string `json:"NodeName,omitempty" xml:"NodeName,omitempty"`
	// The scheduling output name of the root node. Retain the original value when adding a root node.
	//
	// example:
	//
	// virtual_root_node_8189818084404887552
	NodeOutputName *string `json:"NodeOutputName,omitempty" xml:"NodeOutputName,omitempty"`
	// The output table name of the root node. The root node does not correspond to a source table. This parameter is empty.
	//
	// example:
	//
	// t_test
	NodeOutputTableName *string `json:"NodeOutputTableName,omitempty" xml:"NodeOutputTableName,omitempty"`
	// The scheduling node type identifier of the root node. Retain the returned value.
	//
	// example:
	//
	// DATA_PROCESS
	NodeType *string `json:"NodeType,omitempty" xml:"NodeType,omitempty"`
	// Fixed to false. The root node is not the table itself.
	//
	// example:
	//
	// false
	SelfDepend *bool `json:"SelfDepend,omitempty" xml:"SelfDepend,omitempty"`
	// True when a root node is returned. The RootNode is empty when no available root node exists.
	//
	// example:
	//
	// true
	Valid *bool `json:"Valid,omitempty" xml:"Valid,omitempty"`
}

func (s ParseLogicalTableDependencyResponseBodyDataRootNode) String() string {
	return dara.Prettify(s)
}

func (s ParseLogicalTableDependencyResponseBodyDataRootNode) GoString() string {
	return s.String()
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetAddManually() *bool {
	return s.AddManually
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetAutoParse() *bool {
	return s.AutoParse
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetBizType() *string {
	return s.BizType
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetDependFields() []*string {
	return s.DependFields
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetDependencyPeriod() *ParseLogicalTableDependencyResponseBodyDataRootNodeDependencyPeriod {
	return s.DependencyPeriod
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetDependencyStrategy() *string {
	return s.DependencyStrategy
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetEdgeDependencyStrategy() *string {
	return s.EdgeDependencyStrategy
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetEffectFields() []*string {
	return s.EffectFields
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetNodeId() *string {
	return s.NodeId
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetNodeName() *string {
	return s.NodeName
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetNodeOutputName() *string {
	return s.NodeOutputName
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetNodeOutputTableName() *string {
	return s.NodeOutputTableName
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetNodeType() *string {
	return s.NodeType
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetSelfDepend() *bool {
	return s.SelfDepend
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) GetValid() *bool {
	return s.Valid
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetAddManually(v bool) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.AddManually = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetAutoParse(v bool) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.AutoParse = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetBizType(v string) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.BizType = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetDependFields(v []*string) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.DependFields = v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetDependencyPeriod(v *ParseLogicalTableDependencyResponseBodyDataRootNodeDependencyPeriod) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.DependencyPeriod = v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetDependencyStrategy(v string) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.DependencyStrategy = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetEdgeDependencyStrategy(v string) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.EdgeDependencyStrategy = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetEffectFields(v []*string) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.EffectFields = v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetNodeId(v string) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.NodeId = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetNodeName(v string) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.NodeName = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetNodeOutputName(v string) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.NodeOutputName = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetNodeOutputTableName(v string) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.NodeOutputTableName = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetNodeType(v string) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.NodeType = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetSelfDepend(v bool) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.SelfDepend = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) SetValid(v bool) *ParseLogicalTableDependencyResponseBodyDataRootNode {
	s.Valid = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNode) Validate() error {
	if s.DependencyPeriod != nil {
		if err := s.DependencyPeriod.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ParseLogicalTableDependencyResponseBodyDataRootNodeDependencyPeriod struct {
	// The dependency period type of the root node. The value is fixed to CURRENT_PERIOD.
	//
	// example:
	//
	// CURRENT_PERIOD
	DependencyPeriodType *string `json:"DependencyPeriodType,omitempty" xml:"DependencyPeriodType,omitempty"`
	// The period offset of the root node. The root node does not use an offset. You do not need to specify this parameter.
	//
	// example:
	//
	// 1
	PeriodOffset *int32 `json:"PeriodOffset,omitempty" xml:"PeriodOffset,omitempty"`
}

func (s ParseLogicalTableDependencyResponseBodyDataRootNodeDependencyPeriod) String() string {
	return dara.Prettify(s)
}

func (s ParseLogicalTableDependencyResponseBodyDataRootNodeDependencyPeriod) GoString() string {
	return s.String()
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNodeDependencyPeriod) GetDependencyPeriodType() *string {
	return s.DependencyPeriodType
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNodeDependencyPeriod) GetPeriodOffset() *int32 {
	return s.PeriodOffset
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNodeDependencyPeriod) SetDependencyPeriodType(v string) *ParseLogicalTableDependencyResponseBodyDataRootNodeDependencyPeriod {
	s.DependencyPeriodType = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNodeDependencyPeriod) SetPeriodOffset(v int32) *ParseLogicalTableDependencyResponseBodyDataRootNodeDependencyPeriod {
	s.PeriodOffset = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataRootNodeDependencyPeriod) Validate() error {
	return dara.Validate(s)
}

type ParseLogicalTableDependencyResponseBodyDataUpstreamNodes struct {
	// Indicates whether you need to manually add the output task. If this parameter is set to true and NodeId is missing, retain the source table name and verify the upstream node. This parameter can be omitted when manually associating a node by a known NodeId.
	//
	// example:
	//
	// false
	AddManually *bool `json:"AddManually,omitempty" xml:"AddManually,omitempty"`
	// Indicates whether the dependency is obtained from automatic parsing. Retain the original value when reusing the result. This parameter can be omitted when manually specifying NodeId, and the default value is false. If NodeId is not specified, the default value is true.
	//
	// example:
	//
	// true
	AutoParse *bool `json:"AutoParse,omitempty" xml:"AutoParse,omitempty"`
	// The business type of the node. Valid values:
	//
	// - SCRIPT: script node.
	//
	// - LOGICAL_TABLE: logical table node.
	//
	// This parameter can be omitted when you manually specify NodeId. If you specify this parameter, the value must match the actual type of the node.
	//
	// example:
	//
	// LOGICAL_TABLE
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The array of upstream field names that the current node depends on. This parameter can be an empty array if the dependency is only on the table. When you specify this parameter, the field names cannot be blank.
	DependFields []*string `json:"DependFields,omitempty" xml:"DependFields,omitempty" type:"Repeated"`
	// The scheduling period of the upstream instance that the current node depends on. If this parameter is omitted, the value is populated based on the scheduling configuration. If you specify this parameter, you must specify DependencyPeriodType. A manual self-dependency cannot point to the current period.
	DependencyPeriod *ParseLogicalTableDependencyResponseBodyDataUpstreamNodesDependencyPeriod `json:"DependencyPeriod,omitempty" xml:"DependencyPeriod,omitempty" type:"Struct"`
	// The instance selection strategy for automatic parsing. Valid values:
	//
	// - ALL: all instances.
	//
	// - FIRST: first instance.
	//
	// - LAST: last instance.
	//
	// - NEAR: nearest instance that is not earlier than the downstream instance.
	//
	// - NEAR_LAST: nearest instance that is not later than the downstream instance.
	//
	// Retain the returned value when saving.
	//
	// example:
	//
	// LAST
	DependencyStrategy *string `json:"DependencyStrategy,omitempty" xml:"DependencyStrategy,omitempty"`
	// The edge dependency strategy. By default, ALL_SUCCESS is returned when automatic parsing matches a node. This parameter can be empty if no scheduling configuration is parsed.
	//
	// example:
	//
	// ALL_SUCCESS
	EdgeDependencyStrategy *string `json:"EdgeDependencyStrategy,omitempty" xml:"EdgeDependencyStrategy,omitempty"`
	// The array of current table field names affected by this dependency. If this parameter is omitted when manually adding a dependency, all non-partition fields of the current table are affected. The array elements cannot be blank strings.
	EffectFields []*string `json:"EffectFields,omitempty" xml:"EffectFields,omitempty" type:"Repeated"`
	// The string ID of the scheduling node. Specify this parameter when manually adding an upstream node. You can use the parsing result or RootNode.NodeId. This parameter can be empty if the output node cannot be parsed. In this case, you must set AddManually to true and specify a non-empty NodeOutputTableName.
	//
	// example:
	//
	// n_8643256061233201154
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The name of the scheduling node, which is used for display and dependency troubleshooting. This parameter can be omitted for manual entry. Do not use the node name instead of NodeId.
	//
	// example:
	//
	// fct_c21c3ac0af
	NodeName *string `json:"NodeName,omitempty" xml:"NodeName,omitempty"`
	// The scheduling output name of the node. Retain this value when reusing the parsing result. This parameter can be omitted when manually associating a node by NodeId.
	//
	// example:
	//
	// ld_odps_vvp.fct_c21c3ac0af
	NodeOutputName *string `json:"NodeOutputName,omitempty" xml:"NodeOutputName,omitempty"`
	// The name of the table generated by the node. For a logical table node, this parameter must specify a single table in the format of Database name.Table name. Do not concatenate multiple tables with commas. This parameter is required if the node ID is not parsed.
	//
	// example:
	//
	// ld_odps_vvp.fct_c21c3ac0af
	NodeOutputTableName *string `json:"NodeOutputTableName,omitempty" xml:"NodeOutputTableName,omitempty"`
	// The node type identifier provided by the scheduling system, which varies based on the specific task type. When manually associating a node, you only need to pass NodeId. You do not need to specify the type.
	//
	// example:
	//
	// BBOX_LOGIC_TABLE_NODE
	NodeType *string `json:"NodeType,omitempty" xml:"NodeType,omitempty"`
	// Indicates whether the node depends on the current table itself. If you manually set this parameter to true, NodeId must be the output node of the current table, and CURRENT_PERIOD cannot be used. This parameter can be omitted for common external dependencies.
	//
	// example:
	//
	// false
	SelfDepend *bool `json:"SelfDepend,omitempty" xml:"SelfDepend,omitempty"`
	// Indicates whether the dependency is valid. If this parameter is omitted during saving, the default value is true. If the parsing result is false, check the node first. You cannot fix a missing upstream dependency by only modifying this flag.
	//
	// example:
	//
	// true
	Valid *bool `json:"Valid,omitempty" xml:"Valid,omitempty"`
}

func (s ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) String() string {
	return dara.Prettify(s)
}

func (s ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GoString() string {
	return s.String()
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetAddManually() *bool {
	return s.AddManually
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetAutoParse() *bool {
	return s.AutoParse
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetBizType() *string {
	return s.BizType
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetDependFields() []*string {
	return s.DependFields
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetDependencyPeriod() *ParseLogicalTableDependencyResponseBodyDataUpstreamNodesDependencyPeriod {
	return s.DependencyPeriod
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetDependencyStrategy() *string {
	return s.DependencyStrategy
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetEdgeDependencyStrategy() *string {
	return s.EdgeDependencyStrategy
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetEffectFields() []*string {
	return s.EffectFields
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetNodeId() *string {
	return s.NodeId
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetNodeName() *string {
	return s.NodeName
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetNodeOutputName() *string {
	return s.NodeOutputName
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetNodeOutputTableName() *string {
	return s.NodeOutputTableName
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetNodeType() *string {
	return s.NodeType
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetSelfDepend() *bool {
	return s.SelfDepend
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) GetValid() *bool {
	return s.Valid
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetAddManually(v bool) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.AddManually = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetAutoParse(v bool) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.AutoParse = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetBizType(v string) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.BizType = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetDependFields(v []*string) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.DependFields = v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetDependencyPeriod(v *ParseLogicalTableDependencyResponseBodyDataUpstreamNodesDependencyPeriod) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.DependencyPeriod = v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetDependencyStrategy(v string) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.DependencyStrategy = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetEdgeDependencyStrategy(v string) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.EdgeDependencyStrategy = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetEffectFields(v []*string) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.EffectFields = v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetNodeId(v string) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.NodeId = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetNodeName(v string) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.NodeName = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetNodeOutputName(v string) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.NodeOutputName = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetNodeOutputTableName(v string) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.NodeOutputTableName = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetNodeType(v string) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.NodeType = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetSelfDepend(v bool) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.SelfDepend = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) SetValid(v bool) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes {
	s.Valid = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodes) Validate() error {
	if s.DependencyPeriod != nil {
		if err := s.DependencyPeriod.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ParseLogicalTableDependencyResponseBodyDataUpstreamNodesDependencyPeriod struct {
	// The time range of the dependency. Valid values:
	//
	// - CURRENT_PERIOD: current day.
	//
	// - LAST_PERIOD: previous day.
	//
	// - LAST_N_PERIOD: previous N days.
	//
	// - LAST_24_HOUR: 24 hours before the scheduled run.
	//
	// Save the configuration based on the returned value.
	//
	// example:
	//
	// CURRENT_PERIOD
	DependencyPeriodType *string `json:"DependencyPeriodType,omitempty" xml:"DependencyPeriodType,omitempty"`
	// The number of days to offset backward. This parameter is only used when DependencyPeriodType is set to LAST_N_PERIOD.
	//
	// example:
	//
	// 1
	PeriodOffset *int32 `json:"PeriodOffset,omitempty" xml:"PeriodOffset,omitempty"`
}

func (s ParseLogicalTableDependencyResponseBodyDataUpstreamNodesDependencyPeriod) String() string {
	return dara.Prettify(s)
}

func (s ParseLogicalTableDependencyResponseBodyDataUpstreamNodesDependencyPeriod) GoString() string {
	return s.String()
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodesDependencyPeriod) GetDependencyPeriodType() *string {
	return s.DependencyPeriodType
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodesDependencyPeriod) GetPeriodOffset() *int32 {
	return s.PeriodOffset
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodesDependencyPeriod) SetDependencyPeriodType(v string) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodesDependencyPeriod {
	s.DependencyPeriodType = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodesDependencyPeriod) SetPeriodOffset(v int32) *ParseLogicalTableDependencyResponseBodyDataUpstreamNodesDependencyPeriod {
	s.PeriodOffset = &v
	return s
}

func (s *ParseLogicalTableDependencyResponseBodyDataUpstreamNodesDependencyPeriod) Validate() error {
	return dara.Validate(s)
}
