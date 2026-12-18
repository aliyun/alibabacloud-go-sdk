// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iForceDeleteSourceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ForceDeleteSourceResponseBody
	GetCode() *string
	SetData(v *ForceDeleteSourceResponseBodyData) *ForceDeleteSourceResponseBody
	GetData() *ForceDeleteSourceResponseBodyData
	SetMessage(v string) *ForceDeleteSourceResponseBody
	GetMessage() *string
	SetRequestId(v string) *ForceDeleteSourceResponseBody
	GetRequestId() *string
}

type ForceDeleteSourceResponseBody struct {
	// The business status code. Ok is returned when the request is successful. When the preview is successful, you must also check data.blocker.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The impact preview for a force delete. This field is empty when the confirmation is successful.
	Data *ForceDeleteSourceResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error message returned when the request fails. This field can be omitted when the request is successful.
	//
	// example:
	//
	// preview the current impact and confirm it before force deleting the ACK source.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A28C95D0-073A-4E5E-A601-82283F4DB922
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ForceDeleteSourceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ForceDeleteSourceResponseBody) GoString() string {
	return s.String()
}

func (s *ForceDeleteSourceResponseBody) GetCode() *string {
	return s.Code
}

func (s *ForceDeleteSourceResponseBody) GetData() *ForceDeleteSourceResponseBodyData {
	return s.Data
}

func (s *ForceDeleteSourceResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ForceDeleteSourceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ForceDeleteSourceResponseBody) SetCode(v string) *ForceDeleteSourceResponseBody {
	s.Code = &v
	return s
}

func (s *ForceDeleteSourceResponseBody) SetData(v *ForceDeleteSourceResponseBodyData) *ForceDeleteSourceResponseBody {
	s.Data = v
	return s
}

func (s *ForceDeleteSourceResponseBody) SetMessage(v string) *ForceDeleteSourceResponseBody {
	s.Message = &v
	return s
}

func (s *ForceDeleteSourceResponseBody) SetRequestId(v string) *ForceDeleteSourceResponseBody {
	s.RequestId = &v
	return s
}

func (s *ForceDeleteSourceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ForceDeleteSourceResponseBodyData struct {
	// The business reason that prevents a force delete. The confirmation token is not returned when a blocker exists.
	//
	// example:
	//
	// LastMountedACKSource
	Blocker *string `json:"blocker,omitempty" xml:"blocker,omitempty"`
	// The short-lived confirmation token for the user, source, and impact list.
	//
	// example:
	//
	// Zm9yY2UgZGVsZXRlIGRvY3VtZW50YXRpb24gdG9rZW4
	ConfirmationToken *string `json:"confirmationToken,omitempty" xml:"confirmationToken,omitempty"`
	// Other mounted ACK sources on the same gateway. A maximum of one item is returned for each cluster. You must verify whether these clusters can provide services with the same name, namespace, and port, and whether the backend instances are available.
	//
	// example:
	//
	// [{"sourceId":"src-dc000000000000000002","name":"ack-source-b","clusterId":"c00000000000000000000000000000002"}]
	RemainingSources []*ForceDeleteSourceResponseBodyDataRemainingSources `json:"remainingSources,omitempty" xml:"remainingSources,omitempty" type:"Repeated"`
	// The routes or HTTP API publishing environments that reference the affected services, including saved or published backend references. The serviceIds field lists the IDs of the associated affected services.
	//
	// example:
	//
	// [{"routeId":"gr-dc000000000000000001","name":"httpbin","kind":"GatewayRoute","serviceIds":["svc-dc000000000000000001"]}]
	Routes []*ForceDeleteSourceResponseBodyDataRoutes `json:"routes,omitempty" xml:"routes,omitempty" type:"Repeated"`
	// The gateway services to be verified, including services that have recorded references to the target source and Kubernetes services that may be affected in the same gateway. The referencesSource field indicates whether a reference to the target source is recorded.
	//
	// example:
	//
	// [{"serviceId":"svc-dc000000000000000001","name":"httpbin","namespace":"default","ports":[{"name":"http","port":80,"protocol":"HTTP"}],"referencesSource":true}]
	Services []*ForceDeleteSourceResponseBodyDataServices `json:"services,omitempty" xml:"services,omitempty" type:"Repeated"`
	// The target ACK source.
	Source *ForceDeleteSourceResponseBodyDataSource `json:"source,omitempty" xml:"source,omitempty" type:"Struct"`
	// The traffic interruption risks and the items to be verified by the user.
	//
	// example:
	//
	// The gateway services and routes will be retained. Verify the remaining ACK clusters provide Services with the same names, namespaces, and ports and have available backends. Affected routes may lose traffic or return 503.
	Warning *string `json:"warning,omitempty" xml:"warning,omitempty"`
}

func (s ForceDeleteSourceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ForceDeleteSourceResponseBodyData) GoString() string {
	return s.String()
}

func (s *ForceDeleteSourceResponseBodyData) GetBlocker() *string {
	return s.Blocker
}

func (s *ForceDeleteSourceResponseBodyData) GetConfirmationToken() *string {
	return s.ConfirmationToken
}

func (s *ForceDeleteSourceResponseBodyData) GetRemainingSources() []*ForceDeleteSourceResponseBodyDataRemainingSources {
	return s.RemainingSources
}

func (s *ForceDeleteSourceResponseBodyData) GetRoutes() []*ForceDeleteSourceResponseBodyDataRoutes {
	return s.Routes
}

func (s *ForceDeleteSourceResponseBodyData) GetServices() []*ForceDeleteSourceResponseBodyDataServices {
	return s.Services
}

func (s *ForceDeleteSourceResponseBodyData) GetSource() *ForceDeleteSourceResponseBodyDataSource {
	return s.Source
}

func (s *ForceDeleteSourceResponseBodyData) GetWarning() *string {
	return s.Warning
}

func (s *ForceDeleteSourceResponseBodyData) SetBlocker(v string) *ForceDeleteSourceResponseBodyData {
	s.Blocker = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyData) SetConfirmationToken(v string) *ForceDeleteSourceResponseBodyData {
	s.ConfirmationToken = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyData) SetRemainingSources(v []*ForceDeleteSourceResponseBodyDataRemainingSources) *ForceDeleteSourceResponseBodyData {
	s.RemainingSources = v
	return s
}

func (s *ForceDeleteSourceResponseBodyData) SetRoutes(v []*ForceDeleteSourceResponseBodyDataRoutes) *ForceDeleteSourceResponseBodyData {
	s.Routes = v
	return s
}

func (s *ForceDeleteSourceResponseBodyData) SetServices(v []*ForceDeleteSourceResponseBodyDataServices) *ForceDeleteSourceResponseBodyData {
	s.Services = v
	return s
}

func (s *ForceDeleteSourceResponseBodyData) SetSource(v *ForceDeleteSourceResponseBodyDataSource) *ForceDeleteSourceResponseBodyData {
	s.Source = v
	return s
}

func (s *ForceDeleteSourceResponseBodyData) SetWarning(v string) *ForceDeleteSourceResponseBodyData {
	s.Warning = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyData) Validate() error {
	if s.RemainingSources != nil {
		for _, item := range s.RemainingSources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Routes != nil {
		for _, item := range s.Routes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Services != nil {
		for _, item := range s.Services {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Source != nil {
		if err := s.Source.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ForceDeleteSourceResponseBodyDataRemainingSources struct {
	// The ID of the ACK cluster to which the target service source belongs.
	//
	// example:
	//
	// c00000000000000000000000000000001
	ClusterId *string `json:"clusterId,omitempty" xml:"clusterId,omitempty"`
	// The name of the target ACK service source in the gateway.
	//
	// example:
	//
	// ack-source-a
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The ID of the target ACK service source.
	//
	// example:
	//
	// src-dc000000000000000001
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
}

func (s ForceDeleteSourceResponseBodyDataRemainingSources) String() string {
	return dara.Prettify(s)
}

func (s ForceDeleteSourceResponseBodyDataRemainingSources) GoString() string {
	return s.String()
}

func (s *ForceDeleteSourceResponseBodyDataRemainingSources) GetClusterId() *string {
	return s.ClusterId
}

func (s *ForceDeleteSourceResponseBodyDataRemainingSources) GetName() *string {
	return s.Name
}

func (s *ForceDeleteSourceResponseBodyDataRemainingSources) GetSourceId() *string {
	return s.SourceId
}

func (s *ForceDeleteSourceResponseBodyDataRemainingSources) SetClusterId(v string) *ForceDeleteSourceResponseBodyDataRemainingSources {
	s.ClusterId = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataRemainingSources) SetName(v string) *ForceDeleteSourceResponseBodyDataRemainingSources {
	s.Name = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataRemainingSources) SetSourceId(v string) *ForceDeleteSourceResponseBodyDataRemainingSources {
	s.SourceId = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataRemainingSources) Validate() error {
	return dara.Validate(s)
}

type ForceDeleteSourceResponseBodyDataRoutes struct {
	// The deployment status. Valid values: NotDeployed, Deploying, Deployed, and DeployFailed.
	//
	// example:
	//
	// Deployed
	DeployStatus *string `json:"deployStatus,omitempty" xml:"deployStatus,omitempty"`
	// The ID of the environment where the route resides. This field is not returned when kind is GatewayRoute.
	//
	// example:
	//
	// env-xxx
	EnvironmentId *string `json:"environmentId,omitempty" xml:"environmentId,omitempty"`
	// The ID of the HTTP API to which the route belongs. This field is not returned when kind is GatewayRoute.
	//
	// example:
	//
	// api-xxx
	HttpApiId *string `json:"httpApiId,omitempty" xml:"httpApiId,omitempty"`
	// The route type. Valid values: GatewayRoute, HttpApiRoute, HttpApiOperation, and HttpApiEnvironment.
	//
	// example:
	//
	// GatewayRoute
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The name of the affected route.
	//
	// example:
	//
	// httpbin
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The ID of the affected route or HTTP API published route. The specific type is indicated by the kind field.
	//
	// example:
	//
	// gr-dc000000000000000001
	RouteId *string `json:"routeId,omitempty" xml:"routeId,omitempty"`
	// The list of IDs of the affected services referenced by the route.
	ServiceIds []*string `json:"serviceIds,omitempty" xml:"serviceIds,omitempty" type:"Repeated"`
}

func (s ForceDeleteSourceResponseBodyDataRoutes) String() string {
	return dara.Prettify(s)
}

func (s ForceDeleteSourceResponseBodyDataRoutes) GoString() string {
	return s.String()
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) GetDeployStatus() *string {
	return s.DeployStatus
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) GetEnvironmentId() *string {
	return s.EnvironmentId
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) GetHttpApiId() *string {
	return s.HttpApiId
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) GetKind() *string {
	return s.Kind
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) GetName() *string {
	return s.Name
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) GetRouteId() *string {
	return s.RouteId
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) GetServiceIds() []*string {
	return s.ServiceIds
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) SetDeployStatus(v string) *ForceDeleteSourceResponseBodyDataRoutes {
	s.DeployStatus = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) SetEnvironmentId(v string) *ForceDeleteSourceResponseBodyDataRoutes {
	s.EnvironmentId = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) SetHttpApiId(v string) *ForceDeleteSourceResponseBodyDataRoutes {
	s.HttpApiId = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) SetKind(v string) *ForceDeleteSourceResponseBodyDataRoutes {
	s.Kind = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) SetName(v string) *ForceDeleteSourceResponseBodyDataRoutes {
	s.Name = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) SetRouteId(v string) *ForceDeleteSourceResponseBodyDataRoutes {
	s.RouteId = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) SetServiceIds(v []*string) *ForceDeleteSourceResponseBodyDataRoutes {
	s.ServiceIds = v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataRoutes) Validate() error {
	return dara.Validate(s)
}

type ForceDeleteSourceResponseBodyDataServices struct {
	// The name of the Kubernetes service.
	//
	// example:
	//
	// httpbin
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The namespace of the Kubernetes service.
	//
	// example:
	//
	// default
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// The list of ports listened to by the service.
	Ports []*ForceDeleteSourceResponseBodyDataServicesPorts `json:"ports,omitempty" xml:"ports,omitempty" type:"Repeated"`
	// Indicates whether a reference to the target source is recorded. A value of false indicates that the service may be affected.
	ReferencesSource *bool `json:"referencesSource,omitempty" xml:"referencesSource,omitempty"`
	// The ID of the gateway service, which corresponds to the affected service to be verified.
	//
	// example:
	//
	// svc-dc000000000000000001
	ServiceId *string `json:"serviceId,omitempty" xml:"serviceId,omitempty"`
}

func (s ForceDeleteSourceResponseBodyDataServices) String() string {
	return dara.Prettify(s)
}

func (s ForceDeleteSourceResponseBodyDataServices) GoString() string {
	return s.String()
}

func (s *ForceDeleteSourceResponseBodyDataServices) GetName() *string {
	return s.Name
}

func (s *ForceDeleteSourceResponseBodyDataServices) GetNamespace() *string {
	return s.Namespace
}

func (s *ForceDeleteSourceResponseBodyDataServices) GetPorts() []*ForceDeleteSourceResponseBodyDataServicesPorts {
	return s.Ports
}

func (s *ForceDeleteSourceResponseBodyDataServices) GetReferencesSource() *bool {
	return s.ReferencesSource
}

func (s *ForceDeleteSourceResponseBodyDataServices) GetServiceId() *string {
	return s.ServiceId
}

func (s *ForceDeleteSourceResponseBodyDataServices) SetName(v string) *ForceDeleteSourceResponseBodyDataServices {
	s.Name = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataServices) SetNamespace(v string) *ForceDeleteSourceResponseBodyDataServices {
	s.Namespace = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataServices) SetPorts(v []*ForceDeleteSourceResponseBodyDataServicesPorts) *ForceDeleteSourceResponseBodyDataServices {
	s.Ports = v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataServices) SetReferencesSource(v bool) *ForceDeleteSourceResponseBodyDataServices {
	s.ReferencesSource = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataServices) SetServiceId(v string) *ForceDeleteSourceResponseBodyDataServices {
	s.ServiceId = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataServices) Validate() error {
	if s.Ports != nil {
		for _, item := range s.Ports {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ForceDeleteSourceResponseBodyDataServicesPorts struct {
	// The name of the service port, such as http.
	//
	// example:
	//
	// http
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The port number listened to by the service.
	//
	// example:
	//
	// 80
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
	// The service protocol. Valid values: HTTP, HTTPS, TCP, UDP, GRPC, and DUBBO.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
}

func (s ForceDeleteSourceResponseBodyDataServicesPorts) String() string {
	return dara.Prettify(s)
}

func (s ForceDeleteSourceResponseBodyDataServicesPorts) GoString() string {
	return s.String()
}

func (s *ForceDeleteSourceResponseBodyDataServicesPorts) GetName() *string {
	return s.Name
}

func (s *ForceDeleteSourceResponseBodyDataServicesPorts) GetPort() *int32 {
	return s.Port
}

func (s *ForceDeleteSourceResponseBodyDataServicesPorts) GetProtocol() *string {
	return s.Protocol
}

func (s *ForceDeleteSourceResponseBodyDataServicesPorts) SetName(v string) *ForceDeleteSourceResponseBodyDataServicesPorts {
	s.Name = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataServicesPorts) SetPort(v int32) *ForceDeleteSourceResponseBodyDataServicesPorts {
	s.Port = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataServicesPorts) SetProtocol(v string) *ForceDeleteSourceResponseBodyDataServicesPorts {
	s.Protocol = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataServicesPorts) Validate() error {
	return dara.Validate(s)
}

type ForceDeleteSourceResponseBodyDataSource struct {
	// The ID of the ACK cluster to which the target service source belongs.
	//
	// example:
	//
	// c00000000000000000000000000000001
	ClusterId *string `json:"clusterId,omitempty" xml:"clusterId,omitempty"`
	// The name of the target ACK service source in the gateway.
	//
	// example:
	//
	// ack-source-a
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The ID of the target ACK service source.
	//
	// example:
	//
	// src-dc000000000000000001
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
}

func (s ForceDeleteSourceResponseBodyDataSource) String() string {
	return dara.Prettify(s)
}

func (s ForceDeleteSourceResponseBodyDataSource) GoString() string {
	return s.String()
}

func (s *ForceDeleteSourceResponseBodyDataSource) GetClusterId() *string {
	return s.ClusterId
}

func (s *ForceDeleteSourceResponseBodyDataSource) GetName() *string {
	return s.Name
}

func (s *ForceDeleteSourceResponseBodyDataSource) GetSourceId() *string {
	return s.SourceId
}

func (s *ForceDeleteSourceResponseBodyDataSource) SetClusterId(v string) *ForceDeleteSourceResponseBodyDataSource {
	s.ClusterId = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataSource) SetName(v string) *ForceDeleteSourceResponseBodyDataSource {
	s.Name = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataSource) SetSourceId(v string) *ForceDeleteSourceResponseBodyDataSource {
	s.SourceId = &v
	return s
}

func (s *ForceDeleteSourceResponseBodyDataSource) Validate() error {
	return dara.Validate(s)
}
