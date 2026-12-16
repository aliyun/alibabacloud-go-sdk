// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateProcessDefinitionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApprovalNodes(v []*CreateProcessDefinitionRequestApprovalNodes) *CreateProcessDefinitionRequest
	GetApprovalNodes() []*CreateProcessDefinitionRequestApprovalNodes
	SetClientToken(v string) *CreateProcessDefinitionRequest
	GetClientToken() *string
	SetDescription(v string) *CreateProcessDefinitionRequest
	GetDescription() *string
	SetEnabled(v bool) *CreateProcessDefinitionRequest
	GetEnabled() *bool
	SetName(v string) *CreateProcessDefinitionRequest
	GetName() *string
	SetNotificationServices(v []*CreateProcessDefinitionRequestNotificationServices) *CreateProcessDefinitionRequest
	GetNotificationServices() []*CreateProcessDefinitionRequestNotificationServices
	SetRuleConditions(v []*CreateProcessDefinitionRequestRuleConditions) *CreateProcessDefinitionRequest
	GetRuleConditions() []*CreateProcessDefinitionRequestRuleConditions
	SetSubType(v string) *CreateProcessDefinitionRequest
	GetSubType() *string
	SetType(v string) *CreateProcessDefinitionRequest
	GetType() *string
}

type CreateProcessDefinitionRequest struct {
	// The list of approval nodes.
	//
	// This parameter is required.
	ApprovalNodes []*CreateProcessDefinitionRequestApprovalNodes `json:"ApprovalNodes,omitempty" xml:"ApprovalNodes,omitempty" type:"Repeated"`
	// The client token that is used to ensure idempotence. Use a UUID.
	//
	// example:
	//
	// 0000-ABCD-EFG****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The description of the process definition.
	//
	// This parameter is required.
	//
	// example:
	//
	// This is a sample policy
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to enable the process definition.
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The name of the process definition.
	//
	// This parameter is required.
	//
	// example:
	//
	// My approval policy
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The notification service declarations.
	NotificationServices []*CreateProcessDefinitionRequestNotificationServices `json:"NotificationServices,omitempty" xml:"NotificationServices,omitempty" type:"Repeated"`
	// The list of rule conditions.
	//
	// This parameter is required.
	RuleConditions []*CreateProcessDefinitionRequestRuleConditions `json:"RuleConditions,omitempty" xml:"RuleConditions,omitempty" type:"Repeated"`
	// The subtype. Valid values:
	//
	// - Table
	//
	// - Column
	//
	// - Database
	//
	// - Schema
	//
	// - Default
	//
	// example:
	//
	// Table
	SubType *string `json:"SubType,omitempty" xml:"SubType,omitempty"`
	// The type of the process definition. Valid values:
	//
	// 1. MaxCompute
	//
	// 2. DataService
	//
	// 3. Extension
	//
	// 4. Hologres
	//
	// example:
	//
	// Extension
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateProcessDefinitionRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateProcessDefinitionRequest) GoString() string {
	return s.String()
}

func (s *CreateProcessDefinitionRequest) GetApprovalNodes() []*CreateProcessDefinitionRequestApprovalNodes {
	return s.ApprovalNodes
}

func (s *CreateProcessDefinitionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateProcessDefinitionRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateProcessDefinitionRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateProcessDefinitionRequest) GetName() *string {
	return s.Name
}

func (s *CreateProcessDefinitionRequest) GetNotificationServices() []*CreateProcessDefinitionRequestNotificationServices {
	return s.NotificationServices
}

func (s *CreateProcessDefinitionRequest) GetRuleConditions() []*CreateProcessDefinitionRequestRuleConditions {
	return s.RuleConditions
}

func (s *CreateProcessDefinitionRequest) GetSubType() *string {
	return s.SubType
}

func (s *CreateProcessDefinitionRequest) GetType() *string {
	return s.Type
}

func (s *CreateProcessDefinitionRequest) SetApprovalNodes(v []*CreateProcessDefinitionRequestApprovalNodes) *CreateProcessDefinitionRequest {
	s.ApprovalNodes = v
	return s
}

func (s *CreateProcessDefinitionRequest) SetClientToken(v string) *CreateProcessDefinitionRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateProcessDefinitionRequest) SetDescription(v string) *CreateProcessDefinitionRequest {
	s.Description = &v
	return s
}

func (s *CreateProcessDefinitionRequest) SetEnabled(v bool) *CreateProcessDefinitionRequest {
	s.Enabled = &v
	return s
}

func (s *CreateProcessDefinitionRequest) SetName(v string) *CreateProcessDefinitionRequest {
	s.Name = &v
	return s
}

func (s *CreateProcessDefinitionRequest) SetNotificationServices(v []*CreateProcessDefinitionRequestNotificationServices) *CreateProcessDefinitionRequest {
	s.NotificationServices = v
	return s
}

func (s *CreateProcessDefinitionRequest) SetRuleConditions(v []*CreateProcessDefinitionRequestRuleConditions) *CreateProcessDefinitionRequest {
	s.RuleConditions = v
	return s
}

func (s *CreateProcessDefinitionRequest) SetSubType(v string) *CreateProcessDefinitionRequest {
	s.SubType = &v
	return s
}

func (s *CreateProcessDefinitionRequest) SetType(v string) *CreateProcessDefinitionRequest {
	s.Type = &v
	return s
}

func (s *CreateProcessDefinitionRequest) Validate() error {
	if s.ApprovalNodes != nil {
		for _, item := range s.ApprovalNodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.NotificationServices != nil {
		for _, item := range s.NotificationServices {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RuleConditions != nil {
		for _, item := range s.RuleConditions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateProcessDefinitionRequestApprovalNodes struct {
	// The node approver type. Valid values:
	//
	// - DataWorksProjectRole: workspace role
	//
	// - DataWorksProjectMember: workspace member
	//
	// - TableAdministrator: table owner
	//
	// - TableOrProjectAdministrator: table or workspace administrator
	//
	// - AliyunResourceOwner: Alibaba Cloud account
	//
	// - MaxComputeRole: MaxCompute administrator
	//
	// - DLFAdmin: DlfLegacy administrator
	//
	// - DLFNextAdmin: DLFNext administrator
	//
	// - TenantRole: tenant role
	//
	// - EmrAdministrator: EMR administrator
	//
	// - LindormAdministrator: Lindorm administrator
	//
	// - AliyunRamUser: RAM user
	//
	// example:
	//
	// TableOrProjectAdministrator
	AccountType *string `json:"AccountType,omitempty" xml:"AccountType,omitempty"`
	// The assignees. The semantics vary based on the value of AccountType:
	//
	// - DataWorksProjectMember: specifies the user ID of the workspace member.
	//
	// - DataWorksProjectRole: specifies the code of the workspace role. If a custom workspace role is required, set this parameter to "custom-role" and configure it further in ExtensionProperties.
	//
	// - MaxComputeRole: specifies the MaxCompute role.
	//
	// - TenantRole: specifies the code of the tenant role.
	//
	// - AliyunRamUser: specifies the RAM user ID.
	Assignees []*string `json:"Assignees,omitempty" xml:"Assignees,omitempty" type:"Repeated"`
	// The extension properties. Different additional declarations are required based on the value of AccountType:
	//
	// - DataWorksProjectMember: You must set the user IDs of different workspace members.
	//
	//   - The key is the workspace ID, and the value is the user ID of the workspace member. Separate multiple values with commas (,).
	//
	// - DataWorksProjectRole: You must set the codes of different custom workspace roles.
	//
	//   - The key is the workspace ID, and the value is the code of the custom workspace role. Separate multiple values with commas (,).
	//
	// - MaxComputeRole: You must set the roles under the MaxCompute project.
	//
	//   - The key is the MaxCompute project, and the value is the role name in MaxCompute. Separate multiple values with commas (,).
	//
	// example:
	//
	// {"449656": "role_project_admin,role_project_pe"}
	ExtensionProperties map[string]interface{} `json:"ExtensionProperties,omitempty" xml:"ExtensionProperties,omitempty"`
	// The name of the node.
	//
	// example:
	//
	// default-name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateProcessDefinitionRequestApprovalNodes) String() string {
	return dara.Prettify(s)
}

func (s CreateProcessDefinitionRequestApprovalNodes) GoString() string {
	return s.String()
}

func (s *CreateProcessDefinitionRequestApprovalNodes) GetAccountType() *string {
	return s.AccountType
}

func (s *CreateProcessDefinitionRequestApprovalNodes) GetAssignees() []*string {
	return s.Assignees
}

func (s *CreateProcessDefinitionRequestApprovalNodes) GetExtensionProperties() map[string]interface{} {
	return s.ExtensionProperties
}

func (s *CreateProcessDefinitionRequestApprovalNodes) GetName() *string {
	return s.Name
}

func (s *CreateProcessDefinitionRequestApprovalNodes) SetAccountType(v string) *CreateProcessDefinitionRequestApprovalNodes {
	s.AccountType = &v
	return s
}

func (s *CreateProcessDefinitionRequestApprovalNodes) SetAssignees(v []*string) *CreateProcessDefinitionRequestApprovalNodes {
	s.Assignees = v
	return s
}

func (s *CreateProcessDefinitionRequestApprovalNodes) SetExtensionProperties(v map[string]interface{}) *CreateProcessDefinitionRequestApprovalNodes {
	s.ExtensionProperties = v
	return s
}

func (s *CreateProcessDefinitionRequestApprovalNodes) SetName(v string) *CreateProcessDefinitionRequestApprovalNodes {
	s.Name = &v
	return s
}

func (s *CreateProcessDefinitionRequestApprovalNodes) Validate() error {
	return dara.Validate(s)
}

type CreateProcessDefinitionRequestNotificationServices struct {
	// The notification channel. Valid values:
	//
	// - Mail
	//
	// - Sms
	//
	// - DingRobot
	//
	// - Weixin
	//
	// example:
	//
	// DingRobot
	Channel *string `json:"Channel,omitempty" xml:"Channel,omitempty"`
	// The extended information in JSON format. For example, `{"atAll":"true"}` specifies whether to mention all members.
	//
	// example:
	//
	// {"atAll":"true"}
	Extension *string `json:"Extension,omitempty" xml:"Extension,omitempty"`
	// The receiver. When Channel is set to DingRobot or Weixin, you must specify WebhookUrl.
	//
	// example:
	//
	// https://dingtalk.com
	Receiver *string `json:"Receiver,omitempty" xml:"Receiver,omitempty"`
}

func (s CreateProcessDefinitionRequestNotificationServices) String() string {
	return dara.Prettify(s)
}

func (s CreateProcessDefinitionRequestNotificationServices) GoString() string {
	return s.String()
}

func (s *CreateProcessDefinitionRequestNotificationServices) GetChannel() *string {
	return s.Channel
}

func (s *CreateProcessDefinitionRequestNotificationServices) GetExtension() *string {
	return s.Extension
}

func (s *CreateProcessDefinitionRequestNotificationServices) GetReceiver() *string {
	return s.Receiver
}

func (s *CreateProcessDefinitionRequestNotificationServices) SetChannel(v string) *CreateProcessDefinitionRequestNotificationServices {
	s.Channel = &v
	return s
}

func (s *CreateProcessDefinitionRequestNotificationServices) SetExtension(v string) *CreateProcessDefinitionRequestNotificationServices {
	s.Extension = &v
	return s
}

func (s *CreateProcessDefinitionRequestNotificationServices) SetReceiver(v string) *CreateProcessDefinitionRequestNotificationServices {
	s.Receiver = &v
	return s
}

func (s *CreateProcessDefinitionRequestNotificationServices) Validate() error {
	return dara.Validate(s)
}

type CreateProcessDefinitionRequestRuleConditions struct {
	// The conditional expression, in the format of `((#type==\"typeValue\"))`. Example: `((#odpsProject==\"PX_BEIJING_TEST\"))`.
	//
	// example:
	//
	// ((#odpsProject==\"PX_BEIJING_TEST\"))
	Expression *string `json:"Expression,omitempty" xml:"Expression,omitempty"`
	// The stage in which the rule takes effect. Valid values:
	//
	// - `Deployment`: Used to determine whether the approval policy is matched when an application is submitted.
	//
	// - `Running`: Used to determine whether the approval process is exempted from approval during execution. This value is supported only for the MaxCompute type.
	//
	// example:
	//
	// Deployment
	Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
	// The condition type. Valid values:
	//
	// - `odpsProject`
	//
	// - `hologresInstanceId`
	//
	// - `sensibleLevel`
	//
	// - `tableGuid`
	//
	// - `projectId`
	//
	// example:
	//
	// odpsProject
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateProcessDefinitionRequestRuleConditions) String() string {
	return dara.Prettify(s)
}

func (s CreateProcessDefinitionRequestRuleConditions) GoString() string {
	return s.String()
}

func (s *CreateProcessDefinitionRequestRuleConditions) GetExpression() *string {
	return s.Expression
}

func (s *CreateProcessDefinitionRequestRuleConditions) GetScope() *string {
	return s.Scope
}

func (s *CreateProcessDefinitionRequestRuleConditions) GetType() *string {
	return s.Type
}

func (s *CreateProcessDefinitionRequestRuleConditions) SetExpression(v string) *CreateProcessDefinitionRequestRuleConditions {
	s.Expression = &v
	return s
}

func (s *CreateProcessDefinitionRequestRuleConditions) SetScope(v string) *CreateProcessDefinitionRequestRuleConditions {
	s.Scope = &v
	return s
}

func (s *CreateProcessDefinitionRequestRuleConditions) SetType(v string) *CreateProcessDefinitionRequestRuleConditions {
	s.Type = &v
	return s
}

func (s *CreateProcessDefinitionRequestRuleConditions) Validate() error {
	return dara.Validate(s)
}
