// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTaskAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoApply(v bool) *UpdateTaskAttributeRequest
	GetAutoApply() *bool
	SetAutoDestroy(v bool) *UpdateTaskAttributeRequest
	GetAutoDestroy() *bool
	SetClientToken(v string) *UpdateTaskAttributeRequest
	GetClientToken() *string
	SetDescription(v string) *UpdateTaskAttributeRequest
	GetDescription() *string
	SetEngineType(v string) *UpdateTaskAttributeRequest
	GetEngineType() *string
	SetGroupInfo(v *UpdateTaskAttributeRequestGroupInfo) *UpdateTaskAttributeRequest
	GetGroupInfo() *UpdateTaskAttributeRequestGroupInfo
	SetInitModuleState(v bool) *UpdateTaskAttributeRequest
	GetInitModuleState() *bool
	SetModuleVersion(v string) *UpdateTaskAttributeRequest
	GetModuleVersion() *string
	SetName(v string) *UpdateTaskAttributeRequest
	GetName() *string
	SetProtectionStrategy(v []*string) *UpdateTaskAttributeRequest
	GetProtectionStrategy() []*string
	SetRamRole(v string) *UpdateTaskAttributeRequest
	GetRamRole() *string
	SetSkipPropertyValidation(v bool) *UpdateTaskAttributeRequest
	GetSkipPropertyValidation() *bool
	SetSkipRegionValidation(v bool) *UpdateTaskAttributeRequest
	GetSkipRegionValidation() *bool
	SetTags(v []*UpdateTaskAttributeRequestTags) *UpdateTaskAttributeRequest
	GetTags() []*UpdateTaskAttributeRequestTags
	SetTerraformProviderVersion(v string) *UpdateTaskAttributeRequest
	GetTerraformProviderVersion() *string
	SetTerraformVersion(v string) *UpdateTaskAttributeRequest
	GetTerraformVersion() *string
	SetTriggerStrategy(v string) *UpdateTaskAttributeRequest
	GetTriggerStrategy() *string
}

type UpdateTaskAttributeRequest struct {
	// Specifies whether to automatically execute the task. Default value: false.
	//
	// - true: Automatically executes the task (terraform apply) after the preview (terraform plan) is completed, without requiring manual confirmation.
	//
	// - false: Requires manual confirmation to start the execution (terraform apply) after the preview (terraform plan) is completed.
	//
	// example:
	//
	// true
	AutoApply *bool `json:"autoApply,omitempty" xml:"autoApply,omitempty"`
	// Specifies whether to automatically destroy resources after creation. Default value: false.
	//
	// - true: Automatically executes the destroy operation (terraform destroy) after the execution (terraform apply) is completed, without requiring manual confirmation.
	//
	// - false: Performs no operation after the execution (terraform apply) is completed.
	//
	// example:
	//
	// true
	AutoDestroy *bool `json:"autoDestroy,omitempty" xml:"autoDestroy,omitempty"`
	// The idempotency token. Format: [0-9a-zA-Z-]{1,64}. A UUID is recommended.
	//
	// This parameter is required.
	//
	// example:
	//
	// a65451293e64979ba7a4b573950217fe
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// The description.
	//
	// example:
	//
	// this is description
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The task execution engine. If this parameter is omitted, the original value is retained. The engine cannot be switched after the task is created.
	//
	// example:
	//
	// Terraform
	EngineType *string `json:"engineType,omitempty" xml:"engineType,omitempty"`
	// The project group information.
	GroupInfo *UpdateTaskAttributeRequestGroupInfo `json:"groupInfo,omitempty" xml:"groupInfo,omitempty" type:"Struct"`
	// Specifies whether to use a state file. Default value: false. This parameter applies when the template is sourced from resource export. Only one task can use the state file.
	//
	// example:
	//
	// false
	InitModuleState *bool `json:"initModuleState,omitempty" xml:"initModuleState,omitempty"`
	// The template version.
	//
	// example:
	//
	// v1
	ModuleVersion *string `json:"moduleVersion,omitempty" xml:"moduleVersion,omitempty"`
	// The task name. The name must meet the following requirements:
	//
	// - The name must be 2 to 128 characters in length.
	//
	// - The name can contain uppercase and lowercase letters, digits, Chinese characters, hyphens (-), underscores (_), and periods (.). It cannot start or end with a hyphen, underscore, or period.
	//
	// - The name must be unique among the tasks within the current account.
	//
	// example:
	//
	// TaskName
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The list of resource protection policies.
	ProtectionStrategy []*string `json:"protectionStrategy,omitempty" xml:"protectionStrategy,omitempty" type:"Repeated"`
	// The Resource Access Management (RAM) role. The system assumes this role to execute the template when a new job is triggered. This parameter is required when the job trigger method is not manual.
	//
	// example:
	//
	// role
	RamRole *string `json:"ramRole,omitempty" xml:"ramRole,omitempty"`
	// Specifies whether to skip enumeration value validation. Default value: false.
	//
	// example:
	//
	// false
	SkipPropertyValidation *bool `json:"skipPropertyValidation,omitempty" xml:"skipPropertyValidation,omitempty"`
	// Specifies whether to skip region validation. A value of true indicates that region validation is skipped. A value of false indicates that region validation is not skipped.
	SkipRegionValidation *bool `json:"skipRegionValidation,omitempty" xml:"skipRegionValidation,omitempty"`
	// The list of tags for the task.
	Tags []*UpdateTaskAttributeRequestTags `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// The Terraform provider version. You can call the **ListTerraformProviderVersions*	- operation to query the list of supported versions.
	//
	// example:
	//
	// 1.248.0
	TerraformProviderVersion *string `json:"terraformProviderVersion,omitempty" xml:"terraformProviderVersion,omitempty"`
	// The Terraform version. You can call the **ListAvailableTerraformVersions*	- operation to query the list of supported versions. Default value: 1.5.7.
	//
	// example:
	//
	// 1.5.7
	TerraformVersion *string `json:"terraformVersion,omitempty" xml:"terraformVersion,omitempty"`
	// The job trigger method. Valid values:
	//
	// - Manual: Manual trigger. This is the default value.
	//
	// - NewVersion: Triggered when a new version of the template is published.
	//
	// - ParameterSetUpdated: Triggered when the parameter content of the parameter set or the association of the parameter set changes.
	//
	// - Auto: Automatically triggered when a property of the node itself changes, such as creating a node, executing a version, or changing the job trigger policy to Auto.
	//
	// The **ramRole*	- parameter is required when the trigger method is not manual.
	//
	// example:
	//
	// Manual
	TriggerStrategy *string `json:"triggerStrategy,omitempty" xml:"triggerStrategy,omitempty"`
}

func (s UpdateTaskAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTaskAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateTaskAttributeRequest) GetAutoApply() *bool {
	return s.AutoApply
}

func (s *UpdateTaskAttributeRequest) GetAutoDestroy() *bool {
	return s.AutoDestroy
}

func (s *UpdateTaskAttributeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateTaskAttributeRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateTaskAttributeRequest) GetEngineType() *string {
	return s.EngineType
}

func (s *UpdateTaskAttributeRequest) GetGroupInfo() *UpdateTaskAttributeRequestGroupInfo {
	return s.GroupInfo
}

func (s *UpdateTaskAttributeRequest) GetInitModuleState() *bool {
	return s.InitModuleState
}

func (s *UpdateTaskAttributeRequest) GetModuleVersion() *string {
	return s.ModuleVersion
}

func (s *UpdateTaskAttributeRequest) GetName() *string {
	return s.Name
}

func (s *UpdateTaskAttributeRequest) GetProtectionStrategy() []*string {
	return s.ProtectionStrategy
}

func (s *UpdateTaskAttributeRequest) GetRamRole() *string {
	return s.RamRole
}

func (s *UpdateTaskAttributeRequest) GetSkipPropertyValidation() *bool {
	return s.SkipPropertyValidation
}

func (s *UpdateTaskAttributeRequest) GetSkipRegionValidation() *bool {
	return s.SkipRegionValidation
}

func (s *UpdateTaskAttributeRequest) GetTags() []*UpdateTaskAttributeRequestTags {
	return s.Tags
}

func (s *UpdateTaskAttributeRequest) GetTerraformProviderVersion() *string {
	return s.TerraformProviderVersion
}

func (s *UpdateTaskAttributeRequest) GetTerraformVersion() *string {
	return s.TerraformVersion
}

func (s *UpdateTaskAttributeRequest) GetTriggerStrategy() *string {
	return s.TriggerStrategy
}

func (s *UpdateTaskAttributeRequest) SetAutoApply(v bool) *UpdateTaskAttributeRequest {
	s.AutoApply = &v
	return s
}

func (s *UpdateTaskAttributeRequest) SetAutoDestroy(v bool) *UpdateTaskAttributeRequest {
	s.AutoDestroy = &v
	return s
}

func (s *UpdateTaskAttributeRequest) SetClientToken(v string) *UpdateTaskAttributeRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateTaskAttributeRequest) SetDescription(v string) *UpdateTaskAttributeRequest {
	s.Description = &v
	return s
}

func (s *UpdateTaskAttributeRequest) SetEngineType(v string) *UpdateTaskAttributeRequest {
	s.EngineType = &v
	return s
}

func (s *UpdateTaskAttributeRequest) SetGroupInfo(v *UpdateTaskAttributeRequestGroupInfo) *UpdateTaskAttributeRequest {
	s.GroupInfo = v
	return s
}

func (s *UpdateTaskAttributeRequest) SetInitModuleState(v bool) *UpdateTaskAttributeRequest {
	s.InitModuleState = &v
	return s
}

func (s *UpdateTaskAttributeRequest) SetModuleVersion(v string) *UpdateTaskAttributeRequest {
	s.ModuleVersion = &v
	return s
}

func (s *UpdateTaskAttributeRequest) SetName(v string) *UpdateTaskAttributeRequest {
	s.Name = &v
	return s
}

func (s *UpdateTaskAttributeRequest) SetProtectionStrategy(v []*string) *UpdateTaskAttributeRequest {
	s.ProtectionStrategy = v
	return s
}

func (s *UpdateTaskAttributeRequest) SetRamRole(v string) *UpdateTaskAttributeRequest {
	s.RamRole = &v
	return s
}

func (s *UpdateTaskAttributeRequest) SetSkipPropertyValidation(v bool) *UpdateTaskAttributeRequest {
	s.SkipPropertyValidation = &v
	return s
}

func (s *UpdateTaskAttributeRequest) SetSkipRegionValidation(v bool) *UpdateTaskAttributeRequest {
	s.SkipRegionValidation = &v
	return s
}

func (s *UpdateTaskAttributeRequest) SetTags(v []*UpdateTaskAttributeRequestTags) *UpdateTaskAttributeRequest {
	s.Tags = v
	return s
}

func (s *UpdateTaskAttributeRequest) SetTerraformProviderVersion(v string) *UpdateTaskAttributeRequest {
	s.TerraformProviderVersion = &v
	return s
}

func (s *UpdateTaskAttributeRequest) SetTerraformVersion(v string) *UpdateTaskAttributeRequest {
	s.TerraformVersion = &v
	return s
}

func (s *UpdateTaskAttributeRequest) SetTriggerStrategy(v string) *UpdateTaskAttributeRequest {
	s.TriggerStrategy = &v
	return s
}

func (s *UpdateTaskAttributeRequest) Validate() error {
	if s.GroupInfo != nil {
		if err := s.GroupInfo.Validate(); err != nil {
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
	return nil
}

type UpdateTaskAttributeRequestGroupInfo struct {
	// The group ID.
	//
	// example:
	//
	// g-433aead7560571e66e31274ffd3
	GroupId *string `json:"groupId,omitempty" xml:"groupId,omitempty"`
	// The project ID.
	//
	// example:
	//
	// p-433aead75605713865c386cb9d
	ProjectId *string `json:"projectId,omitempty" xml:"projectId,omitempty"`
}

func (s UpdateTaskAttributeRequestGroupInfo) String() string {
	return dara.Prettify(s)
}

func (s UpdateTaskAttributeRequestGroupInfo) GoString() string {
	return s.String()
}

func (s *UpdateTaskAttributeRequestGroupInfo) GetGroupId() *string {
	return s.GroupId
}

func (s *UpdateTaskAttributeRequestGroupInfo) GetProjectId() *string {
	return s.ProjectId
}

func (s *UpdateTaskAttributeRequestGroupInfo) SetGroupId(v string) *UpdateTaskAttributeRequestGroupInfo {
	s.GroupId = &v
	return s
}

func (s *UpdateTaskAttributeRequestGroupInfo) SetProjectId(v string) *UpdateTaskAttributeRequestGroupInfo {
	s.ProjectId = &v
	return s
}

func (s *UpdateTaskAttributeRequestGroupInfo) Validate() error {
	return dara.Validate(s)
}

type UpdateTaskAttributeRequestTags struct {
	// The tag key of the task.
	//
	// example:
	//
	// TestKey
	TagKey *string `json:"tagKey,omitempty" xml:"tagKey,omitempty"`
	// The tag value of the task.
	//
	// example:
	//
	// TestValue
	TagValue *string `json:"tagValue,omitempty" xml:"tagValue,omitempty"`
}

func (s UpdateTaskAttributeRequestTags) String() string {
	return dara.Prettify(s)
}

func (s UpdateTaskAttributeRequestTags) GoString() string {
	return s.String()
}

func (s *UpdateTaskAttributeRequestTags) GetTagKey() *string {
	return s.TagKey
}

func (s *UpdateTaskAttributeRequestTags) GetTagValue() *string {
	return s.TagValue
}

func (s *UpdateTaskAttributeRequestTags) SetTagKey(v string) *UpdateTaskAttributeRequestTags {
	s.TagKey = &v
	return s
}

func (s *UpdateTaskAttributeRequestTags) SetTagValue(v string) *UpdateTaskAttributeRequestTags {
	s.TagValue = &v
	return s
}

func (s *UpdateTaskAttributeRequestTags) Validate() error {
	return dara.Validate(s)
}
