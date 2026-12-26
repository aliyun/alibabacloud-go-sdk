// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModelApiApiInfo interface {
	dara.Model
	String() string
	GoString() string
	SetAgentProtocols(v []*string) *ModelApiApiInfo
	GetAgentProtocols() []*string
	SetBasePath(v string) *ModelApiApiInfo
	GetBasePath() *string
	SetCreationClientToken(v string) *ModelApiApiInfo
	GetCreationClientToken() *string
	SetDeleteStatus(v string) *ModelApiApiInfo
	GetDeleteStatus() *string
	SetDeployCntMap(v map[string]*ModelApiApiInfoDeployCntMapValue) *ModelApiApiInfo
	GetDeployCntMap() map[string]*ModelApiApiInfoDeployCntMapValue
	SetDeployErrorMessage(v string) *ModelApiApiInfo
	GetDeployErrorMessage() *string
	SetDescription(v string) *ModelApiApiInfo
	GetDescription() *string
	SetDomainIds(v []*string) *ModelApiApiInfo
	GetDomainIds() []*string
	SetDomainInfos(v []*ModelApiDomainInfo) *ModelApiApiInfo
	GetDomainInfos() []*ModelApiDomainInfo
	SetEnableAuth(v bool) *ModelApiApiInfo
	GetEnableAuth() *bool
	SetEnvironmentId(v string) *ModelApiApiInfo
	GetEnvironmentId() *string
	SetGatewayId(v string) *ModelApiApiInfo
	GetGatewayId() *string
	SetGatewayInfo(v *GatewayInfo) *ModelApiApiInfo
	GetGatewayInfo() *GatewayInfo
	SetHttpApiId(v string) *ModelApiApiInfo
	GetHttpApiId() *string
	SetIngressInfo(v *ModelApiApiInfoIngressInfo) *ModelApiApiInfo
	GetIngressInfo() *ModelApiApiInfoIngressInfo
	SetModelApiInfo(v *ModelApiApiInfoModelApiInfo) *ModelApiApiInfo
	GetModelApiInfo() *ModelApiApiInfoModelApiInfo
	SetModelCardRuntimeDiagnostics(v []*ModelApiApiInfoModelCardRuntimeDiagnostics) *ModelApiApiInfo
	GetModelCardRuntimeDiagnostics() []*ModelApiApiInfoModelCardRuntimeDiagnostics
	SetModelCategory(v string) *ModelApiApiInfo
	GetModelCategory() *string
	SetName(v string) *ModelApiApiInfo
	GetName() *string
	SetPolicyConfigs(v []*ModelApiPolicyConfig) *ModelApiApiInfo
	GetPolicyConfigs() []*ModelApiPolicyConfig
	SetProtocols(v []*string) *ModelApiApiInfo
	GetProtocols() []*string
	SetPublishedEndpoints(v []*ModelApiApiInfoPublishedEndpoints) *ModelApiApiInfo
	GetPublishedEndpoints() []*ModelApiApiInfoPublishedEndpoints
	SetPublishedExecution(v *ModelApiApiInfoPublishedExecution) *ModelApiApiInfo
	GetPublishedExecution() *ModelApiApiInfoPublishedExecution
	SetResourceGroupId(v string) *ModelApiApiInfo
	GetResourceGroupId() *string
	SetStatus(v string) *ModelApiApiInfo
	GetStatus() *string
	SetType(v string) *ModelApiApiInfo
	GetType() *string
	SetVersionInfo(v *HttpApiVersionInfo) *ModelApiApiInfo
	GetVersionInfo() *HttpApiVersionInfo
}

type ModelApiApiInfo struct {
	// The collection of agent protocols for the model API.
	AgentProtocols []*string `json:"agentProtocols,omitempty" xml:"agentProtocols,omitempty" type:"Repeated"`
	// The API base path.
	//
	// example:
	//
	// /v1
	BasePath *string `json:"basePath,omitempty" xml:"basePath,omitempty"`
	// The read-only association identifier for creation requests. Returned only within approximately 24 hours after the first persistence upon successful authentication and when uniquely associated with the same instance. Omitted for historical, expired, or ambiguous cases. Do not use this to determine whether publishing or authorization succeeded, and it does not replace idempotent creation records.
	//
	// example:
	//
	// b1907ca4-952c-4c5f-8d1f-0aa6ae339c96
	CreationClientToken *string `json:"creationClientToken,omitempty" xml:"creationClientToken,omitempty"`
	// The read-only and optional deletion status of the new model API. Deleting indicates that the deletion request is accepted but not yet completed. DeleteFailed indicates that the background deletion failed, and you can retry the DeleteModelApi operation with the original clientToken. This field is not returned for normal publishing and historical offlining. The absence of this field does not indicate that the deletion is complete.
	//
	// example:
	//
	// Deleting
	DeleteStatus *string `json:"deleteStatus,omitempty" xml:"deleteStatus,omitempty"`
	// The publication status of the API operation.
	//
	// example:
	//
	// {"example-scope":{"deployedCnt":1,"cnt":1}}
	DeployCntMap map[string]*ModelApiApiInfoDeployCntMapValue `json:"deployCntMap,omitempty" xml:"deployCntMap,omitempty"`
	// The read-only reason for publishing or deletion failure.
	//
	// example:
	//
	// The model configuration is unavailable
	DeployErrorMessage *string `json:"deployErrorMessage,omitempty" xml:"deployErrorMessage,omitempty"`
	// The API description.
	//
	// example:
	//
	// Model API for business integration
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The selected domain IDs.
	DomainIds []*string `json:"domainIds,omitempty" xml:"domainIds,omitempty" type:"Repeated"`
	// The read-only domain name details and default domain name flag.
	DomainInfos []*ModelApiDomainInfo `json:"domainInfos,omitempty" xml:"domainInfos,omitempty" type:"Repeated"`
	// Specifies whether to enable authentication.
	//
	// example:
	//
	// true
	EnableAuth *bool `json:"enableAuth,omitempty" xml:"enableAuth,omitempty"`
	// The read-only default environment ID of the bound instance.
	//
	// example:
	//
	// env-d00000000000000000000
	EnvironmentId *string `json:"environmentId,omitempty" xml:"environmentId,omitempty"`
	// The ID of the gateway instance to which the API belongs.
	//
	// example:
	//
	// gw-d00000000000000000000
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The read-only information of the bound instance.
	GatewayInfo *GatewayInfo `json:"gatewayInfo,omitempty" xml:"gatewayInfo,omitempty"`
	// The model API ID.
	//
	// example:
	//
	// api-xxx
	HttpApiId *string `json:"httpApiId,omitempty" xml:"httpApiId,omitempty"`
	// The HTTP ingress API information.
	IngressInfo *ModelApiApiInfoIngressInfo `json:"ingressInfo,omitempty" xml:"ingressInfo,omitempty" type:"Struct"`
	// The public selection information of the model API.
	ModelApiInfo *ModelApiApiInfoModelApiInfo `json:"modelApiInfo,omitempty" xml:"modelApiInfo,omitempty" type:"Struct"`
	// The read-only runtime diagnostics information of the model card, derived from the original markers of the deployment configuration. This is used only for the readability and diagnosability of abnormal drafts.
	ModelCardRuntimeDiagnostics []*ModelApiApiInfoModelCardRuntimeDiagnostics `json:"modelCardRuntimeDiagnostics,omitempty" xml:"modelCardRuntimeDiagnostics,omitempty" type:"Repeated"`
	// The model category of the model API.
	//
	// example:
	//
	// Text
	ModelCategory *string `json:"modelCategory,omitempty" xml:"modelCategory,omitempty"`
	// The API name.
	//
	// example:
	//
	// test
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The inline configurations for AI request logs and AI security protection.
	PolicyConfigs []*ModelApiPolicyConfig `json:"policyConfigs,omitempty" xml:"policyConfigs,omitempty" type:"Repeated"`
	// The list of API protocols.
	Protocols []*string `json:"protocols,omitempty" xml:"protocols,omitempty" type:"Repeated"`
	// The read-only collection of successfully published path-specific executable models. This collection is empty when the snapshot is missing and does not represent consumer permissions.
	PublishedEndpoints []*ModelApiApiInfoPublishedEndpoints `json:"publishedEndpoints,omitempty" xml:"publishedEndpoints,omitempty" type:"Repeated"`
	// The read-only execution rules of the most recent successful publishing. Fallback order is not inferred when historical evidence is missing.
	PublishedExecution *ModelApiApiInfoPublishedExecution `json:"publishedExecution,omitempty" xml:"publishedExecution,omitempty" type:"Struct"`
	// The resource group ID.
	//
	// example:
	//
	// rg-xxx
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The publishing status on the bound instance. In the new version, Undeploying indicates that deletion is in progress, and UndeployFailed indicates that deletion failed. Refer to deleteStatus to determine whether the operation is a deletion.
	//
	// example:
	//
	// Deployed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The API type.
	//
	// example:
	//
	// LLM
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The API versioning information.
	VersionInfo *HttpApiVersionInfo `json:"versionInfo,omitempty" xml:"versionInfo,omitempty"`
}

func (s ModelApiApiInfo) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfo) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfo) GetAgentProtocols() []*string {
	return s.AgentProtocols
}

func (s *ModelApiApiInfo) GetBasePath() *string {
	return s.BasePath
}

func (s *ModelApiApiInfo) GetCreationClientToken() *string {
	return s.CreationClientToken
}

func (s *ModelApiApiInfo) GetDeleteStatus() *string {
	return s.DeleteStatus
}

func (s *ModelApiApiInfo) GetDeployCntMap() map[string]*ModelApiApiInfoDeployCntMapValue {
	return s.DeployCntMap
}

func (s *ModelApiApiInfo) GetDeployErrorMessage() *string {
	return s.DeployErrorMessage
}

func (s *ModelApiApiInfo) GetDescription() *string {
	return s.Description
}

func (s *ModelApiApiInfo) GetDomainIds() []*string {
	return s.DomainIds
}

func (s *ModelApiApiInfo) GetDomainInfos() []*ModelApiDomainInfo {
	return s.DomainInfos
}

func (s *ModelApiApiInfo) GetEnableAuth() *bool {
	return s.EnableAuth
}

func (s *ModelApiApiInfo) GetEnvironmentId() *string {
	return s.EnvironmentId
}

func (s *ModelApiApiInfo) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ModelApiApiInfo) GetGatewayInfo() *GatewayInfo {
	return s.GatewayInfo
}

func (s *ModelApiApiInfo) GetHttpApiId() *string {
	return s.HttpApiId
}

func (s *ModelApiApiInfo) GetIngressInfo() *ModelApiApiInfoIngressInfo {
	return s.IngressInfo
}

func (s *ModelApiApiInfo) GetModelApiInfo() *ModelApiApiInfoModelApiInfo {
	return s.ModelApiInfo
}

func (s *ModelApiApiInfo) GetModelCardRuntimeDiagnostics() []*ModelApiApiInfoModelCardRuntimeDiagnostics {
	return s.ModelCardRuntimeDiagnostics
}

func (s *ModelApiApiInfo) GetModelCategory() *string {
	return s.ModelCategory
}

func (s *ModelApiApiInfo) GetName() *string {
	return s.Name
}

func (s *ModelApiApiInfo) GetPolicyConfigs() []*ModelApiPolicyConfig {
	return s.PolicyConfigs
}

func (s *ModelApiApiInfo) GetProtocols() []*string {
	return s.Protocols
}

func (s *ModelApiApiInfo) GetPublishedEndpoints() []*ModelApiApiInfoPublishedEndpoints {
	return s.PublishedEndpoints
}

func (s *ModelApiApiInfo) GetPublishedExecution() *ModelApiApiInfoPublishedExecution {
	return s.PublishedExecution
}

func (s *ModelApiApiInfo) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ModelApiApiInfo) GetStatus() *string {
	return s.Status
}

func (s *ModelApiApiInfo) GetType() *string {
	return s.Type
}

func (s *ModelApiApiInfo) GetVersionInfo() *HttpApiVersionInfo {
	return s.VersionInfo
}

func (s *ModelApiApiInfo) SetAgentProtocols(v []*string) *ModelApiApiInfo {
	s.AgentProtocols = v
	return s
}

func (s *ModelApiApiInfo) SetBasePath(v string) *ModelApiApiInfo {
	s.BasePath = &v
	return s
}

func (s *ModelApiApiInfo) SetCreationClientToken(v string) *ModelApiApiInfo {
	s.CreationClientToken = &v
	return s
}

func (s *ModelApiApiInfo) SetDeleteStatus(v string) *ModelApiApiInfo {
	s.DeleteStatus = &v
	return s
}

func (s *ModelApiApiInfo) SetDeployCntMap(v map[string]*ModelApiApiInfoDeployCntMapValue) *ModelApiApiInfo {
	s.DeployCntMap = v
	return s
}

func (s *ModelApiApiInfo) SetDeployErrorMessage(v string) *ModelApiApiInfo {
	s.DeployErrorMessage = &v
	return s
}

func (s *ModelApiApiInfo) SetDescription(v string) *ModelApiApiInfo {
	s.Description = &v
	return s
}

func (s *ModelApiApiInfo) SetDomainIds(v []*string) *ModelApiApiInfo {
	s.DomainIds = v
	return s
}

func (s *ModelApiApiInfo) SetDomainInfos(v []*ModelApiDomainInfo) *ModelApiApiInfo {
	s.DomainInfos = v
	return s
}

func (s *ModelApiApiInfo) SetEnableAuth(v bool) *ModelApiApiInfo {
	s.EnableAuth = &v
	return s
}

func (s *ModelApiApiInfo) SetEnvironmentId(v string) *ModelApiApiInfo {
	s.EnvironmentId = &v
	return s
}

func (s *ModelApiApiInfo) SetGatewayId(v string) *ModelApiApiInfo {
	s.GatewayId = &v
	return s
}

func (s *ModelApiApiInfo) SetGatewayInfo(v *GatewayInfo) *ModelApiApiInfo {
	s.GatewayInfo = v
	return s
}

func (s *ModelApiApiInfo) SetHttpApiId(v string) *ModelApiApiInfo {
	s.HttpApiId = &v
	return s
}

func (s *ModelApiApiInfo) SetIngressInfo(v *ModelApiApiInfoIngressInfo) *ModelApiApiInfo {
	s.IngressInfo = v
	return s
}

func (s *ModelApiApiInfo) SetModelApiInfo(v *ModelApiApiInfoModelApiInfo) *ModelApiApiInfo {
	s.ModelApiInfo = v
	return s
}

func (s *ModelApiApiInfo) SetModelCardRuntimeDiagnostics(v []*ModelApiApiInfoModelCardRuntimeDiagnostics) *ModelApiApiInfo {
	s.ModelCardRuntimeDiagnostics = v
	return s
}

func (s *ModelApiApiInfo) SetModelCategory(v string) *ModelApiApiInfo {
	s.ModelCategory = &v
	return s
}

func (s *ModelApiApiInfo) SetName(v string) *ModelApiApiInfo {
	s.Name = &v
	return s
}

func (s *ModelApiApiInfo) SetPolicyConfigs(v []*ModelApiPolicyConfig) *ModelApiApiInfo {
	s.PolicyConfigs = v
	return s
}

func (s *ModelApiApiInfo) SetProtocols(v []*string) *ModelApiApiInfo {
	s.Protocols = v
	return s
}

func (s *ModelApiApiInfo) SetPublishedEndpoints(v []*ModelApiApiInfoPublishedEndpoints) *ModelApiApiInfo {
	s.PublishedEndpoints = v
	return s
}

func (s *ModelApiApiInfo) SetPublishedExecution(v *ModelApiApiInfoPublishedExecution) *ModelApiApiInfo {
	s.PublishedExecution = v
	return s
}

func (s *ModelApiApiInfo) SetResourceGroupId(v string) *ModelApiApiInfo {
	s.ResourceGroupId = &v
	return s
}

func (s *ModelApiApiInfo) SetStatus(v string) *ModelApiApiInfo {
	s.Status = &v
	return s
}

func (s *ModelApiApiInfo) SetType(v string) *ModelApiApiInfo {
	s.Type = &v
	return s
}

func (s *ModelApiApiInfo) SetVersionInfo(v *HttpApiVersionInfo) *ModelApiApiInfo {
	s.VersionInfo = v
	return s
}

func (s *ModelApiApiInfo) Validate() error {
	if s.DomainInfos != nil {
		for _, item := range s.DomainInfos {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.GatewayInfo != nil {
		if err := s.GatewayInfo.Validate(); err != nil {
			return err
		}
	}
	if s.IngressInfo != nil {
		if err := s.IngressInfo.Validate(); err != nil {
			return err
		}
	}
	if s.ModelApiInfo != nil {
		if err := s.ModelApiInfo.Validate(); err != nil {
			return err
		}
	}
	if s.ModelCardRuntimeDiagnostics != nil {
		for _, item := range s.ModelCardRuntimeDiagnostics {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PolicyConfigs != nil {
		for _, item := range s.PolicyConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PublishedEndpoints != nil {
		for _, item := range s.PublishedEndpoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PublishedExecution != nil {
		if err := s.PublishedExecution.Validate(); err != nil {
			return err
		}
	}
	if s.VersionInfo != nil {
		if err := s.VersionInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ModelApiApiInfoIngressInfo struct {
	// The environment context.
	EnvironmentInfo *ModelApiApiInfoIngressInfoEnvironmentInfo `json:"environmentInfo,omitempty" xml:"environmentInfo,omitempty" type:"Struct"`
	// The ingress class to listen on.
	//
	// example:
	//
	// apig
	IngressClass *string `json:"ingressClass,omitempty" xml:"ingressClass,omitempty"`
	// The Kubernetes cluster information.
	K8sClusterInfo *ModelApiApiInfoIngressInfoK8sClusterInfo `json:"k8sClusterInfo,omitempty" xml:"k8sClusterInfo,omitempty" type:"Struct"`
	// Specifies whether to update the IP address in the ingress status.
	//
	// example:
	//
	// false
	OverrideIngressIp *bool `json:"overrideIngressIp,omitempty" xml:"overrideIngressIp,omitempty"`
	// The source ID.
	//
	// example:
	//
	// src-d00000000000000000000
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The namespace to watch.
	//
	// example:
	//
	// default
	WatchNamespace *string `json:"watchNamespace,omitempty" xml:"watchNamespace,omitempty"`
}

func (s ModelApiApiInfoIngressInfo) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfoIngressInfo) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfoIngressInfo) GetEnvironmentInfo() *ModelApiApiInfoIngressInfoEnvironmentInfo {
	return s.EnvironmentInfo
}

func (s *ModelApiApiInfoIngressInfo) GetIngressClass() *string {
	return s.IngressClass
}

func (s *ModelApiApiInfoIngressInfo) GetK8sClusterInfo() *ModelApiApiInfoIngressInfoK8sClusterInfo {
	return s.K8sClusterInfo
}

func (s *ModelApiApiInfoIngressInfo) GetOverrideIngressIp() *bool {
	return s.OverrideIngressIp
}

func (s *ModelApiApiInfoIngressInfo) GetSourceId() *string {
	return s.SourceId
}

func (s *ModelApiApiInfoIngressInfo) GetWatchNamespace() *string {
	return s.WatchNamespace
}

func (s *ModelApiApiInfoIngressInfo) SetEnvironmentInfo(v *ModelApiApiInfoIngressInfoEnvironmentInfo) *ModelApiApiInfoIngressInfo {
	s.EnvironmentInfo = v
	return s
}

func (s *ModelApiApiInfoIngressInfo) SetIngressClass(v string) *ModelApiApiInfoIngressInfo {
	s.IngressClass = &v
	return s
}

func (s *ModelApiApiInfoIngressInfo) SetK8sClusterInfo(v *ModelApiApiInfoIngressInfoK8sClusterInfo) *ModelApiApiInfoIngressInfo {
	s.K8sClusterInfo = v
	return s
}

func (s *ModelApiApiInfoIngressInfo) SetOverrideIngressIp(v bool) *ModelApiApiInfoIngressInfo {
	s.OverrideIngressIp = &v
	return s
}

func (s *ModelApiApiInfoIngressInfo) SetSourceId(v string) *ModelApiApiInfoIngressInfo {
	s.SourceId = &v
	return s
}

func (s *ModelApiApiInfoIngressInfo) SetWatchNamespace(v string) *ModelApiApiInfoIngressInfo {
	s.WatchNamespace = &v
	return s
}

func (s *ModelApiApiInfoIngressInfo) Validate() error {
	if s.EnvironmentInfo != nil {
		if err := s.EnvironmentInfo.Validate(); err != nil {
			return err
		}
	}
	if s.K8sClusterInfo != nil {
		if err := s.K8sClusterInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ModelApiApiInfoIngressInfoEnvironmentInfo struct {
	// The environment ID.
	//
	// example:
	//
	// env-d00000000000000000000
	EnvironmentId *string `json:"environmentId,omitempty" xml:"environmentId,omitempty"`
}

func (s ModelApiApiInfoIngressInfoEnvironmentInfo) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfoIngressInfoEnvironmentInfo) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfoIngressInfoEnvironmentInfo) GetEnvironmentId() *string {
	return s.EnvironmentId
}

func (s *ModelApiApiInfoIngressInfoEnvironmentInfo) SetEnvironmentId(v string) *ModelApiApiInfoIngressInfoEnvironmentInfo {
	s.EnvironmentId = &v
	return s
}

func (s *ModelApiApiInfoIngressInfoEnvironmentInfo) Validate() error {
	return dara.Validate(s)
}

type ModelApiApiInfoIngressInfoK8sClusterInfo struct {
	// The cluster ID.
	//
	// example:
	//
	// c00000000000000000000000000000001
	ClusterId *string `json:"clusterId,omitempty" xml:"clusterId,omitempty"`
}

func (s ModelApiApiInfoIngressInfoK8sClusterInfo) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfoIngressInfoK8sClusterInfo) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfoIngressInfoK8sClusterInfo) GetClusterId() *string {
	return s.ClusterId
}

func (s *ModelApiApiInfoIngressInfoK8sClusterInfo) SetClusterId(v string) *ModelApiApiInfoIngressInfoK8sClusterInfo {
	s.ClusterId = &v
	return s
}

func (s *ModelApiApiInfoIngressInfoK8sClusterInfo) Validate() error {
	return dara.Validate(s)
}

type ModelApiApiInfoModelApiInfo struct {
	// The save state of the direct supply fallback. A value of false indicates that it is disabled. This only reflects the saved configuration and does not indicate successful publication or activation.
	//
	// example:
	//
	// false
	DirectSupplyFallbackEnabled *bool `json:"directSupplyFallbackEnabled,omitempty" xml:"directSupplyFallbackEnabled,omitempty"`
	// The model exposure mode. Only SELECTED is supported in the first phase.
	//
	// example:
	//
	// SELECTED
	ExposureMode *string `json:"exposureMode,omitempty" xml:"exposureMode,omitempty"`
	// The model selection configuration.
	ModelSelection *ModelSelection `json:"modelSelection,omitempty" xml:"modelSelection,omitempty"`
	// The read-only collection of public models in the current configuration. The edit source of modelSelection is retained, and the successful online collection is still subject to publishedEndpoints.
	ResolvedModelSelection *ModelApiApiInfoModelApiInfoResolvedModelSelection `json:"resolvedModelSelection,omitempty" xml:"resolvedModelSelection,omitempty" type:"Struct"`
	// The routing mode. Only Direct is supported in the first phase.
	//
	// example:
	//
	// Direct
	RoutingMode *string `json:"routingMode,omitempty" xml:"routingMode,omitempty"`
}

func (s ModelApiApiInfoModelApiInfo) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfoModelApiInfo) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfoModelApiInfo) GetDirectSupplyFallbackEnabled() *bool {
	return s.DirectSupplyFallbackEnabled
}

func (s *ModelApiApiInfoModelApiInfo) GetExposureMode() *string {
	return s.ExposureMode
}

func (s *ModelApiApiInfoModelApiInfo) GetModelSelection() *ModelSelection {
	return s.ModelSelection
}

func (s *ModelApiApiInfoModelApiInfo) GetResolvedModelSelection() *ModelApiApiInfoModelApiInfoResolvedModelSelection {
	return s.ResolvedModelSelection
}

func (s *ModelApiApiInfoModelApiInfo) GetRoutingMode() *string {
	return s.RoutingMode
}

func (s *ModelApiApiInfoModelApiInfo) SetDirectSupplyFallbackEnabled(v bool) *ModelApiApiInfoModelApiInfo {
	s.DirectSupplyFallbackEnabled = &v
	return s
}

func (s *ModelApiApiInfoModelApiInfo) SetExposureMode(v string) *ModelApiApiInfoModelApiInfo {
	s.ExposureMode = &v
	return s
}

func (s *ModelApiApiInfoModelApiInfo) SetModelSelection(v *ModelSelection) *ModelApiApiInfoModelApiInfo {
	s.ModelSelection = v
	return s
}

func (s *ModelApiApiInfoModelApiInfo) SetResolvedModelSelection(v *ModelApiApiInfoModelApiInfoResolvedModelSelection) *ModelApiApiInfoModelApiInfo {
	s.ResolvedModelSelection = v
	return s
}

func (s *ModelApiApiInfoModelApiInfo) SetRoutingMode(v string) *ModelApiApiInfoModelApiInfo {
	s.RoutingMode = &v
	return s
}

func (s *ModelApiApiInfoModelApiInfo) Validate() error {
	if s.ModelSelection != nil {
		if err := s.ModelSelection.Validate(); err != nil {
			return err
		}
	}
	if s.ResolvedModelSelection != nil {
		if err := s.ResolvedModelSelection.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ModelApiApiInfoModelApiInfoResolvedModelSelection struct {
	// Specifies whether the group expansion collection of the current configuration is completely read. The value is true and the array is empty for a completely empty group. The value is false for missing, illegal groups, or read failures. This does not represent the online publication or consumer permission status.
	//
	// example:
	//
	// true
	Complete *bool `json:"complete,omitempty" xml:"complete,omitempty"`
	// The model identities publicly selected in the current configuration, stably sorted and deduplicated. Logical models retain their own IDs and do not include fallback-only targets or underlying execution cards of logical models. This is an empty array when complete is false, which cannot be interpreted as zero models.
	ModelCardIds []*string `json:"modelCardIds,omitempty" xml:"modelCardIds,omitempty" type:"Repeated"`
}

func (s ModelApiApiInfoModelApiInfoResolvedModelSelection) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfoModelApiInfoResolvedModelSelection) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfoModelApiInfoResolvedModelSelection) GetComplete() *bool {
	return s.Complete
}

func (s *ModelApiApiInfoModelApiInfoResolvedModelSelection) GetModelCardIds() []*string {
	return s.ModelCardIds
}

func (s *ModelApiApiInfoModelApiInfoResolvedModelSelection) SetComplete(v bool) *ModelApiApiInfoModelApiInfoResolvedModelSelection {
	s.Complete = &v
	return s
}

func (s *ModelApiApiInfoModelApiInfoResolvedModelSelection) SetModelCardIds(v []*string) *ModelApiApiInfoModelApiInfoResolvedModelSelection {
	s.ModelCardIds = v
	return s
}

func (s *ModelApiApiInfoModelApiInfoResolvedModelSelection) Validate() error {
	return dara.Validate(s)
}

type ModelApiApiInfoModelCardRuntimeDiagnostics struct {
	// The index of the corresponding deployment configuration.
	//
	// example:
	//
	// 0
	DeployConfigIndex *int32 `json:"deployConfigIndex,omitempty" xml:"deployConfigIndex,omitempty"`
	// The gateway instance ID.
	//
	// example:
	//
	// gw-d00000000000000000000
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// Specifies whether the marker of the deployment configuration is an invalid configuration.
	//
	// example:
	//
	// true
	InvalidConfiguration *bool `json:"invalidConfiguration,omitempty" xml:"invalidConfiguration,omitempty"`
	// The list of invalidity reasons.
	Reasons []*string `json:"reasons,omitempty" xml:"reasons,omitempty" type:"Repeated"`
}

func (s ModelApiApiInfoModelCardRuntimeDiagnostics) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfoModelCardRuntimeDiagnostics) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfoModelCardRuntimeDiagnostics) GetDeployConfigIndex() *int32 {
	return s.DeployConfigIndex
}

func (s *ModelApiApiInfoModelCardRuntimeDiagnostics) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ModelApiApiInfoModelCardRuntimeDiagnostics) GetInvalidConfiguration() *bool {
	return s.InvalidConfiguration
}

func (s *ModelApiApiInfoModelCardRuntimeDiagnostics) GetReasons() []*string {
	return s.Reasons
}

func (s *ModelApiApiInfoModelCardRuntimeDiagnostics) SetDeployConfigIndex(v int32) *ModelApiApiInfoModelCardRuntimeDiagnostics {
	s.DeployConfigIndex = &v
	return s
}

func (s *ModelApiApiInfoModelCardRuntimeDiagnostics) SetGatewayId(v string) *ModelApiApiInfoModelCardRuntimeDiagnostics {
	s.GatewayId = &v
	return s
}

func (s *ModelApiApiInfoModelCardRuntimeDiagnostics) SetInvalidConfiguration(v bool) *ModelApiApiInfoModelCardRuntimeDiagnostics {
	s.InvalidConfiguration = &v
	return s
}

func (s *ModelApiApiInfoModelCardRuntimeDiagnostics) SetReasons(v []*string) *ModelApiApiInfoModelCardRuntimeDiagnostics {
	s.Reasons = v
	return s
}

func (s *ModelApiApiInfoModelCardRuntimeDiagnostics) Validate() error {
	return dara.Validate(s)
}

type ModelApiApiInfoPublishedEndpoints struct {
	// The name of the successfully published built-in endpoint.
	//
	// example:
	//
	// model-responses
	Endpoint *string `json:"endpoint,omitempty" xml:"endpoint,omitempty"`
	// The collection of executable ModelCard IDs successfully published for the path.
	ModelCardIds []*string `json:"modelCardIds,omitempty" xml:"modelCardIds,omitempty" type:"Repeated"`
}

func (s ModelApiApiInfoPublishedEndpoints) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfoPublishedEndpoints) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfoPublishedEndpoints) GetEndpoint() *string {
	return s.Endpoint
}

func (s *ModelApiApiInfoPublishedEndpoints) GetModelCardIds() []*string {
	return s.ModelCardIds
}

func (s *ModelApiApiInfoPublishedEndpoints) SetEndpoint(v string) *ModelApiApiInfoPublishedEndpoints {
	s.Endpoint = &v
	return s
}

func (s *ModelApiApiInfoPublishedEndpoints) SetModelCardIds(v []*string) *ModelApiApiInfoPublishedEndpoints {
	s.ModelCardIds = v
	return s
}

func (s *ModelApiApiInfoPublishedEndpoints) Validate() error {
	return dara.Validate(s)
}

type ModelApiApiInfoPublishedExecution struct {
	// The published endpoints.
	Endpoints []*ModelApiApiInfoPublishedExecutionEndpoints `json:"endpoints,omitempty" xml:"endpoints,omitempty" type:"Repeated"`
	// The availability status of the most recent successful publishing result. Valid values: Available, NeverPublished, Offline, and Unknown.
	//
	// example:
	//
	// Available
	State *string `json:"state,omitempty" xml:"state,omitempty"`
}

func (s ModelApiApiInfoPublishedExecution) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfoPublishedExecution) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfoPublishedExecution) GetEndpoints() []*ModelApiApiInfoPublishedExecutionEndpoints {
	return s.Endpoints
}

func (s *ModelApiApiInfoPublishedExecution) GetState() *string {
	return s.State
}

func (s *ModelApiApiInfoPublishedExecution) SetEndpoints(v []*ModelApiApiInfoPublishedExecutionEndpoints) *ModelApiApiInfoPublishedExecution {
	s.Endpoints = v
	return s
}

func (s *ModelApiApiInfoPublishedExecution) SetState(v string) *ModelApiApiInfoPublishedExecution {
	s.State = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecution) Validate() error {
	if s.Endpoints != nil {
		for _, item := range s.Endpoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModelApiApiInfoPublishedExecutionEndpoints struct {
	// The endpoint type. Valid values: standard and passthrough.
	//
	// example:
	//
	// standard
	DeliveryMode *string `json:"deliveryMode,omitempty" xml:"deliveryMode,omitempty"`
	// The name of the built-in endpoint.
	//
	// example:
	//
	// create-chat-completion
	Endpoint *string `json:"endpoint,omitempty" xml:"endpoint,omitempty"`
	// The entry models and exclusions under the endpoint.
	Entries []*ModelApiApiInfoPublishedExecutionEndpointsEntries `json:"entries,omitempty" xml:"entries,omitempty" type:"Repeated"`
}

func (s ModelApiApiInfoPublishedExecutionEndpoints) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfoPublishedExecutionEndpoints) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfoPublishedExecutionEndpoints) GetDeliveryMode() *string {
	return s.DeliveryMode
}

func (s *ModelApiApiInfoPublishedExecutionEndpoints) GetEndpoint() *string {
	return s.Endpoint
}

func (s *ModelApiApiInfoPublishedExecutionEndpoints) GetEntries() []*ModelApiApiInfoPublishedExecutionEndpointsEntries {
	return s.Entries
}

func (s *ModelApiApiInfoPublishedExecutionEndpoints) SetDeliveryMode(v string) *ModelApiApiInfoPublishedExecutionEndpoints {
	s.DeliveryMode = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpoints) SetEndpoint(v string) *ModelApiApiInfoPublishedExecutionEndpoints {
	s.Endpoint = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpoints) SetEntries(v []*ModelApiApiInfoPublishedExecutionEndpointsEntries) *ModelApiApiInfoPublishedExecutionEndpoints {
	s.Entries = v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpoints) Validate() error {
	if s.Entries != nil {
		for _, item := range s.Entries {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModelApiApiInfoPublishedExecutionEndpointsEntries struct {
	// The platform tail status. Valid values: Disabled, Unsupported, Appended, or Deduplicated.
	//
	// example:
	//
	// Appended
	DirectSupply *string `json:"directSupply,omitempty" xml:"directSupply,omitempty"`
	// The public platform tier selected in the last successful publication.
	//
	// example:
	//
	// aigw/pro
	DirectSupplyModel *string `json:"directSupplyModel,omitempty" xml:"directSupplyModel,omitempty"`
	// The fallback targets ordered by attempt sequence. The platform tail is deduplicated based on existing execution rules.
	Fallbacks []*ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks `json:"fallbacks,omitempty" xml:"fallbacks,omitempty" type:"Repeated"`
	// The ID of the selected entry model. Do not use this to infer consumer permissions.
	//
	// example:
	//
	// msc-d00000000000000000000
	ModelCardId *string `json:"modelCardId,omitempty" xml:"modelCardId,omitempty"`
	// The display name of the entry model.
	//
	// example:
	//
	// my-model
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The entry policy. Valid values: Direct, Mapping, Weighted, or Auto.
	//
	// example:
	//
	// Direct
	Policy *string `json:"policy,omitempty" xml:"policy,omitempty"`
	// The primary targets or policy candidates, which do not represent the actual hit result of a specific request.
	PrimaryTargets []*ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets `json:"primaryTargets,omitempty" xml:"primaryTargets,omitempty" type:"Repeated"`
	// The reasons for being inactive or unconfigured.
	Reasons []*ModelApiApiInfoPublishedExecutionEndpointsEntriesReasons `json:"reasons,omitempty" xml:"reasons,omitempty" type:"Repeated"`
}

func (s ModelApiApiInfoPublishedExecutionEndpointsEntries) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfoPublishedExecutionEndpointsEntries) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) GetDirectSupply() *string {
	return s.DirectSupply
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) GetDirectSupplyModel() *string {
	return s.DirectSupplyModel
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) GetFallbacks() []*ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks {
	return s.Fallbacks
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) GetModelCardId() *string {
	return s.ModelCardId
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) GetName() *string {
	return s.Name
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) GetPolicy() *string {
	return s.Policy
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) GetPrimaryTargets() []*ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets {
	return s.PrimaryTargets
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) GetReasons() []*ModelApiApiInfoPublishedExecutionEndpointsEntriesReasons {
	return s.Reasons
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) SetDirectSupply(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntries {
	s.DirectSupply = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) SetDirectSupplyModel(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntries {
	s.DirectSupplyModel = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) SetFallbacks(v []*ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks) *ModelApiApiInfoPublishedExecutionEndpointsEntries {
	s.Fallbacks = v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) SetModelCardId(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntries {
	s.ModelCardId = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) SetName(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntries {
	s.Name = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) SetPolicy(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntries {
	s.Policy = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) SetPrimaryTargets(v []*ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) *ModelApiApiInfoPublishedExecutionEndpointsEntries {
	s.PrimaryTargets = v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) SetReasons(v []*ModelApiApiInfoPublishedExecutionEndpointsEntriesReasons) *ModelApiApiInfoPublishedExecutionEndpointsEntries {
	s.Reasons = v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntries) Validate() error {
	if s.Fallbacks != nil {
		for _, item := range s.Fallbacks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PrimaryTargets != nil {
		for _, item := range s.PrimaryTargets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Reasons != nil {
		for _, item := range s.Reasons {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks struct {
	// The target path, which is set to /v1/chat/completions only when converting new Messages.
	//
	// example:
	//
	// /v1/chat/completions
	ConvertTo *string `json:"convertTo,omitempty" xml:"convertTo,omitempty"`
	// The display name of the target.
	//
	// example:
	//
	// qwen-plus
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The invocation mode of the last successful publication. Valid values: native, convert. Omitted for legacy targets.
	//
	// example:
	//
	// convert
	ProtocolMode *string `json:"protocolMode,omitempty" xml:"protocolMode,omitempty"`
	// The source of the fallback target. Valid values: Explicit, Logical, or Platform.
	//
	// example:
	//
	// Explicit
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks) GetConvertTo() *string {
	return s.ConvertTo
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks) GetName() *string {
	return s.Name
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks) GetProtocolMode() *string {
	return s.ProtocolMode
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks) GetSource() *string {
	return s.Source
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks) SetConvertTo(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks {
	s.ConvertTo = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks) SetName(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks {
	s.Name = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks) SetProtocolMode(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks {
	s.ProtocolMode = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks) SetSource(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks {
	s.Source = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesFallbacks) Validate() error {
	return dara.Validate(s)
}

type ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets struct {
	// The target path, which is set to /v1/chat/completions only when converting new Messages.
	//
	// example:
	//
	// /v1/chat/completions
	ConvertTo *string `json:"convertTo,omitempty" xml:"convertTo,omitempty"`
	// The display name of the target.
	//
	// example:
	//
	// qwen-plus
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The invocation mode of the last successful publication. Valid values: native, convert. Omitted for legacy targets.
	//
	// example:
	//
	// convert
	ProtocolMode *string `json:"protocolMode,omitempty" xml:"protocolMode,omitempty"`
	// The Auto slot.
	//
	// example:
	//
	// standard
	Slot *string `json:"slot,omitempty" xml:"slot,omitempty"`
	// The weight of the positive weight target.
	//
	// example:
	//
	// 80
	Weight *int32 `json:"weight,omitempty" xml:"weight,omitempty"`
}

func (s ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) GetConvertTo() *string {
	return s.ConvertTo
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) GetName() *string {
	return s.Name
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) GetProtocolMode() *string {
	return s.ProtocolMode
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) GetSlot() *string {
	return s.Slot
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) GetWeight() *int32 {
	return s.Weight
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) SetConvertTo(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets {
	s.ConvertTo = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) SetName(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets {
	s.Name = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) SetProtocolMode(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets {
	s.ProtocolMode = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) SetSlot(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets {
	s.Slot = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) SetWeight(v int32) *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets {
	s.Weight = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesPrimaryTargets) Validate() error {
	return dara.Validate(s)
}

type ModelApiApiInfoPublishedExecutionEndpointsEntriesReasons struct {
	// The reason code. Valid values: NotConfigured, BackupFiltered, PrimaryUnavailable, or PolicyUnsupported.
	//
	// example:
	//
	// BackupFiltered
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The display name of the filtered fallback.
	//
	// example:
	//
	// qwen-plus
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ModelApiApiInfoPublishedExecutionEndpointsEntriesReasons) String() string {
	return dara.Prettify(s)
}

func (s ModelApiApiInfoPublishedExecutionEndpointsEntriesReasons) GoString() string {
	return s.String()
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesReasons) GetCode() *string {
	return s.Code
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesReasons) GetName() *string {
	return s.Name
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesReasons) SetCode(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntriesReasons {
	s.Code = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesReasons) SetName(v string) *ModelApiApiInfoPublishedExecutionEndpointsEntriesReasons {
	s.Name = &v
	return s
}

func (s *ModelApiApiInfoPublishedExecutionEndpointsEntriesReasons) Validate() error {
	return dara.Validate(s)
}
