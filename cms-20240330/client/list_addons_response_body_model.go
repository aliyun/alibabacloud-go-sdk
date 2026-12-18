// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAddonsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAddons(v []*ListAddonsResponseBodyAddons) *ListAddonsResponseBody
	GetAddons() []*ListAddonsResponseBodyAddons
	SetRequestId(v string) *ListAddonsResponseBody
	GetRequestId() *string
}

type ListAddonsResponseBody struct {
	// The list of available add-ons.
	Addons []*ListAddonsResponseBodyAddons `json:"addons,omitempty" xml:"addons,omitempty" type:"Repeated"`
	// Id of the request
	//
	// example:
	//
	// 8FDE2569-626B-5176-9844-28877A*****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListAddonsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAddonsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAddonsResponseBody) GetAddons() []*ListAddonsResponseBodyAddons {
	return s.Addons
}

func (s *ListAddonsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAddonsResponseBody) SetAddons(v []*ListAddonsResponseBodyAddons) *ListAddonsResponseBody {
	s.Addons = v
	return s
}

func (s *ListAddonsResponseBody) SetRequestId(v string) *ListAddonsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAddonsResponseBody) Validate() error {
	if s.Addons != nil {
		for _, item := range s.Addons {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAddonsResponseBodyAddons struct {
	// The alias of the add-on.
	//
	// example:
	//
	// resume_vector_alias
	Alias *string `json:"alias,omitempty" xml:"alias,omitempty"`
	// The list of tags for the add-on.
	Categories []*string `json:"categories,omitempty" xml:"categories,omitempty" type:"Repeated"`
	// The list of dashboards.
	Dashboards []*ListAddonsResponseBodyAddonsDashboards `json:"dashboards,omitempty" xml:"dashboards,omitempty" type:"Repeated"`
	// The description.
	//
	// example:
	//
	// workspace api monitor test
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The list of supported integration policy types.
	Environments []*ListAddonsResponseBodyAddonsEnvironments `json:"environments,omitempty" xml:"environments,omitempty" type:"Repeated"`
	// The icon URL.
	//
	// example:
	//
	// http://xxxxxxx
	Icon *string `json:"icon,omitempty" xml:"icon,omitempty"`
	// The list of keywords.
	Keywords []*string `json:"keywords,omitempty" xml:"keywords,omitempty" type:"Repeated"`
	// The language.
	//
	// example:
	//
	// zh
	Language *string `json:"language,omitempty" xml:"language,omitempty"`
	// The latest creation time. The time follows the ISO 8601 standard and includes a UTC identifier or time zone offset.
	//
	// example:
	//
	// 2025-09-03T03:15:56Z
	LatestReleaseCreateTime *string `json:"latestReleaseCreateTime,omitempty" xml:"latestReleaseCreateTime,omitempty"`
	// The name of the add-on.
	//
	// example:
	//
	// rum_api_dashboard_explorer_link_metric_set
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Specifies whether the add-on can be installed only once.
	//
	// example:
	//
	// true
	Once *bool `json:"once,omitempty" xml:"once,omitempty"`
	// The add-on scenario.
	//
	// example:
	//
	// middleware
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
	// The add-on version.
	//
	// example:
	//
	// 1.2.32
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// The display weight of the add-on.
	//
	// example:
	//
	// 99
	Weight *string `json:"weight,omitempty" xml:"weight,omitempty"`
}

func (s ListAddonsResponseBodyAddons) String() string {
	return dara.Prettify(s)
}

func (s ListAddonsResponseBodyAddons) GoString() string {
	return s.String()
}

func (s *ListAddonsResponseBodyAddons) GetAlias() *string {
	return s.Alias
}

func (s *ListAddonsResponseBodyAddons) GetCategories() []*string {
	return s.Categories
}

func (s *ListAddonsResponseBodyAddons) GetDashboards() []*ListAddonsResponseBodyAddonsDashboards {
	return s.Dashboards
}

func (s *ListAddonsResponseBodyAddons) GetDescription() *string {
	return s.Description
}

func (s *ListAddonsResponseBodyAddons) GetEnvironments() []*ListAddonsResponseBodyAddonsEnvironments {
	return s.Environments
}

func (s *ListAddonsResponseBodyAddons) GetIcon() *string {
	return s.Icon
}

func (s *ListAddonsResponseBodyAddons) GetKeywords() []*string {
	return s.Keywords
}

func (s *ListAddonsResponseBodyAddons) GetLanguage() *string {
	return s.Language
}

func (s *ListAddonsResponseBodyAddons) GetLatestReleaseCreateTime() *string {
	return s.LatestReleaseCreateTime
}

func (s *ListAddonsResponseBodyAddons) GetName() *string {
	return s.Name
}

func (s *ListAddonsResponseBodyAddons) GetOnce() *bool {
	return s.Once
}

func (s *ListAddonsResponseBodyAddons) GetScene() *string {
	return s.Scene
}

func (s *ListAddonsResponseBodyAddons) GetVersion() *string {
	return s.Version
}

func (s *ListAddonsResponseBodyAddons) GetWeight() *string {
	return s.Weight
}

func (s *ListAddonsResponseBodyAddons) SetAlias(v string) *ListAddonsResponseBodyAddons {
	s.Alias = &v
	return s
}

func (s *ListAddonsResponseBodyAddons) SetCategories(v []*string) *ListAddonsResponseBodyAddons {
	s.Categories = v
	return s
}

func (s *ListAddonsResponseBodyAddons) SetDashboards(v []*ListAddonsResponseBodyAddonsDashboards) *ListAddonsResponseBodyAddons {
	s.Dashboards = v
	return s
}

func (s *ListAddonsResponseBodyAddons) SetDescription(v string) *ListAddonsResponseBodyAddons {
	s.Description = &v
	return s
}

func (s *ListAddonsResponseBodyAddons) SetEnvironments(v []*ListAddonsResponseBodyAddonsEnvironments) *ListAddonsResponseBodyAddons {
	s.Environments = v
	return s
}

func (s *ListAddonsResponseBodyAddons) SetIcon(v string) *ListAddonsResponseBodyAddons {
	s.Icon = &v
	return s
}

func (s *ListAddonsResponseBodyAddons) SetKeywords(v []*string) *ListAddonsResponseBodyAddons {
	s.Keywords = v
	return s
}

func (s *ListAddonsResponseBodyAddons) SetLanguage(v string) *ListAddonsResponseBodyAddons {
	s.Language = &v
	return s
}

func (s *ListAddonsResponseBodyAddons) SetLatestReleaseCreateTime(v string) *ListAddonsResponseBodyAddons {
	s.LatestReleaseCreateTime = &v
	return s
}

func (s *ListAddonsResponseBodyAddons) SetName(v string) *ListAddonsResponseBodyAddons {
	s.Name = &v
	return s
}

func (s *ListAddonsResponseBodyAddons) SetOnce(v bool) *ListAddonsResponseBodyAddons {
	s.Once = &v
	return s
}

func (s *ListAddonsResponseBodyAddons) SetScene(v string) *ListAddonsResponseBodyAddons {
	s.Scene = &v
	return s
}

func (s *ListAddonsResponseBodyAddons) SetVersion(v string) *ListAddonsResponseBodyAddons {
	s.Version = &v
	return s
}

func (s *ListAddonsResponseBodyAddons) SetWeight(v string) *ListAddonsResponseBodyAddons {
	s.Weight = &v
	return s
}

func (s *ListAddonsResponseBodyAddons) Validate() error {
	if s.Dashboards != nil {
		for _, item := range s.Dashboards {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Environments != nil {
		for _, item := range s.Environments {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAddonsResponseBodyAddonsDashboards struct {
	// The dashboard description.
	//
	// example:
	//
	// test
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The dashboard name.
	//
	// example:
	//
	// rum_view_link_rum_api
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The URL of the dashboard preview image.
	//
	// example:
	//
	// http://xxxxxxx
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s ListAddonsResponseBodyAddonsDashboards) String() string {
	return dara.Prettify(s)
}

func (s ListAddonsResponseBodyAddonsDashboards) GoString() string {
	return s.String()
}

func (s *ListAddonsResponseBodyAddonsDashboards) GetDescription() *string {
	return s.Description
}

func (s *ListAddonsResponseBodyAddonsDashboards) GetName() *string {
	return s.Name
}

func (s *ListAddonsResponseBodyAddonsDashboards) GetUrl() *string {
	return s.Url
}

func (s *ListAddonsResponseBodyAddonsDashboards) SetDescription(v string) *ListAddonsResponseBodyAddonsDashboards {
	s.Description = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsDashboards) SetName(v string) *ListAddonsResponseBodyAddonsDashboards {
	s.Name = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsDashboards) SetUrl(v string) *ListAddonsResponseBodyAddonsDashboards {
	s.Url = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsDashboards) Validate() error {
	return dara.Validate(s)
}

type ListAddonsResponseBodyAddonsEnvironments struct {
	// The list of associated common schemas.
	CommonSchemaRefs []*ListAddonsResponseBodyAddonsEnvironmentsCommonSchemaRefs `json:"commonSchemaRefs,omitempty" xml:"commonSchemaRefs,omitempty" type:"Repeated"`
	// The list of dependencies for the add-on.
	Dependencies *ListAddonsResponseBodyAddonsEnvironmentsDependencies `json:"dependencies,omitempty" xml:"dependencies,omitempty" type:"Struct"`
	// The description of the integration policy type.
	//
	// example:
	//
	// o11y-demo-cn-heyuan
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Specifies whether the integration policy type is enabled.
	//
	// example:
	//
	// false
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The label of the integration policy type.
	//
	// example:
	//
	// Container environment
	Label *string `json:"label,omitempty" xml:"label,omitempty"`
	// The name of the integration policy type.
	//
	// example:
	//
	// CS
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The integration policy configurations.
	Policies *ListAddonsResponseBodyAddonsEnvironmentsPolicies `json:"policies,omitempty" xml:"policies,omitempty" type:"Struct"`
	// The Integration Center policy type.
	//
	// example:
	//
	// CS
	PolicyType *string `json:"policyType,omitempty" xml:"policyType,omitempty"`
}

func (s ListAddonsResponseBodyAddonsEnvironments) String() string {
	return dara.Prettify(s)
}

func (s ListAddonsResponseBodyAddonsEnvironments) GoString() string {
	return s.String()
}

func (s *ListAddonsResponseBodyAddonsEnvironments) GetCommonSchemaRefs() []*ListAddonsResponseBodyAddonsEnvironmentsCommonSchemaRefs {
	return s.CommonSchemaRefs
}

func (s *ListAddonsResponseBodyAddonsEnvironments) GetDependencies() *ListAddonsResponseBodyAddonsEnvironmentsDependencies {
	return s.Dependencies
}

func (s *ListAddonsResponseBodyAddonsEnvironments) GetDescription() *string {
	return s.Description
}

func (s *ListAddonsResponseBodyAddonsEnvironments) GetEnable() *bool {
	return s.Enable
}

func (s *ListAddonsResponseBodyAddonsEnvironments) GetLabel() *string {
	return s.Label
}

func (s *ListAddonsResponseBodyAddonsEnvironments) GetName() *string {
	return s.Name
}

func (s *ListAddonsResponseBodyAddonsEnvironments) GetPolicies() *ListAddonsResponseBodyAddonsEnvironmentsPolicies {
	return s.Policies
}

func (s *ListAddonsResponseBodyAddonsEnvironments) GetPolicyType() *string {
	return s.PolicyType
}

func (s *ListAddonsResponseBodyAddonsEnvironments) SetCommonSchemaRefs(v []*ListAddonsResponseBodyAddonsEnvironmentsCommonSchemaRefs) *ListAddonsResponseBodyAddonsEnvironments {
	s.CommonSchemaRefs = v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironments) SetDependencies(v *ListAddonsResponseBodyAddonsEnvironmentsDependencies) *ListAddonsResponseBodyAddonsEnvironments {
	s.Dependencies = v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironments) SetDescription(v string) *ListAddonsResponseBodyAddonsEnvironments {
	s.Description = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironments) SetEnable(v bool) *ListAddonsResponseBodyAddonsEnvironments {
	s.Enable = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironments) SetLabel(v string) *ListAddonsResponseBodyAddonsEnvironments {
	s.Label = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironments) SetName(v string) *ListAddonsResponseBodyAddonsEnvironments {
	s.Name = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironments) SetPolicies(v *ListAddonsResponseBodyAddonsEnvironmentsPolicies) *ListAddonsResponseBodyAddonsEnvironments {
	s.Policies = v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironments) SetPolicyType(v string) *ListAddonsResponseBodyAddonsEnvironments {
	s.PolicyType = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironments) Validate() error {
	if s.CommonSchemaRefs != nil {
		for _, item := range s.CommonSchemaRefs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Dependencies != nil {
		if err := s.Dependencies.Validate(); err != nil {
			return err
		}
	}
	if s.Policies != nil {
		if err := s.Policies.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAddonsResponseBodyAddonsEnvironmentsCommonSchemaRefs struct {
	// The group name of the common schema.
	//
	// example:
	//
	// acs-ecs
	Group *string `json:"group,omitempty" xml:"group,omitempty"`
	// The version of the common schema.
	//
	// example:
	//
	// 0.1.4
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s ListAddonsResponseBodyAddonsEnvironmentsCommonSchemaRefs) String() string {
	return dara.Prettify(s)
}

func (s ListAddonsResponseBodyAddonsEnvironmentsCommonSchemaRefs) GoString() string {
	return s.String()
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsCommonSchemaRefs) GetGroup() *string {
	return s.Group
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsCommonSchemaRefs) GetVersion() *string {
	return s.Version
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsCommonSchemaRefs) SetGroup(v string) *ListAddonsResponseBodyAddonsEnvironmentsCommonSchemaRefs {
	s.Group = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsCommonSchemaRefs) SetVersion(v string) *ListAddonsResponseBodyAddonsEnvironmentsCommonSchemaRefs {
	s.Version = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsCommonSchemaRefs) Validate() error {
	return dara.Validate(s)
}

type ListAddonsResponseBodyAddonsEnvironmentsDependencies struct {
	// The supported cluster types.
	ClusterTypes []*string `json:"clusterTypes,omitempty" xml:"clusterTypes,omitempty" type:"Repeated"`
	// The probes required for integration dependencies.
	//
	// example:
	//
	// {"metric-agent":true}
	Features map[string]*bool `json:"features,omitempty" xml:"features,omitempty"`
	// The list of dependent services.
	Services []*string `json:"services,omitempty" xml:"services,omitempty" type:"Repeated"`
}

func (s ListAddonsResponseBodyAddonsEnvironmentsDependencies) String() string {
	return dara.Prettify(s)
}

func (s ListAddonsResponseBodyAddonsEnvironmentsDependencies) GoString() string {
	return s.String()
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsDependencies) GetClusterTypes() []*string {
	return s.ClusterTypes
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsDependencies) GetFeatures() map[string]*bool {
	return s.Features
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsDependencies) GetServices() []*string {
	return s.Services
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsDependencies) SetClusterTypes(v []*string) *ListAddonsResponseBodyAddonsEnvironmentsDependencies {
	s.ClusterTypes = v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsDependencies) SetFeatures(v map[string]*bool) *ListAddonsResponseBodyAddonsEnvironmentsDependencies {
	s.Features = v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsDependencies) SetServices(v []*string) *ListAddonsResponseBodyAddonsEnvironmentsDependencies {
	s.Services = v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsDependencies) Validate() error {
	return dara.Validate(s)
}

type ListAddonsResponseBodyAddonsEnvironmentsPolicies struct {
	// The enabling status of the default policy for alert rules.
	//
	// example:
	//
	// RUNNING
	AlertDefaultStatus *string `json:"alertDefaultStatus,omitempty" xml:"alertDefaultStatus,omitempty"`
	// The policy for binding entities in this environment. This is used to determine the Alibaba Cloud service corresponding to the add-on, and whether to integrate by entity group or single entity.
	BindEntity *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity `json:"bindEntity,omitempty" xml:"bindEntity,omitempty" type:"Struct"`
	// Specifies whether to install the add-on by default.
	//
	// example:
	//
	// true
	DefaultInstall *bool `json:"defaultInstall,omitempty" xml:"defaultInstall,omitempty"`
	// Specifies whether to assign a service account for communication with the console API.
	//
	// example:
	//
	// true
	EnableServiceAccount *bool `json:"enableServiceAccount,omitempty" xml:"enableServiceAccount,omitempty"`
	// The metric check rules.
	MetricCheckRule *ListAddonsResponseBodyAddonsEnvironmentsPoliciesMetricCheckRule `json:"metricCheckRule,omitempty" xml:"metricCheckRule,omitempty" type:"Struct"`
	// Specifies whether to initiate a pod restart guide immediately after the plug-in is installed during integration.
	//
	// example:
	//
	// true
	NeedRestartAfterIntegration *bool `json:"needRestartAfterIntegration,omitempty" xml:"needRestartAfterIntegration,omitempty"`
	// The supported protocol types in the configuration.
	Protocols []*ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols `json:"protocols,omitempty" xml:"protocols,omitempty" type:"Repeated"`
	// The name of the target add-on.
	//
	// example:
	//
	// cloud-acs-ecs
	TargetAddonName *string `json:"targetAddonName,omitempty" xml:"targetAddonName,omitempty"`
}

func (s ListAddonsResponseBodyAddonsEnvironmentsPolicies) String() string {
	return dara.Prettify(s)
}

func (s ListAddonsResponseBodyAddonsEnvironmentsPolicies) GoString() string {
	return s.String()
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) GetAlertDefaultStatus() *string {
	return s.AlertDefaultStatus
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) GetBindEntity() *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity {
	return s.BindEntity
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) GetDefaultInstall() *bool {
	return s.DefaultInstall
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) GetEnableServiceAccount() *bool {
	return s.EnableServiceAccount
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) GetMetricCheckRule() *ListAddonsResponseBodyAddonsEnvironmentsPoliciesMetricCheckRule {
	return s.MetricCheckRule
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) GetNeedRestartAfterIntegration() *bool {
	return s.NeedRestartAfterIntegration
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) GetProtocols() []*ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols {
	return s.Protocols
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) GetTargetAddonName() *string {
	return s.TargetAddonName
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) SetAlertDefaultStatus(v string) *ListAddonsResponseBodyAddonsEnvironmentsPolicies {
	s.AlertDefaultStatus = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) SetBindEntity(v *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity) *ListAddonsResponseBodyAddonsEnvironmentsPolicies {
	s.BindEntity = v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) SetDefaultInstall(v bool) *ListAddonsResponseBodyAddonsEnvironmentsPolicies {
	s.DefaultInstall = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) SetEnableServiceAccount(v bool) *ListAddonsResponseBodyAddonsEnvironmentsPolicies {
	s.EnableServiceAccount = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) SetMetricCheckRule(v *ListAddonsResponseBodyAddonsEnvironmentsPoliciesMetricCheckRule) *ListAddonsResponseBodyAddonsEnvironmentsPolicies {
	s.MetricCheckRule = v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) SetNeedRestartAfterIntegration(v bool) *ListAddonsResponseBodyAddonsEnvironmentsPolicies {
	s.NeedRestartAfterIntegration = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) SetProtocols(v []*ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols) *ListAddonsResponseBodyAddonsEnvironmentsPolicies {
	s.Protocols = v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) SetTargetAddonName(v string) *ListAddonsResponseBodyAddonsEnvironmentsPolicies {
	s.TargetAddonName = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPolicies) Validate() error {
	if s.BindEntity != nil {
		if err := s.BindEntity.Validate(); err != nil {
			return err
		}
	}
	if s.MetricCheckRule != nil {
		if err := s.MetricCheckRule.Validate(); err != nil {
			return err
		}
	}
	if s.Protocols != nil {
		for _, item := range s.Protocols {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity struct {
	// If this parameter is set to true, the integration is performed by entity group, and the policy associated with the EntityGroup is written. If the entity type is not configured, it does not represent a specific Alibaba Cloud service.
	EntityGroupMode *bool `json:"entityGroupMode,omitempty" xml:"entityGroupMode,omitempty"`
	// The type of the bound entity. In the Cloud environment, this is used to categorize the add-on into an Alibaba Cloud service.
	//
	// example:
	//
	// acs.ecs.instance
	EntityType *string `json:"entityType,omitempty" xml:"entityType,omitempty"`
	// If this parameter is set to true, the integration is performed by single entity. If vpcIdFieldKey is specified, the entity is integrated into the policy corresponding to the VPC of the entity. Otherwise, the entity is integrated into the default policy of the Alibaba Cloud service.
	SingleEntityMode *bool `json:"singleEntityMode,omitempty" xml:"singleEntityMode,omitempty"`
	// The name of the field that represents the VPC ID on the entity. After this field is specified, a single entity is integrated into the policy associated with this VPC.
	//
	// example:
	//
	// vpcId
	VpcIdFieldKey *string `json:"vpcIdFieldKey,omitempty" xml:"vpcIdFieldKey,omitempty"`
}

func (s ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity) String() string {
	return dara.Prettify(s)
}

func (s ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity) GoString() string {
	return s.String()
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity) GetEntityGroupMode() *bool {
	return s.EntityGroupMode
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity) GetEntityType() *string {
	return s.EntityType
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity) GetSingleEntityMode() *bool {
	return s.SingleEntityMode
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity) GetVpcIdFieldKey() *string {
	return s.VpcIdFieldKey
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity) SetEntityGroupMode(v bool) *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity {
	s.EntityGroupMode = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity) SetEntityType(v string) *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity {
	s.EntityType = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity) SetSingleEntityMode(v bool) *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity {
	s.SingleEntityMode = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity) SetVpcIdFieldKey(v string) *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity {
	s.VpcIdFieldKey = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesBindEntity) Validate() error {
	return dara.Validate(s)
}

type ListAddonsResponseBodyAddonsEnvironmentsPoliciesMetricCheckRule struct {
	// The list of PromQL query statements.
	PromQL []*string `json:"promQL,omitempty" xml:"promQL,omitempty" type:"Repeated"`
}

func (s ListAddonsResponseBodyAddonsEnvironmentsPoliciesMetricCheckRule) String() string {
	return dara.Prettify(s)
}

func (s ListAddonsResponseBodyAddonsEnvironmentsPoliciesMetricCheckRule) GoString() string {
	return s.String()
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesMetricCheckRule) GetPromQL() []*string {
	return s.PromQL
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesMetricCheckRule) SetPromQL(v []*string) *ListAddonsResponseBodyAddonsEnvironmentsPoliciesMetricCheckRule {
	s.PromQL = v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesMetricCheckRule) Validate() error {
	return dara.Validate(s)
}

type ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols struct {
	// The protocol description.
	//
	// example:
	//
	// Support OpenTelemetry Protocal
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The icon URL.
	//
	// example:
	//
	// http://xxxxxxx
	Icon *string `json:"icon,omitempty" xml:"icon,omitempty"`
	// The display name of the protocol.
	//
	// example:
	//
	// OpenTelemetry
	Label *string `json:"label,omitempty" xml:"label,omitempty"`
	// The protocol name.
	//
	// example:
	//
	// openTelemetry
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols) String() string {
	return dara.Prettify(s)
}

func (s ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols) GoString() string {
	return s.String()
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols) GetDescription() *string {
	return s.Description
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols) GetIcon() *string {
	return s.Icon
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols) GetLabel() *string {
	return s.Label
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols) GetName() *string {
	return s.Name
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols) SetDescription(v string) *ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols {
	s.Description = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols) SetIcon(v string) *ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols {
	s.Icon = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols) SetLabel(v string) *ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols {
	s.Label = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols) SetName(v string) *ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols {
	s.Name = &v
	return s
}

func (s *ListAddonsResponseBodyAddonsEnvironmentsPoliciesProtocols) Validate() error {
	return dara.Validate(s)
}
