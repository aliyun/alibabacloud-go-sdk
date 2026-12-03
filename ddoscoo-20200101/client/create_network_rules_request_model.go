// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNetworkRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIpMode(v string) *CreateNetworkRulesRequest
	GetIpMode() *string
	SetNetworkRules(v string) *CreateNetworkRulesRequest
	GetNetworkRules() *string
}

type CreateNetworkRulesRequest struct {
	// The IP forwarding mode. Valid values:
	//
	// - **v6tov4**: forwards requests from IPv6 clients to IPv4 origin servers.
	//
	// - **fnat**: forwards requests to origin servers that use the same IP version as the clients. Specifically, requests from IPv4 clients are forwarded to IPv4 origin servers, and requests from IPv6 clients are forwarded to IPv6 origin servers.
	//
	// example:
	//
	// fnat
	IpMode *string `json:"IpMode,omitempty" xml:"IpMode,omitempty"`
	// The details of the port forwarding rules, expressed as a string in JSON format. The structure is as follows:
	//
	// - **InstanceId**: String type, required. The Anti-DDoS Pro or Anti-DDoS Premium instance ID.
	//
	// - **Protocol**: String type, required. The forwarding protocol type. Valid values: **tcp*	- and **udp**.
	//
	// - **FrontendPort**: Integer type, required. The redirection port.
	//
	// - **BackendPort**: Integer type, required. The origin server port.
	//
	// - **RealServers**: JSON array type, required. The IP addresses of the origin server. A maximum of 20 IP addresses are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"InstanceId":"ddoscoo-cn-mp91j1ao****","Protocol":"tcp","FrontendPort":8080,"BackendPort":8080,"RealServers":["1.1.1.1","2.2.2.2"]}]
	NetworkRules *string `json:"NetworkRules,omitempty" xml:"NetworkRules,omitempty"`
}

func (s CreateNetworkRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateNetworkRulesRequest) GoString() string {
	return s.String()
}

func (s *CreateNetworkRulesRequest) GetIpMode() *string {
	return s.IpMode
}

func (s *CreateNetworkRulesRequest) GetNetworkRules() *string {
	return s.NetworkRules
}

func (s *CreateNetworkRulesRequest) SetIpMode(v string) *CreateNetworkRulesRequest {
	s.IpMode = &v
	return s
}

func (s *CreateNetworkRulesRequest) SetNetworkRules(v string) *CreateNetworkRulesRequest {
	s.NetworkRules = &v
	return s
}

func (s *CreateNetworkRulesRequest) Validate() error {
	return dara.Validate(s)
}
