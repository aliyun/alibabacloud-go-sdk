// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDigitalEmployeeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAttributes(v map[string]*string) *CreateDigitalEmployeeRequest
	GetAttributes() map[string]*string
	SetDefaultRule(v string) *CreateDigitalEmployeeRequest
	GetDefaultRule() *string
	SetDescription(v string) *CreateDigitalEmployeeRequest
	GetDescription() *string
	SetDisplayName(v string) *CreateDigitalEmployeeRequest
	GetDisplayName() *string
	SetKnowledges(v *CreateDigitalEmployeeRequestKnowledges) *CreateDigitalEmployeeRequest
	GetKnowledges() *CreateDigitalEmployeeRequestKnowledges
	SetName(v string) *CreateDigitalEmployeeRequest
	GetName() *string
	SetResourceGroupId(v string) *CreateDigitalEmployeeRequest
	GetResourceGroupId() *string
	SetRoleArn(v string) *CreateDigitalEmployeeRequest
	GetRoleArn() *string
	SetSandboxNetworkPolicy(v *CreateDigitalEmployeeRequestSandboxNetworkPolicy) *CreateDigitalEmployeeRequest
	GetSandboxNetworkPolicy() *CreateDigitalEmployeeRequestSandboxNetworkPolicy
	SetTags(v []*Tag) *CreateDigitalEmployeeRequest
	GetTags() []*Tag
	SetToolPolicy(v *CreateDigitalEmployeeRequestToolPolicy) *CreateDigitalEmployeeRequest
	GetToolPolicy() *CreateDigitalEmployeeRequestToolPolicy
}

type CreateDigitalEmployeeRequest struct {
	Attributes map[string]*string `json:"attributes,omitempty" xml:"attributes,omitempty"`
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
	// aaa
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the digital employee.
	//
	// example:
	//
	// digial-employee-test
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The list of knowledge bases.
	Knowledges *CreateDigitalEmployeeRequestKnowledges `json:"knowledges,omitempty" xml:"knowledges,omitempty" type:"Struct"`
	// The name of the digital employee.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-ae******ey
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The Alibaba Cloud Resource Name (ARN) of the RAM role.
	//
	// This parameter is required.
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
	SandboxNetworkPolicy *CreateDigitalEmployeeRequestSandboxNetworkPolicy `json:"sandboxNetworkPolicy,omitempty" xml:"sandboxNetworkPolicy,omitempty" type:"Struct"`
	// The tags.
	Tags []*Tag `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// 数字员工工具调用安全策略配置。
	//
	// example:
	//
	// {"aliyun":{"enable":true,"denyPolicy":["ecs:RunCommand","ecs:Delete*"],"autoPassPolicy":["log:Get*","log:List*"],"statements":[{"decision":"user_ack","product":"Sls","apiVersion":"2020-12-30","actions":["log:GetProject","log:CreateDashboard"]}]}}
	ToolPolicy *CreateDigitalEmployeeRequestToolPolicy `json:"toolPolicy,omitempty" xml:"toolPolicy,omitempty" type:"Struct"`
}

func (s CreateDigitalEmployeeRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDigitalEmployeeRequest) GoString() string {
	return s.String()
}

func (s *CreateDigitalEmployeeRequest) GetAttributes() map[string]*string {
	return s.Attributes
}

func (s *CreateDigitalEmployeeRequest) GetDefaultRule() *string {
	return s.DefaultRule
}

func (s *CreateDigitalEmployeeRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateDigitalEmployeeRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateDigitalEmployeeRequest) GetKnowledges() *CreateDigitalEmployeeRequestKnowledges {
	return s.Knowledges
}

func (s *CreateDigitalEmployeeRequest) GetName() *string {
	return s.Name
}

func (s *CreateDigitalEmployeeRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateDigitalEmployeeRequest) GetRoleArn() *string {
	return s.RoleArn
}

func (s *CreateDigitalEmployeeRequest) GetSandboxNetworkPolicy() *CreateDigitalEmployeeRequestSandboxNetworkPolicy {
	return s.SandboxNetworkPolicy
}

func (s *CreateDigitalEmployeeRequest) GetTags() []*Tag {
	return s.Tags
}

func (s *CreateDigitalEmployeeRequest) GetToolPolicy() *CreateDigitalEmployeeRequestToolPolicy {
	return s.ToolPolicy
}

func (s *CreateDigitalEmployeeRequest) SetAttributes(v map[string]*string) *CreateDigitalEmployeeRequest {
	s.Attributes = v
	return s
}

func (s *CreateDigitalEmployeeRequest) SetDefaultRule(v string) *CreateDigitalEmployeeRequest {
	s.DefaultRule = &v
	return s
}

func (s *CreateDigitalEmployeeRequest) SetDescription(v string) *CreateDigitalEmployeeRequest {
	s.Description = &v
	return s
}

func (s *CreateDigitalEmployeeRequest) SetDisplayName(v string) *CreateDigitalEmployeeRequest {
	s.DisplayName = &v
	return s
}

func (s *CreateDigitalEmployeeRequest) SetKnowledges(v *CreateDigitalEmployeeRequestKnowledges) *CreateDigitalEmployeeRequest {
	s.Knowledges = v
	return s
}

func (s *CreateDigitalEmployeeRequest) SetName(v string) *CreateDigitalEmployeeRequest {
	s.Name = &v
	return s
}

func (s *CreateDigitalEmployeeRequest) SetResourceGroupId(v string) *CreateDigitalEmployeeRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateDigitalEmployeeRequest) SetRoleArn(v string) *CreateDigitalEmployeeRequest {
	s.RoleArn = &v
	return s
}

func (s *CreateDigitalEmployeeRequest) SetSandboxNetworkPolicy(v *CreateDigitalEmployeeRequestSandboxNetworkPolicy) *CreateDigitalEmployeeRequest {
	s.SandboxNetworkPolicy = v
	return s
}

func (s *CreateDigitalEmployeeRequest) SetTags(v []*Tag) *CreateDigitalEmployeeRequest {
	s.Tags = v
	return s
}

func (s *CreateDigitalEmployeeRequest) SetToolPolicy(v *CreateDigitalEmployeeRequestToolPolicy) *CreateDigitalEmployeeRequest {
	s.ToolPolicy = v
	return s
}

func (s *CreateDigitalEmployeeRequest) Validate() error {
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

type CreateDigitalEmployeeRequestKnowledges struct {
	// The list of Bailian knowledge bases.
	Bailian []*CreateDigitalEmployeeRequestKnowledgesBailian `json:"bailian,omitempty" xml:"bailian,omitempty" type:"Repeated"`
	// The list of Standard Operating Procedure (SOP) knowledge bases.
	Sop []map[string]interface{} `json:"sop,omitempty" xml:"sop,omitempty" type:"Repeated"`
}

func (s CreateDigitalEmployeeRequestKnowledges) String() string {
	return dara.Prettify(s)
}

func (s CreateDigitalEmployeeRequestKnowledges) GoString() string {
	return s.String()
}

func (s *CreateDigitalEmployeeRequestKnowledges) GetBailian() []*CreateDigitalEmployeeRequestKnowledgesBailian {
	return s.Bailian
}

func (s *CreateDigitalEmployeeRequestKnowledges) GetSop() []map[string]interface{} {
	return s.Sop
}

func (s *CreateDigitalEmployeeRequestKnowledges) SetBailian(v []*CreateDigitalEmployeeRequestKnowledgesBailian) *CreateDigitalEmployeeRequestKnowledges {
	s.Bailian = v
	return s
}

func (s *CreateDigitalEmployeeRequestKnowledges) SetSop(v []map[string]interface{}) *CreateDigitalEmployeeRequestKnowledges {
	s.Sop = v
	return s
}

func (s *CreateDigitalEmployeeRequestKnowledges) Validate() error {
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

type CreateDigitalEmployeeRequestKnowledgesBailian struct {
	// The properties of the knowledge base.
	//
	// example:
	//
	// test
	Attributes *string `json:"attributes,omitempty" xml:"attributes,omitempty"`
	// The ID of the Bailian index.
	//
	// example:
	//
	// index-xxxx
	IndexId *string `json:"indexId,omitempty" xml:"indexId,omitempty"`
	// The region of the Bailian knowledge base.
	//
	// example:
	//
	// cn-beijing
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The ID of the Bailian workspace.
	//
	// example:
	//
	// llm-xxxxx
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s CreateDigitalEmployeeRequestKnowledgesBailian) String() string {
	return dara.Prettify(s)
}

func (s CreateDigitalEmployeeRequestKnowledgesBailian) GoString() string {
	return s.String()
}

func (s *CreateDigitalEmployeeRequestKnowledgesBailian) GetAttributes() *string {
	return s.Attributes
}

func (s *CreateDigitalEmployeeRequestKnowledgesBailian) GetIndexId() *string {
	return s.IndexId
}

func (s *CreateDigitalEmployeeRequestKnowledgesBailian) GetRegion() *string {
	return s.Region
}

func (s *CreateDigitalEmployeeRequestKnowledgesBailian) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateDigitalEmployeeRequestKnowledgesBailian) SetAttributes(v string) *CreateDigitalEmployeeRequestKnowledgesBailian {
	s.Attributes = &v
	return s
}

func (s *CreateDigitalEmployeeRequestKnowledgesBailian) SetIndexId(v string) *CreateDigitalEmployeeRequestKnowledgesBailian {
	s.IndexId = &v
	return s
}

func (s *CreateDigitalEmployeeRequestKnowledgesBailian) SetRegion(v string) *CreateDigitalEmployeeRequestKnowledgesBailian {
	s.Region = &v
	return s
}

func (s *CreateDigitalEmployeeRequestKnowledgesBailian) SetWorkspaceId(v string) *CreateDigitalEmployeeRequestKnowledgesBailian {
	s.WorkspaceId = &v
	return s
}

func (s *CreateDigitalEmployeeRequestKnowledgesBailian) Validate() error {
	return dara.Validate(s)
}

type CreateDigitalEmployeeRequestSandboxNetworkPolicy struct {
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

func (s CreateDigitalEmployeeRequestSandboxNetworkPolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateDigitalEmployeeRequestSandboxNetworkPolicy) GoString() string {
	return s.String()
}

func (s *CreateDigitalEmployeeRequestSandboxNetworkPolicy) GetAllowCidrs() []*string {
	return s.AllowCidrs
}

func (s *CreateDigitalEmployeeRequestSandboxNetworkPolicy) GetAllowFqdns() []*string {
	return s.AllowFqdns
}

func (s *CreateDigitalEmployeeRequestSandboxNetworkPolicy) GetEnableAcl() *bool {
	return s.EnableAcl
}

func (s *CreateDigitalEmployeeRequestSandboxNetworkPolicy) SetAllowCidrs(v []*string) *CreateDigitalEmployeeRequestSandboxNetworkPolicy {
	s.AllowCidrs = v
	return s
}

func (s *CreateDigitalEmployeeRequestSandboxNetworkPolicy) SetAllowFqdns(v []*string) *CreateDigitalEmployeeRequestSandboxNetworkPolicy {
	s.AllowFqdns = v
	return s
}

func (s *CreateDigitalEmployeeRequestSandboxNetworkPolicy) SetEnableAcl(v bool) *CreateDigitalEmployeeRequestSandboxNetworkPolicy {
	s.EnableAcl = &v
	return s
}

func (s *CreateDigitalEmployeeRequestSandboxNetworkPolicy) Validate() error {
	return dara.Validate(s)
}

type CreateDigitalEmployeeRequestToolPolicy struct {
	// Aliyun MCP 工具调用安全策略配置。
	//
	// example:
	//
	// {"enable":true,"denyPolicy":["ecs:RunCommand","ecs:Delete*"],"autoPassPolicy":["log:Get*","log:List*"],"statements":[{"decision":"user_ack","product":"Sls","apiVersion":"2020-12-30","actions":["log:GetProject","log:CreateDashboard"]}]}
	Aliyun *CreateDigitalEmployeeRequestToolPolicyAliyun `json:"aliyun,omitempty" xml:"aliyun,omitempty" type:"Struct"`
	// 数字员工全局工具自动放行策略配置。
	Global *CreateDigitalEmployeeRequestToolPolicyGlobal `json:"global,omitempty" xml:"global,omitempty" type:"Struct"`
	// 完整的 Hook 配置列表，按数组顺序加载和执行；每个 Hook 配置一个处理器和一个事件，仅启用且匹配 scope、event 和工具名称时执行。同名 Hook 独立执行。空数组表示不加载数字员工 Hook。
	Hooks []*Hook `json:"hooks,omitempty" xml:"hooks,omitempty" type:"Repeated"`
}

func (s CreateDigitalEmployeeRequestToolPolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateDigitalEmployeeRequestToolPolicy) GoString() string {
	return s.String()
}

func (s *CreateDigitalEmployeeRequestToolPolicy) GetAliyun() *CreateDigitalEmployeeRequestToolPolicyAliyun {
	return s.Aliyun
}

func (s *CreateDigitalEmployeeRequestToolPolicy) GetGlobal() *CreateDigitalEmployeeRequestToolPolicyGlobal {
	return s.Global
}

func (s *CreateDigitalEmployeeRequestToolPolicy) GetHooks() []*Hook {
	return s.Hooks
}

func (s *CreateDigitalEmployeeRequestToolPolicy) SetAliyun(v *CreateDigitalEmployeeRequestToolPolicyAliyun) *CreateDigitalEmployeeRequestToolPolicy {
	s.Aliyun = v
	return s
}

func (s *CreateDigitalEmployeeRequestToolPolicy) SetGlobal(v *CreateDigitalEmployeeRequestToolPolicyGlobal) *CreateDigitalEmployeeRequestToolPolicy {
	s.Global = v
	return s
}

func (s *CreateDigitalEmployeeRequestToolPolicy) SetHooks(v []*Hook) *CreateDigitalEmployeeRequestToolPolicy {
	s.Hooks = v
	return s
}

func (s *CreateDigitalEmployeeRequestToolPolicy) Validate() error {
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

type CreateDigitalEmployeeRequestToolPolicyAliyun struct {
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
	Statements []*CreateDigitalEmployeeRequestToolPolicyAliyunStatements `json:"statements,omitempty" xml:"statements,omitempty" type:"Repeated"`
}

func (s CreateDigitalEmployeeRequestToolPolicyAliyun) String() string {
	return dara.Prettify(s)
}

func (s CreateDigitalEmployeeRequestToolPolicyAliyun) GoString() string {
	return s.String()
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyun) GetAutoPassPolicy() []*string {
	return s.AutoPassPolicy
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyun) GetDenyPolicy() []*string {
	return s.DenyPolicy
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyun) GetEnable() *bool {
	return s.Enable
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyun) GetStatements() []*CreateDigitalEmployeeRequestToolPolicyAliyunStatements {
	return s.Statements
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyun) SetAutoPassPolicy(v []*string) *CreateDigitalEmployeeRequestToolPolicyAliyun {
	s.AutoPassPolicy = v
	return s
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyun) SetDenyPolicy(v []*string) *CreateDigitalEmployeeRequestToolPolicyAliyun {
	s.DenyPolicy = v
	return s
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyun) SetEnable(v bool) *CreateDigitalEmployeeRequestToolPolicyAliyun {
	s.Enable = &v
	return s
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyun) SetStatements(v []*CreateDigitalEmployeeRequestToolPolicyAliyunStatements) *CreateDigitalEmployeeRequestToolPolicyAliyun {
	s.Statements = v
	return s
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyun) Validate() error {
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

type CreateDigitalEmployeeRequestToolPolicyAliyunStatements struct {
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

func (s CreateDigitalEmployeeRequestToolPolicyAliyunStatements) String() string {
	return dara.Prettify(s)
}

func (s CreateDigitalEmployeeRequestToolPolicyAliyunStatements) GoString() string {
	return s.String()
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyunStatements) GetActions() []*string {
	return s.Actions
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyunStatements) GetApiVersion() *string {
	return s.ApiVersion
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyunStatements) GetDecision() *string {
	return s.Decision
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyunStatements) GetProduct() *string {
	return s.Product
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyunStatements) SetActions(v []*string) *CreateDigitalEmployeeRequestToolPolicyAliyunStatements {
	s.Actions = v
	return s
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyunStatements) SetApiVersion(v string) *CreateDigitalEmployeeRequestToolPolicyAliyunStatements {
	s.ApiVersion = &v
	return s
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyunStatements) SetDecision(v string) *CreateDigitalEmployeeRequestToolPolicyAliyunStatements {
	s.Decision = &v
	return s
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyunStatements) SetProduct(v string) *CreateDigitalEmployeeRequestToolPolicyAliyunStatements {
	s.Product = &v
	return s
}

func (s *CreateDigitalEmployeeRequestToolPolicyAliyunStatements) Validate() error {
	return dara.Validate(s)
}

type CreateDigitalEmployeeRequestToolPolicyGlobal struct {
	// 自动放行规则列表。每项对应 SessionApprovalOptions 的一个选择：version 必填，fullCommand 与 commandPrefix 必须且只能选择一个；commandPrefix 仅包含一个选中的命令前缀。
	//
	// example:
	//
	// [{"version":"v1.0.0","fullCommand":"starops tool list"},{"version":"v1.0.0","commandPrefix":["starops sls"]}]
	AutoPassPolicy []*AutoPassPolicy `json:"autoPassPolicy,omitempty" xml:"autoPassPolicy,omitempty" type:"Repeated"`
}

func (s CreateDigitalEmployeeRequestToolPolicyGlobal) String() string {
	return dara.Prettify(s)
}

func (s CreateDigitalEmployeeRequestToolPolicyGlobal) GoString() string {
	return s.String()
}

func (s *CreateDigitalEmployeeRequestToolPolicyGlobal) GetAutoPassPolicy() []*AutoPassPolicy {
	return s.AutoPassPolicy
}

func (s *CreateDigitalEmployeeRequestToolPolicyGlobal) SetAutoPassPolicy(v []*AutoPassPolicy) *CreateDigitalEmployeeRequestToolPolicyGlobal {
	s.AutoPassPolicy = v
	return s
}

func (s *CreateDigitalEmployeeRequestToolPolicyGlobal) Validate() error {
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
