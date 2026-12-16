// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDetectHttpApiConflictsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRestApiConfig(v *DetectHttpApiConflictsRequestRestApiConfig) *DetectHttpApiConflictsRequest
	GetRestApiConfig() *DetectHttpApiConflictsRequestRestApiConfig
	SetRouteId(v string) *DetectHttpApiConflictsRequest
	GetRouteId() *string
}

type DetectHttpApiConflictsRequest struct {
	// The conflict detection configuration before a REST API is published. When checking the current version, you can use gatewayId to specify the target gateway.
	//
	// example:
	//
	// {"gatewayId":"gw-cr68g1dlhtgm31f***"}
	RestApiConfig *DetectHttpApiConflictsRequestRestApiConfig `json:"restApiConfig,omitempty" xml:"restApiConfig,omitempty" type:"Struct"`
	// The ID of the route to be checked. Specify this parameter when checking an HTTP or WebSocket route. The route must belong to the API specified by the httpApiId path parameter.
	//
	// example:
	//
	// hr-cr82undlhtgrlejg***
	RouteId *string `json:"routeId,omitempty" xml:"routeId,omitempty"`
}

func (s DetectHttpApiConflictsRequest) String() string {
	return dara.Prettify(s)
}

func (s DetectHttpApiConflictsRequest) GoString() string {
	return s.String()
}

func (s *DetectHttpApiConflictsRequest) GetRestApiConfig() *DetectHttpApiConflictsRequestRestApiConfig {
	return s.RestApiConfig
}

func (s *DetectHttpApiConflictsRequest) GetRouteId() *string {
	return s.RouteId
}

func (s *DetectHttpApiConflictsRequest) SetRestApiConfig(v *DetectHttpApiConflictsRequestRestApiConfig) *DetectHttpApiConflictsRequest {
	s.RestApiConfig = v
	return s
}

func (s *DetectHttpApiConflictsRequest) SetRouteId(v string) *DetectHttpApiConflictsRequest {
	s.RouteId = &v
	return s
}

func (s *DetectHttpApiConflictsRequest) Validate() error {
	if s.RestApiConfig != nil {
		if err := s.RestApiConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DetectHttpApiConflictsRequestRestApiConfig struct {
	// The backend service scenario. For example, SingleService indicates a single service. Route conflict dry runs are performed based on route matching rules. You do not need to pass the backend service scenario.
	//
	// example:
	//
	// SingleService
	BackendScene *string `json:"backendScene,omitempty" xml:"backendScene,omitempty"`
	// The list of custom domain name IDs. When using gatewayId for a dry run, you can omit this field. The server reads the domain name configuration saved for the API in the target environment.
	//
	// example:
	//
	// ["d-cr62ts5lhtglnum***"]
	CustomDomainIds []*string `json:"customDomainIds,omitempty" xml:"customDomainIds,omitempty" type:"Repeated"`
	// The environment ID. When checking the current version, use gatewayId to locate the default environment of the gateway. Specifying only this environmentId cannot locate the detection target.
	//
	// example:
	//
	// env-cquqsollhtg***
	EnvironmentId *string `json:"environmentId,omitempty" xml:"environmentId,omitempty"`
	// The ID of the target gateway instance. If only the gateway ID is provided, the server uses the only valid default environment of the gateway. If the default environment cannot be found or multiple default environments exist, the request fails.
	//
	// example:
	//
	// gw-cr68g1dlhtgm31f***
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The list of backend service configurations. You do not need to specify this list for a conflict dry run, and the backend services of the API are not modified through this list.
	//
	// example:
	//
	// [{"serviceId":"svc-cr6pk4tlhtgm58e***","protocol":"HTTP","port":8080,"match":{"default":true}}]
	ServiceConfigs []*DetectHttpApiConflictsRequestRestApiConfigServiceConfigs `json:"serviceConfigs,omitempty" xml:"serviceConfigs,omitempty" type:"Repeated"`
}

func (s DetectHttpApiConflictsRequestRestApiConfig) String() string {
	return dara.Prettify(s)
}

func (s DetectHttpApiConflictsRequestRestApiConfig) GoString() string {
	return s.String()
}

func (s *DetectHttpApiConflictsRequestRestApiConfig) GetBackendScene() *string {
	return s.BackendScene
}

func (s *DetectHttpApiConflictsRequestRestApiConfig) GetCustomDomainIds() []*string {
	return s.CustomDomainIds
}

func (s *DetectHttpApiConflictsRequestRestApiConfig) GetEnvironmentId() *string {
	return s.EnvironmentId
}

func (s *DetectHttpApiConflictsRequestRestApiConfig) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DetectHttpApiConflictsRequestRestApiConfig) GetServiceConfigs() []*DetectHttpApiConflictsRequestRestApiConfigServiceConfigs {
	return s.ServiceConfigs
}

func (s *DetectHttpApiConflictsRequestRestApiConfig) SetBackendScene(v string) *DetectHttpApiConflictsRequestRestApiConfig {
	s.BackendScene = &v
	return s
}

func (s *DetectHttpApiConflictsRequestRestApiConfig) SetCustomDomainIds(v []*string) *DetectHttpApiConflictsRequestRestApiConfig {
	s.CustomDomainIds = v
	return s
}

func (s *DetectHttpApiConflictsRequestRestApiConfig) SetEnvironmentId(v string) *DetectHttpApiConflictsRequestRestApiConfig {
	s.EnvironmentId = &v
	return s
}

func (s *DetectHttpApiConflictsRequestRestApiConfig) SetGatewayId(v string) *DetectHttpApiConflictsRequestRestApiConfig {
	s.GatewayId = &v
	return s
}

func (s *DetectHttpApiConflictsRequestRestApiConfig) SetServiceConfigs(v []*DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) *DetectHttpApiConflictsRequestRestApiConfig {
	s.ServiceConfigs = v
	return s
}

func (s *DetectHttpApiConflictsRequestRestApiConfig) Validate() error {
	if s.ServiceConfigs != nil {
		for _, item := range s.ServiceConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DetectHttpApiConflictsRequestRestApiConfigServiceConfigs struct {
	// The matching condition used to select the backend when traffic is distributed based on request content. For example, `{"default":true}` indicates that this backend is used when no other conditions are met.
	Match *HttpApiBackendMatchConditions `json:"match,omitempty" xml:"match,omitempty"`
	// The port number of the backend service. Omit this parameter when the service uses a dynamic port.
	//
	// example:
	//
	// 8080
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
	// The protocol used to access the backend service. Valid values: HTTP and HTTPS.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The ID of the backend service.
	//
	// example:
	//
	// svc-cr6pk4tlhtgm58e***
	ServiceId *string `json:"serviceId,omitempty" xml:"serviceId,omitempty"`
	// The version identifier of the backend service.
	//
	// example:
	//
	// v1
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// The weight of the service when traffic is distributed by ratio. Valid values: 1 to 100.
	//
	// example:
	//
	// 49
	Weight *int32 `json:"weight,omitempty" xml:"weight,omitempty"`
}

func (s DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) String() string {
	return dara.Prettify(s)
}

func (s DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) GoString() string {
	return s.String()
}

func (s *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) GetMatch() *HttpApiBackendMatchConditions {
	return s.Match
}

func (s *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) GetPort() *int32 {
	return s.Port
}

func (s *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) GetProtocol() *string {
	return s.Protocol
}

func (s *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) GetServiceId() *string {
	return s.ServiceId
}

func (s *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) GetVersion() *string {
	return s.Version
}

func (s *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) GetWeight() *int32 {
	return s.Weight
}

func (s *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) SetMatch(v *HttpApiBackendMatchConditions) *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs {
	s.Match = v
	return s
}

func (s *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) SetPort(v int32) *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs {
	s.Port = &v
	return s
}

func (s *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) SetProtocol(v string) *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs {
	s.Protocol = &v
	return s
}

func (s *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) SetServiceId(v string) *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs {
	s.ServiceId = &v
	return s
}

func (s *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) SetVersion(v string) *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs {
	s.Version = &v
	return s
}

func (s *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) SetWeight(v int32) *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs {
	s.Weight = &v
	return s
}

func (s *DetectHttpApiConflictsRequestRestApiConfigServiceConfigs) Validate() error {
	if s.Match != nil {
		if err := s.Match.Validate(); err != nil {
			return err
		}
	}
	return nil
}
