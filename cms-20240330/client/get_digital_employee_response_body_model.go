// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDigitalEmployeeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAttributes(v map[string]*string) *GetDigitalEmployeeResponseBody
	GetAttributes() map[string]*string
	SetChannel(v string) *GetDigitalEmployeeResponseBody
	GetChannel() *string
	SetCreateTime(v string) *GetDigitalEmployeeResponseBody
	GetCreateTime() *string
	SetDefaultRule(v string) *GetDigitalEmployeeResponseBody
	GetDefaultRule() *string
	SetDescription(v string) *GetDigitalEmployeeResponseBody
	GetDescription() *string
	SetDisplayName(v string) *GetDigitalEmployeeResponseBody
	GetDisplayName() *string
	SetEmployeeType(v string) *GetDigitalEmployeeResponseBody
	GetEmployeeType() *string
	SetKnowledges(v *GetDigitalEmployeeResponseBodyKnowledges) *GetDigitalEmployeeResponseBody
	GetKnowledges() *GetDigitalEmployeeResponseBodyKnowledges
	SetName(v string) *GetDigitalEmployeeResponseBody
	GetName() *string
	SetRegionId(v string) *GetDigitalEmployeeResponseBody
	GetRegionId() *string
	SetRequestId(v string) *GetDigitalEmployeeResponseBody
	GetRequestId() *string
	SetResourceGroupId(v string) *GetDigitalEmployeeResponseBody
	GetResourceGroupId() *string
	SetRoleArn(v string) *GetDigitalEmployeeResponseBody
	GetRoleArn() *string
	SetSandboxNetworkPolicy(v *GetDigitalEmployeeResponseBodySandboxNetworkPolicy) *GetDigitalEmployeeResponseBody
	GetSandboxNetworkPolicy() *GetDigitalEmployeeResponseBodySandboxNetworkPolicy
	SetStatus(v int32) *GetDigitalEmployeeResponseBody
	GetStatus() *int32
	SetTags(v []*Tag) *GetDigitalEmployeeResponseBody
	GetTags() []*Tag
	SetToolPolicy(v *GetDigitalEmployeeResponseBodyToolPolicy) *GetDigitalEmployeeResponseBody
	GetToolPolicy() *GetDigitalEmployeeResponseBodyToolPolicy
	SetUpdateTime(v string) *GetDigitalEmployeeResponseBody
	GetUpdateTime() *string
}

type GetDigitalEmployeeResponseBody struct {
	Attributes map[string]*string `json:"attributes,omitempty" xml:"attributes,omitempty"`
	// 数字员工渠道类型。
	//
	// example:
	//
	// default
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// The creation time.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mm:ssZ
	//
	// example:
	//
	// 2025-03-11T08:21:58Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The default rule.
	//
	// example:
	//
	// test
	DefaultRule *string `json:"defaultRule,omitempty" xml:"defaultRule,omitempty"`
	// The description of the digital employee.
	//
	// example:
	//
	// test
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the digital employee.
	//
	// example:
	//
	// test
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The type of the digital employee.
	//
	// example:
	//
	// custom
	EmployeeType *string `json:"employeeType,omitempty" xml:"employeeType,omitempty"`
	// The list of knowledge bases.
	Knowledges *GetDigitalEmployeeResponseBodyKnowledges `json:"knowledges,omitempty" xml:"knowledges,omitempty" type:"Struct"`
	// The name of the digital employee.
	//
	// example:
	//
	// test
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0B9377D9-C56B-5C2E-A8A4-************
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The resource group ID.
	//
	// example:
	//
	// rg-ae******ey
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The ARN of the role.
	//
	// example:
	//
	// acs:ram::12345678912:role/testrole
	RoleArn *string `json:"roleArn,omitempty" xml:"roleArn,omitempty"`
	// 数字员工沙箱网络 ACL 策略配置。
	//
	// example:
	//
	// {"allowFqdns":["api.example.com"],"allowCidrs":["1.2.3.0/24","8.8.8.8"],"enableAcl":false}
	SandboxNetworkPolicy *GetDigitalEmployeeResponseBodySandboxNetworkPolicy `json:"sandboxNetworkPolicy,omitempty" xml:"sandboxNetworkPolicy,omitempty" type:"Struct"`
	// 数字员工状态：0 表示正常，1 表示禁用。
	//
	// example:
	//
	// 0
	Status *int32 `json:"status,omitempty" xml:"status,omitempty"`
	// The tags.
	Tags []*Tag `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// 数字员工工具调用安全策略配置。
	//
	// example:
	//
	// {"aliyun":{"enable":true,"denyPolicy":["ecs:RunCommand","ecs:Delete*"],"autoPassPolicy":["log:Get*","log:List*"],"statements":[{"decision":"user_ack","product":"Sls","apiVersion":"2020-12-30","actions":["log:GetProject","log:CreateDashboard"]}]}}
	ToolPolicy *GetDigitalEmployeeResponseBodyToolPolicy `json:"toolPolicy,omitempty" xml:"toolPolicy,omitempty" type:"Struct"`
	// The update time.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mm:ssZ
	//
	// example:
	//
	// 2025-02-18T02:25:06Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s GetDigitalEmployeeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDigitalEmployeeResponseBody) GoString() string {
	return s.String()
}

func (s *GetDigitalEmployeeResponseBody) GetAttributes() map[string]*string {
	return s.Attributes
}

func (s *GetDigitalEmployeeResponseBody) GetChannel() *string {
	return s.Channel
}

func (s *GetDigitalEmployeeResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetDigitalEmployeeResponseBody) GetDefaultRule() *string {
	return s.DefaultRule
}

func (s *GetDigitalEmployeeResponseBody) GetDescription() *string {
	return s.Description
}

func (s *GetDigitalEmployeeResponseBody) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetDigitalEmployeeResponseBody) GetEmployeeType() *string {
	return s.EmployeeType
}

func (s *GetDigitalEmployeeResponseBody) GetKnowledges() *GetDigitalEmployeeResponseBodyKnowledges {
	return s.Knowledges
}

func (s *GetDigitalEmployeeResponseBody) GetName() *string {
	return s.Name
}

func (s *GetDigitalEmployeeResponseBody) GetRegionId() *string {
	return s.RegionId
}

func (s *GetDigitalEmployeeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDigitalEmployeeResponseBody) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *GetDigitalEmployeeResponseBody) GetRoleArn() *string {
	return s.RoleArn
}

func (s *GetDigitalEmployeeResponseBody) GetSandboxNetworkPolicy() *GetDigitalEmployeeResponseBodySandboxNetworkPolicy {
	return s.SandboxNetworkPolicy
}

func (s *GetDigitalEmployeeResponseBody) GetStatus() *int32 {
	return s.Status
}

func (s *GetDigitalEmployeeResponseBody) GetTags() []*Tag {
	return s.Tags
}

func (s *GetDigitalEmployeeResponseBody) GetToolPolicy() *GetDigitalEmployeeResponseBodyToolPolicy {
	return s.ToolPolicy
}

func (s *GetDigitalEmployeeResponseBody) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *GetDigitalEmployeeResponseBody) SetAttributes(v map[string]*string) *GetDigitalEmployeeResponseBody {
	s.Attributes = v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetChannel(v string) *GetDigitalEmployeeResponseBody {
	s.Channel = &v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetCreateTime(v string) *GetDigitalEmployeeResponseBody {
	s.CreateTime = &v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetDefaultRule(v string) *GetDigitalEmployeeResponseBody {
	s.DefaultRule = &v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetDescription(v string) *GetDigitalEmployeeResponseBody {
	s.Description = &v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetDisplayName(v string) *GetDigitalEmployeeResponseBody {
	s.DisplayName = &v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetEmployeeType(v string) *GetDigitalEmployeeResponseBody {
	s.EmployeeType = &v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetKnowledges(v *GetDigitalEmployeeResponseBodyKnowledges) *GetDigitalEmployeeResponseBody {
	s.Knowledges = v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetName(v string) *GetDigitalEmployeeResponseBody {
	s.Name = &v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetRegionId(v string) *GetDigitalEmployeeResponseBody {
	s.RegionId = &v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetRequestId(v string) *GetDigitalEmployeeResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetResourceGroupId(v string) *GetDigitalEmployeeResponseBody {
	s.ResourceGroupId = &v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetRoleArn(v string) *GetDigitalEmployeeResponseBody {
	s.RoleArn = &v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetSandboxNetworkPolicy(v *GetDigitalEmployeeResponseBodySandboxNetworkPolicy) *GetDigitalEmployeeResponseBody {
	s.SandboxNetworkPolicy = v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetStatus(v int32) *GetDigitalEmployeeResponseBody {
	s.Status = &v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetTags(v []*Tag) *GetDigitalEmployeeResponseBody {
	s.Tags = v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetToolPolicy(v *GetDigitalEmployeeResponseBodyToolPolicy) *GetDigitalEmployeeResponseBody {
	s.ToolPolicy = v
	return s
}

func (s *GetDigitalEmployeeResponseBody) SetUpdateTime(v string) *GetDigitalEmployeeResponseBody {
	s.UpdateTime = &v
	return s
}

func (s *GetDigitalEmployeeResponseBody) Validate() error {
	if s.Knowledges != nil {
		if err := s.Knowledges.Validate(); err != nil {
			return err
		}
	}
	if s.SandboxNetworkPolicy != nil {
		if err := s.SandboxNetworkPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ToolPolicy != nil {
		if err := s.ToolPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDigitalEmployeeResponseBodyKnowledges struct {
	// The list of Model Studio knowledge bases.
	Bailian []*GetDigitalEmployeeResponseBodyKnowledgesBailian `json:"bailian,omitempty" xml:"bailian,omitempty" type:"Repeated"`
	// The list of SOP knowledge bases.
	Sop []map[string]interface{} `json:"sop,omitempty" xml:"sop,omitempty" type:"Repeated"`
}

func (s GetDigitalEmployeeResponseBodyKnowledges) String() string {
	return dara.Prettify(s)
}

func (s GetDigitalEmployeeResponseBodyKnowledges) GoString() string {
	return s.String()
}

func (s *GetDigitalEmployeeResponseBodyKnowledges) GetBailian() []*GetDigitalEmployeeResponseBodyKnowledgesBailian {
	return s.Bailian
}

func (s *GetDigitalEmployeeResponseBodyKnowledges) GetSop() []map[string]interface{} {
	return s.Sop
}

func (s *GetDigitalEmployeeResponseBodyKnowledges) SetBailian(v []*GetDigitalEmployeeResponseBodyKnowledgesBailian) *GetDigitalEmployeeResponseBodyKnowledges {
	s.Bailian = v
	return s
}

func (s *GetDigitalEmployeeResponseBodyKnowledges) SetSop(v []map[string]interface{}) *GetDigitalEmployeeResponseBodyKnowledges {
	s.Sop = v
	return s
}

func (s *GetDigitalEmployeeResponseBodyKnowledges) Validate() error {
	if s.Bailian != nil {
		for _, item := range s.Bailian {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDigitalEmployeeResponseBodyKnowledgesBailian struct {
	// The attributes of the knowledge base.
	//
	// example:
	//
	// test
	Attributes *string `json:"attributes,omitempty" xml:"attributes,omitempty"`
	// The Model Studio index ID.
	//
	// example:
	//
	// index-xxxx
	IndexId *string `json:"indexId,omitempty" xml:"indexId,omitempty"`
	// The region of the Model Studio knowledge base.
	//
	// example:
	//
	// cn-beijing
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The Model Studio workspace ID.
	//
	// example:
	//
	// llm-xxxxx
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s GetDigitalEmployeeResponseBodyKnowledgesBailian) String() string {
	return dara.Prettify(s)
}

func (s GetDigitalEmployeeResponseBodyKnowledgesBailian) GoString() string {
	return s.String()
}

func (s *GetDigitalEmployeeResponseBodyKnowledgesBailian) GetAttributes() *string {
	return s.Attributes
}

func (s *GetDigitalEmployeeResponseBodyKnowledgesBailian) GetIndexId() *string {
	return s.IndexId
}

func (s *GetDigitalEmployeeResponseBodyKnowledgesBailian) GetRegion() *string {
	return s.Region
}

func (s *GetDigitalEmployeeResponseBodyKnowledgesBailian) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetDigitalEmployeeResponseBodyKnowledgesBailian) SetAttributes(v string) *GetDigitalEmployeeResponseBodyKnowledgesBailian {
	s.Attributes = &v
	return s
}

func (s *GetDigitalEmployeeResponseBodyKnowledgesBailian) SetIndexId(v string) *GetDigitalEmployeeResponseBodyKnowledgesBailian {
	s.IndexId = &v
	return s
}

func (s *GetDigitalEmployeeResponseBodyKnowledgesBailian) SetRegion(v string) *GetDigitalEmployeeResponseBodyKnowledgesBailian {
	s.Region = &v
	return s
}

func (s *GetDigitalEmployeeResponseBodyKnowledgesBailian) SetWorkspaceId(v string) *GetDigitalEmployeeResponseBodyKnowledgesBailian {
	s.WorkspaceId = &v
	return s
}

func (s *GetDigitalEmployeeResponseBodyKnowledgesBailian) Validate() error {
	return dara.Validate(s)
}

type GetDigitalEmployeeResponseBodySandboxNetworkPolicy struct {
	// 允许访问的 CIDR 或 IP 列表，最多 50 个。
	AllowCidrs []*string `json:"allowCidrs,omitempty" xml:"allowCidrs,omitempty" type:"Repeated"`
	// 允许访问的 FQDN 列表，最多 50 个。
	AllowFqdns []*string `json:"allowFqdns,omitempty" xml:"allowFqdns,omitempty" type:"Repeated"`
	// 是否启用沙箱网络 ACL。
	//
	// example:
	//
	// false
	EnableAcl *bool `json:"enableAcl,omitempty" xml:"enableAcl,omitempty"`
}

func (s GetDigitalEmployeeResponseBodySandboxNetworkPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetDigitalEmployeeResponseBodySandboxNetworkPolicy) GoString() string {
	return s.String()
}

func (s *GetDigitalEmployeeResponseBodySandboxNetworkPolicy) GetAllowCidrs() []*string {
	return s.AllowCidrs
}

func (s *GetDigitalEmployeeResponseBodySandboxNetworkPolicy) GetAllowFqdns() []*string {
	return s.AllowFqdns
}

func (s *GetDigitalEmployeeResponseBodySandboxNetworkPolicy) GetEnableAcl() *bool {
	return s.EnableAcl
}

func (s *GetDigitalEmployeeResponseBodySandboxNetworkPolicy) SetAllowCidrs(v []*string) *GetDigitalEmployeeResponseBodySandboxNetworkPolicy {
	s.AllowCidrs = v
	return s
}

func (s *GetDigitalEmployeeResponseBodySandboxNetworkPolicy) SetAllowFqdns(v []*string) *GetDigitalEmployeeResponseBodySandboxNetworkPolicy {
	s.AllowFqdns = v
	return s
}

func (s *GetDigitalEmployeeResponseBodySandboxNetworkPolicy) SetEnableAcl(v bool) *GetDigitalEmployeeResponseBodySandboxNetworkPolicy {
	s.EnableAcl = &v
	return s
}

func (s *GetDigitalEmployeeResponseBodySandboxNetworkPolicy) Validate() error {
	return dara.Validate(s)
}

type GetDigitalEmployeeResponseBodyToolPolicy struct {
	// Aliyun MCP 工具调用安全策略配置。
	//
	// example:
	//
	// {"enable":true,"denyPolicy":["ecs:RunCommand","ecs:Delete*"],"autoPassPolicy":["log:Get*","log:List*"],"statements":[{"decision":"user_ack","product":"Sls","apiVersion":"2020-12-30","actions":["log:GetProject","log:CreateDashboard"]}]}
	Aliyun *GetDigitalEmployeeResponseBodyToolPolicyAliyun `json:"aliyun,omitempty" xml:"aliyun,omitempty" type:"Struct"`
	// 数字员工全局工具自动放行策略配置。
	Global *GetDigitalEmployeeResponseBodyToolPolicyGlobal `json:"global,omitempty" xml:"global,omitempty" type:"Struct"`
	// 完整的 Hook 配置列表，按数组顺序加载和执行；每个 Hook 配置一个处理器和一个事件，仅启用且匹配 scope、event 和工具名称时执行。同名 Hook 独立执行。空数组表示不加载数字员工 Hook。
	Hooks []*Hook `json:"hooks,omitempty" xml:"hooks,omitempty" type:"Repeated"`
}

func (s GetDigitalEmployeeResponseBodyToolPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetDigitalEmployeeResponseBodyToolPolicy) GoString() string {
	return s.String()
}

func (s *GetDigitalEmployeeResponseBodyToolPolicy) GetAliyun() *GetDigitalEmployeeResponseBodyToolPolicyAliyun {
	return s.Aliyun
}

func (s *GetDigitalEmployeeResponseBodyToolPolicy) GetGlobal() *GetDigitalEmployeeResponseBodyToolPolicyGlobal {
	return s.Global
}

func (s *GetDigitalEmployeeResponseBodyToolPolicy) GetHooks() []*Hook {
	return s.Hooks
}

func (s *GetDigitalEmployeeResponseBodyToolPolicy) SetAliyun(v *GetDigitalEmployeeResponseBodyToolPolicyAliyun) *GetDigitalEmployeeResponseBodyToolPolicy {
	s.Aliyun = v
	return s
}

func (s *GetDigitalEmployeeResponseBodyToolPolicy) SetGlobal(v *GetDigitalEmployeeResponseBodyToolPolicyGlobal) *GetDigitalEmployeeResponseBodyToolPolicy {
	s.Global = v
	return s
}

func (s *GetDigitalEmployeeResponseBodyToolPolicy) SetHooks(v []*Hook) *GetDigitalEmployeeResponseBodyToolPolicy {
	s.Hooks = v
	return s
}

func (s *GetDigitalEmployeeResponseBodyToolPolicy) Validate() error {
	if s.Aliyun != nil {
		if err := s.Aliyun.Validate(); err != nil {
			return err
		}
	}
	if s.Global != nil {
		if err := s.Global.Validate(); err != nil {
			return err
		}
	}
	if s.Hooks != nil {
		for _, item := range s.Hooks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDigitalEmployeeResponseBodyToolPolicyAliyun struct {
	// 自动放行策略。条目为 RAM Action 字符串，格式为 product:ApiName、product:Prefix	- 或 product:*。命中则自动放行，不走人工确认。为空或不配置时内置只读（Get*、List*、Describe*）自动放行；未命中一律走人工确认（HIL）。
	//
	// example:
	//
	// ["log:Get*","log:List*"]
	AutoPassPolicy []*string `json:"autoPassPolicy,omitempty" xml:"autoPassPolicy,omitempty" type:"Repeated"`
	// 显式拒绝策略，优先级最高。条目为 RAM Action 字符串，格式为 product:ApiName、product:Prefix	- 或 product:*。为空或不配置时不主动拒绝任何操作。STAROps 命中直接拒绝；Pop 侧再做二次兜底。
	//
	// example:
	//
	// ["ecs:RunCommand","ecs:Delete*"]
	DenyPolicy []*string `json:"denyPolicy,omitempty" xml:"denyPolicy,omitempty" type:"Repeated"`
	// 是否启用 Aliyun MCP 工具策略。缺省为启用，仅显式设置为 false 时关闭。
	//
	// example:
	//
	// true
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// Deprecated
	//
	// 已废弃，请改用 denyPolicy 与 autoPassPolicy。过渡期仍会回读。 原说明：Aliyun OpenAPI 工具策略语句列表。
	//
	// example:
	//
	// [{"decision":"user_ack","product":"Sls","apiVersion":"2020-12-30","actions":["log:GetProject","log:CreateDashboard"]}]
	Statements []*GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements `json:"statements,omitempty" xml:"statements,omitempty" type:"Repeated"`
}

func (s GetDigitalEmployeeResponseBodyToolPolicyAliyun) String() string {
	return dara.Prettify(s)
}

func (s GetDigitalEmployeeResponseBodyToolPolicyAliyun) GoString() string {
	return s.String()
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyun) GetAutoPassPolicy() []*string {
	return s.AutoPassPolicy
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyun) GetDenyPolicy() []*string {
	return s.DenyPolicy
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyun) GetEnable() *bool {
	return s.Enable
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyun) GetStatements() []*GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements {
	return s.Statements
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyun) SetAutoPassPolicy(v []*string) *GetDigitalEmployeeResponseBodyToolPolicyAliyun {
	s.AutoPassPolicy = v
	return s
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyun) SetDenyPolicy(v []*string) *GetDigitalEmployeeResponseBodyToolPolicyAliyun {
	s.DenyPolicy = v
	return s
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyun) SetEnable(v bool) *GetDigitalEmployeeResponseBodyToolPolicyAliyun {
	s.Enable = &v
	return s
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyun) SetStatements(v []*GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements) *GetDigitalEmployeeResponseBodyToolPolicyAliyun {
	s.Statements = v
	return s
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyun) Validate() error {
	if s.Statements != nil {
		for _, item := range s.Statements {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements struct {
	// Aliyun OpenAPI Action 列表，格式为 product:ApiName、product:Prefix	- 或 product:*。
	//
	// example:
	//
	// ["log:GetProject","log:CreateDashboard"]
	Actions []*string `json:"actions,omitempty" xml:"actions,omitempty" type:"Repeated"`
	// Deprecated
	//
	// 本条语句对应的 Aliyun OpenAPI API 版本。
	//
	// example:
	//
	// 2020-12-30
	ApiVersion *string `json:"apiVersion,omitempty" xml:"apiVersion,omitempty"`
	// 命中该 API 后的执行策略。
	//
	// example:
	//
	// user_ack
	Decision *string `json:"decision,omitempty" xml:"decision,omitempty"`
	// 本条语句对应的 Aliyun OpenAPI 产品名。
	//
	// example:
	//
	// Sls
	Product *string `json:"product,omitempty" xml:"product,omitempty"`
}

func (s GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements) String() string {
	return dara.Prettify(s)
}

func (s GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements) GoString() string {
	return s.String()
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements) GetActions() []*string {
	return s.Actions
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements) GetApiVersion() *string {
	return s.ApiVersion
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements) GetDecision() *string {
	return s.Decision
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements) GetProduct() *string {
	return s.Product
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements) SetActions(v []*string) *GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements {
	s.Actions = v
	return s
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements) SetApiVersion(v string) *GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements {
	s.ApiVersion = &v
	return s
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements) SetDecision(v string) *GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements {
	s.Decision = &v
	return s
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements) SetProduct(v string) *GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements {
	s.Product = &v
	return s
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyAliyunStatements) Validate() error {
	return dara.Validate(s)
}

type GetDigitalEmployeeResponseBodyToolPolicyGlobal struct {
	// 自动放行规则列表。每项对应 SessionApprovalOptions 的一个选择：version 必填，fullCommand 与 commandPrefix 必须且只能选择一个；commandPrefix 仅包含一个选中的命令前缀。
	//
	// example:
	//
	// [{"version":"v1.0.0","fullCommand":"starops tool list"},{"version":"v1.0.0","commandPrefix":["starops sls"]}]
	AutoPassPolicy []*AutoPassPolicy `json:"autoPassPolicy,omitempty" xml:"autoPassPolicy,omitempty" type:"Repeated"`
}

func (s GetDigitalEmployeeResponseBodyToolPolicyGlobal) String() string {
	return dara.Prettify(s)
}

func (s GetDigitalEmployeeResponseBodyToolPolicyGlobal) GoString() string {
	return s.String()
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyGlobal) GetAutoPassPolicy() []*AutoPassPolicy {
	return s.AutoPassPolicy
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyGlobal) SetAutoPassPolicy(v []*AutoPassPolicy) *GetDigitalEmployeeResponseBodyToolPolicyGlobal {
	s.AutoPassPolicy = v
	return s
}

func (s *GetDigitalEmployeeResponseBodyToolPolicyGlobal) Validate() error {
	if s.AutoPassPolicy != nil {
		for _, item := range s.AutoPassPolicy {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
