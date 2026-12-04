// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateServerGroupServersAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateServerGroupServersAttributeRequest
	GetClientToken() *string
	SetDryRun(v bool) *UpdateServerGroupServersAttributeRequest
	GetDryRun() *bool
	SetServerGroupId(v string) *UpdateServerGroupServersAttributeRequest
	GetServerGroupId() *string
	SetServers(v []*UpdateServerGroupServersAttributeRequestServers) *UpdateServerGroupServersAttributeRequest
	GetServers() []*UpdateServerGroupServersAttributeRequestServers
}

type UpdateServerGroupServersAttributeRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the token, but you must make sure that the token is unique among different requests. The token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- may be different for each API request.
	//
	// example:
	//
	// 593B0448-D13E-4C56-AC0D-FDF0******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: performs a dry run. The system checks the request for potential issues, including missing parameter values, incorrect request format, and service limits. If the request fails the dry run, an error code is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends a Normal request, passes the dry run, and returns an HTTP 2xx status code. The operation to update the weight and description of the backend server in the server group is directly performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The server group ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// sgp-atstuj3rtop****
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
	// The backend server group list. You can specify up to 40 servers in a single invoke.
	//
	// This parameter is required.
	Servers []*UpdateServerGroupServersAttributeRequestServers `json:"Servers,omitempty" xml:"Servers,omitempty" type:"Repeated"`
}

func (s UpdateServerGroupServersAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateServerGroupServersAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateServerGroupServersAttributeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateServerGroupServersAttributeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateServerGroupServersAttributeRequest) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *UpdateServerGroupServersAttributeRequest) GetServers() []*UpdateServerGroupServersAttributeRequestServers {
	return s.Servers
}

func (s *UpdateServerGroupServersAttributeRequest) SetClientToken(v string) *UpdateServerGroupServersAttributeRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateServerGroupServersAttributeRequest) SetDryRun(v bool) *UpdateServerGroupServersAttributeRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateServerGroupServersAttributeRequest) SetServerGroupId(v string) *UpdateServerGroupServersAttributeRequest {
	s.ServerGroupId = &v
	return s
}

func (s *UpdateServerGroupServersAttributeRequest) SetServers(v []*UpdateServerGroupServersAttributeRequestServers) *UpdateServerGroupServersAttributeRequest {
	s.Servers = v
	return s
}

func (s *UpdateServerGroupServersAttributeRequest) Validate() error {
	if s.Servers != nil {
		for _, item := range s.Servers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateServerGroupServersAttributeRequestServers struct {
	// The description of the backend server. The description must be 2 to 256 characters in length and cannot start with http:// or https://.
	//
	// example:
	//
	// test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The port used by the backend server. Valid values: **1*	- to **65535**.
	//
	// > This parameter does not take effect when **ServerType*	- is set to **Fc**.
	//
	// example:
	//
	// 80
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
	// The backend server ID.
	//
	// - If **ServerType*	- is set to **Ecs**, **Eni**, or **Eci**, this parameter specifies the resource ID of the ECS instance, ENI, or ECI.
	//
	// - If **ServerType*	- is set to **Ip**, this parameter specifies the IP address.
	//
	// - If **ServerType*	- is set to **Fc**, this parameter specifies the ARN of the function.
	//
	// example:
	//
	// ecs-123
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	// The IP address.
	//
	// example:
	//
	// 192.168.1.1
	ServerIp *string `json:"ServerIp,omitempty" xml:"ServerIp,omitempty"`
	// The server type of the backend server. Valid values:
	//
	// - **Ecs**: ECS instance.
	//
	// - **Eni**: network interface controller (NIC).
	//
	// - **Eci**: elastic container instance.
	//
	// - **Ip**: IP address.
	//
	// - **Fc**: Function Compute.
	//
	// This parameter is required.
	//
	// example:
	//
	// ecs
	ServerType *string `json:"ServerType,omitempty" xml:"ServerType,omitempty"`
	// The weight of the backend server. Valid values: **0*	- to **100**. Default value: **100**. If the weight is set to **0**, no requests are forwarded to the backend server. You can specify up to 40 servers in a single request.
	//
	// > This parameter does not take effect when **ServerType*	- is set to **Fc**.
	//
	// example:
	//
	// 100
	Weight *int32 `json:"Weight,omitempty" xml:"Weight,omitempty"`
}

func (s UpdateServerGroupServersAttributeRequestServers) String() string {
	return dara.Prettify(s)
}

func (s UpdateServerGroupServersAttributeRequestServers) GoString() string {
	return s.String()
}

func (s *UpdateServerGroupServersAttributeRequestServers) GetDescription() *string {
	return s.Description
}

func (s *UpdateServerGroupServersAttributeRequestServers) GetPort() *int32 {
	return s.Port
}

func (s *UpdateServerGroupServersAttributeRequestServers) GetServerId() *string {
	return s.ServerId
}

func (s *UpdateServerGroupServersAttributeRequestServers) GetServerIp() *string {
	return s.ServerIp
}

func (s *UpdateServerGroupServersAttributeRequestServers) GetServerType() *string {
	return s.ServerType
}

func (s *UpdateServerGroupServersAttributeRequestServers) GetWeight() *int32 {
	return s.Weight
}

func (s *UpdateServerGroupServersAttributeRequestServers) SetDescription(v string) *UpdateServerGroupServersAttributeRequestServers {
	s.Description = &v
	return s
}

func (s *UpdateServerGroupServersAttributeRequestServers) SetPort(v int32) *UpdateServerGroupServersAttributeRequestServers {
	s.Port = &v
	return s
}

func (s *UpdateServerGroupServersAttributeRequestServers) SetServerId(v string) *UpdateServerGroupServersAttributeRequestServers {
	s.ServerId = &v
	return s
}

func (s *UpdateServerGroupServersAttributeRequestServers) SetServerIp(v string) *UpdateServerGroupServersAttributeRequestServers {
	s.ServerIp = &v
	return s
}

func (s *UpdateServerGroupServersAttributeRequestServers) SetServerType(v string) *UpdateServerGroupServersAttributeRequestServers {
	s.ServerType = &v
	return s
}

func (s *UpdateServerGroupServersAttributeRequestServers) SetWeight(v int32) *UpdateServerGroupServersAttributeRequestServers {
	s.Weight = &v
	return s
}

func (s *UpdateServerGroupServersAttributeRequestServers) Validate() error {
	return dara.Validate(s)
}
