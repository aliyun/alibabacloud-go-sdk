// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHttpRoute interface {
	dara.Model
	String() string
	GoString() string
	SetBackend(v *Backend) *HttpRoute
	GetBackend() *Backend
	SetBuiltin(v string) *HttpRoute
	GetBuiltin() *string
	SetCreateTimestamp(v int64) *HttpRoute
	GetCreateTimestamp() *int64
	SetDeployErrorMessage(v string) *HttpRoute
	GetDeployErrorMessage() *string
	SetDeployStatus(v string) *HttpRoute
	GetDeployStatus() *string
	SetDescription(v string) *HttpRoute
	GetDescription() *string
	SetDfpConfig(v *HttpRouteDfpConfig) *HttpRoute
	GetDfpConfig() *HttpRouteDfpConfig
	SetDomainInfos(v []*HttpRouteDomainInfos) *HttpRoute
	GetDomainInfos() []*HttpRouteDomainInfos
	SetEnvironmentInfo(v *HttpRouteEnvironmentInfo) *HttpRoute
	GetEnvironmentInfo() *HttpRouteEnvironmentInfo
	SetGatewayStatus(v map[string]*string) *HttpRoute
	GetGatewayStatus() map[string]*string
	SetMatch(v *HttpRouteMatch) *HttpRoute
	GetMatch() *HttpRouteMatch
	SetMcpServerInfo(v *HttpRouteMcpServerInfo) *HttpRoute
	GetMcpServerInfo() *HttpRouteMcpServerInfo
	SetName(v string) *HttpRoute
	GetName() *string
	SetPolicyConfigs(v []*HttpApiPolicyConfigs) *HttpRoute
	GetPolicyConfigs() []*HttpApiPolicyConfigs
	SetPolicyRevision(v string) *HttpRoute
	GetPolicyRevision() *string
	SetRouteId(v string) *HttpRoute
	GetRouteId() *string
	SetUpdateTimestamp(v int64) *HttpRoute
	GetUpdateTimestamp() *int64
}

type HttpRoute struct {
	// The backend service.
	Backend *Backend `json:"backend,omitempty" xml:"backend,omitempty"`
	// Specifies whether the route is a built-in system route.
	//
	// example:
	//
	// true
	Builtin *string `json:"builtin,omitempty" xml:"builtin,omitempty"`
	// The creation time, in milliseconds.
	//
	// example:
	//
	// 1726649310593
	CreateTimestamp *int64 `json:"createTimestamp,omitempty" xml:"createTimestamp,omitempty"`
	// The reason for the last deployment failure.
	//
	// example:
	//
	// service not found
	DeployErrorMessage *string `json:"deployErrorMessage,omitempty" xml:"deployErrorMessage,omitempty"`
	// The deployment status.
	//
	// example:
	//
	// Deployed
	DeployStatus *string `json:"deployStatus,omitempty" xml:"deployStatus,omitempty"`
	// The route description.
	//
	// example:
	//
	// Product center staging route
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The ExtProc service selection mounted to the fixed dynamic forwarding route. This field is not returned when there is no matching binding.
	DfpConfig *HttpRouteDfpConfig `json:"dfpConfig,omitempty" xml:"dfpConfig,omitempty" type:"Struct"`
	// The list of domain name information.
	DomainInfos []*HttpRouteDomainInfos `json:"domainInfos,omitempty" xml:"domainInfos,omitempty" type:"Repeated"`
	// The environment context of the routing.
	EnvironmentInfo *HttpRouteEnvironmentInfo `json:"environmentInfo,omitempty" xml:"environmentInfo,omitempty" type:"Struct"`
	// The routing publish status.
	GatewayStatus map[string]*string `json:"gatewayStatus,omitempty" xml:"gatewayStatus,omitempty"`
	// The matching rules for the route.
	Match *HttpRouteMatch `json:"match,omitempty" xml:"match,omitempty"`
	// The MCP service information.
	McpServerInfo *HttpRouteMcpServerInfo `json:"mcpServerInfo,omitempty" xml:"mcpServerInfo,omitempty" type:"Struct"`
	// The route name.
	//
	// example:
	//
	// itemcenter-pre-route
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The saved inline policies returned by GetHttpApiRoute and ListHttpApiRoutes. Draft modifications take effect after the next successful publication.
	PolicyConfigs []*HttpApiPolicyConfigs `json:"policyConfigs,omitempty" xml:"policyConfigs,omitempty" type:"Repeated"`
	// The version of the current policy list returned by GetHttpApiRoute. Pass this value to expectedPolicyRevision when updating.
	//
	// example:
	//
	// 4f53cda18c2baa0c0354bb5f9a3ecbe5ed12ab4d8e11ba873c2f11161202b945
	PolicyRevision *string `json:"policyRevision,omitempty" xml:"policyRevision,omitempty"`
	// The HTTP API route ID.
	//
	// example:
	//
	// hr-crf5l7tlhtgp91t***
	RouteId *string `json:"routeId,omitempty" xml:"routeId,omitempty"`
	// The update time, in milliseconds.
	//
	// example:
	//
	// 1726819895636
	UpdateTimestamp *int64 `json:"updateTimestamp,omitempty" xml:"updateTimestamp,omitempty"`
}

func (s HttpRoute) String() string {
	return dara.Prettify(s)
}

func (s HttpRoute) GoString() string {
	return s.String()
}

func (s *HttpRoute) GetBackend() *Backend {
	return s.Backend
}

func (s *HttpRoute) GetBuiltin() *string {
	return s.Builtin
}

func (s *HttpRoute) GetCreateTimestamp() *int64 {
	return s.CreateTimestamp
}

func (s *HttpRoute) GetDeployErrorMessage() *string {
	return s.DeployErrorMessage
}

func (s *HttpRoute) GetDeployStatus() *string {
	return s.DeployStatus
}

func (s *HttpRoute) GetDescription() *string {
	return s.Description
}

func (s *HttpRoute) GetDfpConfig() *HttpRouteDfpConfig {
	return s.DfpConfig
}

func (s *HttpRoute) GetDomainInfos() []*HttpRouteDomainInfos {
	return s.DomainInfos
}

func (s *HttpRoute) GetEnvironmentInfo() *HttpRouteEnvironmentInfo {
	return s.EnvironmentInfo
}

func (s *HttpRoute) GetGatewayStatus() map[string]*string {
	return s.GatewayStatus
}

func (s *HttpRoute) GetMatch() *HttpRouteMatch {
	return s.Match
}

func (s *HttpRoute) GetMcpServerInfo() *HttpRouteMcpServerInfo {
	return s.McpServerInfo
}

func (s *HttpRoute) GetName() *string {
	return s.Name
}

func (s *HttpRoute) GetPolicyConfigs() []*HttpApiPolicyConfigs {
	return s.PolicyConfigs
}

func (s *HttpRoute) GetPolicyRevision() *string {
	return s.PolicyRevision
}

func (s *HttpRoute) GetRouteId() *string {
	return s.RouteId
}

func (s *HttpRoute) GetUpdateTimestamp() *int64 {
	return s.UpdateTimestamp
}

func (s *HttpRoute) SetBackend(v *Backend) *HttpRoute {
	s.Backend = v
	return s
}

func (s *HttpRoute) SetBuiltin(v string) *HttpRoute {
	s.Builtin = &v
	return s
}

func (s *HttpRoute) SetCreateTimestamp(v int64) *HttpRoute {
	s.CreateTimestamp = &v
	return s
}

func (s *HttpRoute) SetDeployErrorMessage(v string) *HttpRoute {
	s.DeployErrorMessage = &v
	return s
}

func (s *HttpRoute) SetDeployStatus(v string) *HttpRoute {
	s.DeployStatus = &v
	return s
}

func (s *HttpRoute) SetDescription(v string) *HttpRoute {
	s.Description = &v
	return s
}

func (s *HttpRoute) SetDfpConfig(v *HttpRouteDfpConfig) *HttpRoute {
	s.DfpConfig = v
	return s
}

func (s *HttpRoute) SetDomainInfos(v []*HttpRouteDomainInfos) *HttpRoute {
	s.DomainInfos = v
	return s
}

func (s *HttpRoute) SetEnvironmentInfo(v *HttpRouteEnvironmentInfo) *HttpRoute {
	s.EnvironmentInfo = v
	return s
}

func (s *HttpRoute) SetGatewayStatus(v map[string]*string) *HttpRoute {
	s.GatewayStatus = v
	return s
}

func (s *HttpRoute) SetMatch(v *HttpRouteMatch) *HttpRoute {
	s.Match = v
	return s
}

func (s *HttpRoute) SetMcpServerInfo(v *HttpRouteMcpServerInfo) *HttpRoute {
	s.McpServerInfo = v
	return s
}

func (s *HttpRoute) SetName(v string) *HttpRoute {
	s.Name = &v
	return s
}

func (s *HttpRoute) SetPolicyConfigs(v []*HttpApiPolicyConfigs) *HttpRoute {
	s.PolicyConfigs = v
	return s
}

func (s *HttpRoute) SetPolicyRevision(v string) *HttpRoute {
	s.PolicyRevision = &v
	return s
}

func (s *HttpRoute) SetRouteId(v string) *HttpRoute {
	s.RouteId = &v
	return s
}

func (s *HttpRoute) SetUpdateTimestamp(v int64) *HttpRoute {
	s.UpdateTimestamp = &v
	return s
}

func (s *HttpRoute) Validate() error {
	if s.Backend != nil {
		if err := s.Backend.Validate(); err != nil {
			return err
		}
	}
	if s.DfpConfig != nil {
		if err := s.DfpConfig.Validate(); err != nil {
			return err
		}
	}
	if s.DomainInfos != nil {
		for _, item := range s.DomainInfos {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.EnvironmentInfo != nil {
		if err := s.EnvironmentInfo.Validate(); err != nil {
			return err
		}
	}
	if s.Match != nil {
		if err := s.Match.Validate(); err != nil {
			return err
		}
	}
	if s.McpServerInfo != nil {
		if err := s.McpServerInfo.Validate(); err != nil {
			return err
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
	return nil
}

type HttpRouteDfpConfig struct {
	// The ExtProc gRPC service ID.
	//
	// example:
	//
	// svc-cr8k0udlhtgt80sh7png
	ServiceId *string `json:"serviceId,omitempty" xml:"serviceId,omitempty"`
}

func (s HttpRouteDfpConfig) String() string {
	return dara.Prettify(s)
}

func (s HttpRouteDfpConfig) GoString() string {
	return s.String()
}

func (s *HttpRouteDfpConfig) GetServiceId() *string {
	return s.ServiceId
}

func (s *HttpRouteDfpConfig) SetServiceId(v string) *HttpRouteDfpConfig {
	s.ServiceId = &v
	return s
}

func (s *HttpRouteDfpConfig) Validate() error {
	return dara.Validate(s)
}

type HttpRouteDomainInfos struct {
	// The domain name ID.
	//
	// example:
	//
	// d-cr3v7dllhtgi9s***
	DomainId *string `json:"domainId,omitempty" xml:"domainId,omitempty"`
	// The domain name.
	//
	// example:
	//
	// itemcenter.dev
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The domain name protocol.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
}

func (s HttpRouteDomainInfos) String() string {
	return dara.Prettify(s)
}

func (s HttpRouteDomainInfos) GoString() string {
	return s.String()
}

func (s *HttpRouteDomainInfos) GetDomainId() *string {
	return s.DomainId
}

func (s *HttpRouteDomainInfos) GetName() *string {
	return s.Name
}

func (s *HttpRouteDomainInfos) GetProtocol() *string {
	return s.Protocol
}

func (s *HttpRouteDomainInfos) SetDomainId(v string) *HttpRouteDomainInfos {
	s.DomainId = &v
	return s
}

func (s *HttpRouteDomainInfos) SetName(v string) *HttpRouteDomainInfos {
	s.Name = &v
	return s
}

func (s *HttpRouteDomainInfos) SetProtocol(v string) *HttpRouteDomainInfos {
	s.Protocol = &v
	return s
}

func (s *HttpRouteDomainInfos) Validate() error {
	return dara.Validate(s)
}

type HttpRouteEnvironmentInfo struct {
	// The alias of the environment name.
	//
	// example:
	//
	// Product center staging environment
	Alias *string `json:"alias,omitempty" xml:"alias,omitempty"`
	// The environment ID.
	//
	// example:
	//
	// env-crhq1u5lhtgju***
	EnvironmentId *string `json:"environmentId,omitempty" xml:"environmentId,omitempty"`
	// The gateway information.
	GatewayInfo *HttpRouteEnvironmentInfoGatewayInfo `json:"gatewayInfo,omitempty" xml:"gatewayInfo,omitempty" type:"Struct"`
	// The environment name.
	//
	// example:
	//
	// itemcenter-pre
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The actually published domain names of the current route. This field is returned only for HTTP and WebSocket API routes. An empty array indicates that no domain names are published. If this field is not returned, it indicates that the information cannot be obtained.
	PublishedDomains []*HttpRouteEnvironmentInfoPublishedDomains `json:"publishedDomains,omitempty" xml:"publishedDomains,omitempty" type:"Repeated"`
	// The list of default second-level domain names of the environment.
	SubDomains []*HttpRouteEnvironmentInfoSubDomains `json:"subDomains,omitempty" xml:"subDomains,omitempty" type:"Repeated"`
	// Specifies whether to display only the successfully published default domain names of the environment. If set to true, the absence of a default domain name indicates that no default entry is currently published. If this field is not returned, the original semantics of environment candidate domain names apply.
	//
	// example:
	//
	// true
	SubDomainsPublished *bool `json:"subDomainsPublished,omitempty" xml:"subDomainsPublished,omitempty"`
}

func (s HttpRouteEnvironmentInfo) String() string {
	return dara.Prettify(s)
}

func (s HttpRouteEnvironmentInfo) GoString() string {
	return s.String()
}

func (s *HttpRouteEnvironmentInfo) GetAlias() *string {
	return s.Alias
}

func (s *HttpRouteEnvironmentInfo) GetEnvironmentId() *string {
	return s.EnvironmentId
}

func (s *HttpRouteEnvironmentInfo) GetGatewayInfo() *HttpRouteEnvironmentInfoGatewayInfo {
	return s.GatewayInfo
}

func (s *HttpRouteEnvironmentInfo) GetName() *string {
	return s.Name
}

func (s *HttpRouteEnvironmentInfo) GetPublishedDomains() []*HttpRouteEnvironmentInfoPublishedDomains {
	return s.PublishedDomains
}

func (s *HttpRouteEnvironmentInfo) GetSubDomains() []*HttpRouteEnvironmentInfoSubDomains {
	return s.SubDomains
}

func (s *HttpRouteEnvironmentInfo) GetSubDomainsPublished() *bool {
	return s.SubDomainsPublished
}

func (s *HttpRouteEnvironmentInfo) SetAlias(v string) *HttpRouteEnvironmentInfo {
	s.Alias = &v
	return s
}

func (s *HttpRouteEnvironmentInfo) SetEnvironmentId(v string) *HttpRouteEnvironmentInfo {
	s.EnvironmentId = &v
	return s
}

func (s *HttpRouteEnvironmentInfo) SetGatewayInfo(v *HttpRouteEnvironmentInfoGatewayInfo) *HttpRouteEnvironmentInfo {
	s.GatewayInfo = v
	return s
}

func (s *HttpRouteEnvironmentInfo) SetName(v string) *HttpRouteEnvironmentInfo {
	s.Name = &v
	return s
}

func (s *HttpRouteEnvironmentInfo) SetPublishedDomains(v []*HttpRouteEnvironmentInfoPublishedDomains) *HttpRouteEnvironmentInfo {
	s.PublishedDomains = v
	return s
}

func (s *HttpRouteEnvironmentInfo) SetSubDomains(v []*HttpRouteEnvironmentInfoSubDomains) *HttpRouteEnvironmentInfo {
	s.SubDomains = v
	return s
}

func (s *HttpRouteEnvironmentInfo) SetSubDomainsPublished(v bool) *HttpRouteEnvironmentInfo {
	s.SubDomainsPublished = &v
	return s
}

func (s *HttpRouteEnvironmentInfo) Validate() error {
	if s.GatewayInfo != nil {
		if err := s.GatewayInfo.Validate(); err != nil {
			return err
		}
	}
	if s.PublishedDomains != nil {
		for _, item := range s.PublishedDomains {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SubDomains != nil {
		for _, item := range s.SubDomains {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type HttpRouteEnvironmentInfoGatewayInfo struct {
	// The gateway instance edition. Valid values: Professional, Serverless, MultiTenantServerless, and Unknown.
	//
	// example:
	//
	// MultiTenantServerless
	GatewayEdition *string `json:"gatewayEdition,omitempty" xml:"gatewayEdition,omitempty"`
	// The gateway ID.
	//
	// example:
	//
	// gw-cqoohqtlh***
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The gateway name.
	//
	// example:
	//
	// itemcenter-gateway
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s HttpRouteEnvironmentInfoGatewayInfo) String() string {
	return dara.Prettify(s)
}

func (s HttpRouteEnvironmentInfoGatewayInfo) GoString() string {
	return s.String()
}

func (s *HttpRouteEnvironmentInfoGatewayInfo) GetGatewayEdition() *string {
	return s.GatewayEdition
}

func (s *HttpRouteEnvironmentInfoGatewayInfo) GetGatewayId() *string {
	return s.GatewayId
}

func (s *HttpRouteEnvironmentInfoGatewayInfo) GetName() *string {
	return s.Name
}

func (s *HttpRouteEnvironmentInfoGatewayInfo) SetGatewayEdition(v string) *HttpRouteEnvironmentInfoGatewayInfo {
	s.GatewayEdition = &v
	return s
}

func (s *HttpRouteEnvironmentInfoGatewayInfo) SetGatewayId(v string) *HttpRouteEnvironmentInfoGatewayInfo {
	s.GatewayId = &v
	return s
}

func (s *HttpRouteEnvironmentInfoGatewayInfo) SetName(v string) *HttpRouteEnvironmentInfoGatewayInfo {
	s.Name = &v
	return s
}

func (s *HttpRouteEnvironmentInfoGatewayInfo) Validate() error {
	return dara.Validate(s)
}

type HttpRouteEnvironmentInfoPublishedDomains struct {
	// The domain name ID. This field is not returned when it cannot be mapped to an existing domain name record.
	//
	// example:
	//
	// d-xxx
	DomainId *string `json:"domainId,omitempty" xml:"domainId,omitempty"`
	// The domain name.
	//
	// example:
	//
	// www.example.com
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The network type. Valid values: Internet and Intranet. This field is returned only for the default domain names of the environment.
	//
	// example:
	//
	// Internet
	NetworkType *string `json:"networkType,omitempty" xml:"networkType,omitempty"`
	// The access protocol. Valid values: HTTP and HTTPS.
	//
	// example:
	//
	// HTTPS
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
}

func (s HttpRouteEnvironmentInfoPublishedDomains) String() string {
	return dara.Prettify(s)
}

func (s HttpRouteEnvironmentInfoPublishedDomains) GoString() string {
	return s.String()
}

func (s *HttpRouteEnvironmentInfoPublishedDomains) GetDomainId() *string {
	return s.DomainId
}

func (s *HttpRouteEnvironmentInfoPublishedDomains) GetName() *string {
	return s.Name
}

func (s *HttpRouteEnvironmentInfoPublishedDomains) GetNetworkType() *string {
	return s.NetworkType
}

func (s *HttpRouteEnvironmentInfoPublishedDomains) GetProtocol() *string {
	return s.Protocol
}

func (s *HttpRouteEnvironmentInfoPublishedDomains) SetDomainId(v string) *HttpRouteEnvironmentInfoPublishedDomains {
	s.DomainId = &v
	return s
}

func (s *HttpRouteEnvironmentInfoPublishedDomains) SetName(v string) *HttpRouteEnvironmentInfoPublishedDomains {
	s.Name = &v
	return s
}

func (s *HttpRouteEnvironmentInfoPublishedDomains) SetNetworkType(v string) *HttpRouteEnvironmentInfoPublishedDomains {
	s.NetworkType = &v
	return s
}

func (s *HttpRouteEnvironmentInfoPublishedDomains) SetProtocol(v string) *HttpRouteEnvironmentInfoPublishedDomains {
	s.Protocol = &v
	return s
}

func (s *HttpRouteEnvironmentInfoPublishedDomains) Validate() error {
	return dara.Validate(s)
}

type HttpRouteEnvironmentInfoSubDomains struct {
	// The domain name ID.
	//
	// example:
	//
	// d-cqu19hdlhtgjuv4***
	DomainId *string `json:"domainId,omitempty" xml:"domainId,omitempty"`
	// The domain name.
	//
	// example:
	//
	// env-crmic3llht***-cn-hangzhou-vpc.alicloudapi.com
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The domain name access type.
	//
	// example:
	//
	// Internet
	NetworkType *string `json:"networkType,omitempty" xml:"networkType,omitempty"`
	// The domain name protocol.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
}

func (s HttpRouteEnvironmentInfoSubDomains) String() string {
	return dara.Prettify(s)
}

func (s HttpRouteEnvironmentInfoSubDomains) GoString() string {
	return s.String()
}

func (s *HttpRouteEnvironmentInfoSubDomains) GetDomainId() *string {
	return s.DomainId
}

func (s *HttpRouteEnvironmentInfoSubDomains) GetName() *string {
	return s.Name
}

func (s *HttpRouteEnvironmentInfoSubDomains) GetNetworkType() *string {
	return s.NetworkType
}

func (s *HttpRouteEnvironmentInfoSubDomains) GetProtocol() *string {
	return s.Protocol
}

func (s *HttpRouteEnvironmentInfoSubDomains) SetDomainId(v string) *HttpRouteEnvironmentInfoSubDomains {
	s.DomainId = &v
	return s
}

func (s *HttpRouteEnvironmentInfoSubDomains) SetName(v string) *HttpRouteEnvironmentInfoSubDomains {
	s.Name = &v
	return s
}

func (s *HttpRouteEnvironmentInfoSubDomains) SetNetworkType(v string) *HttpRouteEnvironmentInfoSubDomains {
	s.NetworkType = &v
	return s
}

func (s *HttpRouteEnvironmentInfoSubDomains) SetProtocol(v string) *HttpRouteEnvironmentInfoSubDomains {
	s.Protocol = &v
	return s
}

func (s *HttpRouteEnvironmentInfoSubDomains) Validate() error {
	return dara.Validate(s)
}

type HttpRouteMcpServerInfo struct {
	// The creation type.
	//
	// example:
	//
	// Nacos
	CreateFromType *string `json:"createFromType,omitempty" xml:"createFromType,omitempty"`
	// The Nacos instance ID.
	//
	// example:
	//
	// import-001
	ImportInstanceId *string `json:"importInstanceId,omitempty" xml:"importInstanceId,omitempty"`
	// The Nacos MCP server ID.
	//
	// example:
	//
	// mcp-002
	ImportMcpServerId *string `json:"importMcpServerId,omitempty" xml:"importMcpServerId,omitempty"`
	// The Nacos namespace.
	//
	// example:
	//
	// default
	ImportNamespace *string `json:"importNamespace,omitempty" xml:"importNamespace,omitempty"`
	// The MCP route information.
	McpRouteConfig *HttpRouteMcpServerInfoMcpRouteConfig `json:"mcpRouteConfig,omitempty" xml:"mcpRouteConfig,omitempty" type:"Struct"`
	// The MCP server metadata configuration.
	//
	// example:
	//
	// {\"config\":{}}
	McpServerConfig *string `json:"mcpServerConfig,omitempty" xml:"mcpServerConfig,omitempty"`
}

func (s HttpRouteMcpServerInfo) String() string {
	return dara.Prettify(s)
}

func (s HttpRouteMcpServerInfo) GoString() string {
	return s.String()
}

func (s *HttpRouteMcpServerInfo) GetCreateFromType() *string {
	return s.CreateFromType
}

func (s *HttpRouteMcpServerInfo) GetImportInstanceId() *string {
	return s.ImportInstanceId
}

func (s *HttpRouteMcpServerInfo) GetImportMcpServerId() *string {
	return s.ImportMcpServerId
}

func (s *HttpRouteMcpServerInfo) GetImportNamespace() *string {
	return s.ImportNamespace
}

func (s *HttpRouteMcpServerInfo) GetMcpRouteConfig() *HttpRouteMcpServerInfoMcpRouteConfig {
	return s.McpRouteConfig
}

func (s *HttpRouteMcpServerInfo) GetMcpServerConfig() *string {
	return s.McpServerConfig
}

func (s *HttpRouteMcpServerInfo) SetCreateFromType(v string) *HttpRouteMcpServerInfo {
	s.CreateFromType = &v
	return s
}

func (s *HttpRouteMcpServerInfo) SetImportInstanceId(v string) *HttpRouteMcpServerInfo {
	s.ImportInstanceId = &v
	return s
}

func (s *HttpRouteMcpServerInfo) SetImportMcpServerId(v string) *HttpRouteMcpServerInfo {
	s.ImportMcpServerId = &v
	return s
}

func (s *HttpRouteMcpServerInfo) SetImportNamespace(v string) *HttpRouteMcpServerInfo {
	s.ImportNamespace = &v
	return s
}

func (s *HttpRouteMcpServerInfo) SetMcpRouteConfig(v *HttpRouteMcpServerInfoMcpRouteConfig) *HttpRouteMcpServerInfo {
	s.McpRouteConfig = v
	return s
}

func (s *HttpRouteMcpServerInfo) SetMcpServerConfig(v string) *HttpRouteMcpServerInfo {
	s.McpServerConfig = &v
	return s
}

func (s *HttpRouteMcpServerInfo) Validate() error {
	if s.McpRouteConfig != nil {
		if err := s.McpRouteConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type HttpRouteMcpServerInfoMcpRouteConfig struct {
	// The URI path exposed by the MCP route.
	//
	// example:
	//
	// /mcp
	ExposedUriPath *string `json:"exposedUriPath,omitempty" xml:"exposedUriPath,omitempty"`
	// The MCP protocol type.
	//
	// example:
	//
	// SSE
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
}

func (s HttpRouteMcpServerInfoMcpRouteConfig) String() string {
	return dara.Prettify(s)
}

func (s HttpRouteMcpServerInfoMcpRouteConfig) GoString() string {
	return s.String()
}

func (s *HttpRouteMcpServerInfoMcpRouteConfig) GetExposedUriPath() *string {
	return s.ExposedUriPath
}

func (s *HttpRouteMcpServerInfoMcpRouteConfig) GetProtocol() *string {
	return s.Protocol
}

func (s *HttpRouteMcpServerInfoMcpRouteConfig) SetExposedUriPath(v string) *HttpRouteMcpServerInfoMcpRouteConfig {
	s.ExposedUriPath = &v
	return s
}

func (s *HttpRouteMcpServerInfoMcpRouteConfig) SetProtocol(v string) *HttpRouteMcpServerInfoMcpRouteConfig {
	s.Protocol = &v
	return s
}

func (s *HttpRouteMcpServerInfoMcpRouteConfig) Validate() error {
	return dara.Validate(s)
}
