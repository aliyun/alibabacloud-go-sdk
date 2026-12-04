// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplaceServersInServerGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddedServers(v []*ReplaceServersInServerGroupRequestAddedServers) *ReplaceServersInServerGroupRequest
	GetAddedServers() []*ReplaceServersInServerGroupRequestAddedServers
	SetClientToken(v string) *ReplaceServersInServerGroupRequest
	GetClientToken() *string
	SetDryRun(v bool) *ReplaceServersInServerGroupRequest
	GetDryRun() *bool
	SetRemovedServers(v []*ReplaceServersInServerGroupRequestRemovedServers) *ReplaceServersInServerGroupRequest
	GetRemovedServers() []*ReplaceServersInServerGroupRequestRemovedServers
	SetServerGroupId(v string) *ReplaceServersInServerGroupRequest
	GetServerGroupId() *string
}

type ReplaceServersInServerGroupRequest struct {
	// The list of backend servers to add. You can specify up to 200 servers in a single request.
	//
	// This parameter is required.
	AddedServers []*ReplaceServersInServerGroupRequestAddedServers `json:"AddedServers,omitempty" xml:"AddedServers,omitempty" type:"Repeated"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// Generate a parameter value from your client to ensure uniqueness across different requests. ClientToken supports only ASCII characters.
	//
	// > If you do not specify this parameter, the system uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- may differ for each API request.
	//
	// example:
	//
	// 593B0448-D13E-4C56-AC0D-FDF0FDE0E9A3
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: performs a dry run without replacing backend servers in the server group. The system checks the required parameters, request syntax, and business limitations. If the check fails, the corresponding error is returned. If the check succeeds, the error code `DryRunOperation` is returned.
	//
	// - **false*	- (default): performs a dry run and sends the request. If the check succeeds, an `HTTP 2xx` status code is returned and the operation is performed.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The backend servers to remove.
	//
	// This parameter is required.
	RemovedServers []*ReplaceServersInServerGroupRequestRemovedServers `json:"RemovedServers,omitempty" xml:"RemovedServers,omitempty" type:"Repeated"`
	// The server group ID.
	//
	// >Server groups of the Function Compute type do not support replacing backend servers.
	//
	// This parameter is required.
	//
	// example:
	//
	// sgp-5114d593o96qxy****
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
}

func (s ReplaceServersInServerGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s ReplaceServersInServerGroupRequest) GoString() string {
	return s.String()
}

func (s *ReplaceServersInServerGroupRequest) GetAddedServers() []*ReplaceServersInServerGroupRequestAddedServers {
	return s.AddedServers
}

func (s *ReplaceServersInServerGroupRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ReplaceServersInServerGroupRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ReplaceServersInServerGroupRequest) GetRemovedServers() []*ReplaceServersInServerGroupRequestRemovedServers {
	return s.RemovedServers
}

func (s *ReplaceServersInServerGroupRequest) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *ReplaceServersInServerGroupRequest) SetAddedServers(v []*ReplaceServersInServerGroupRequestAddedServers) *ReplaceServersInServerGroupRequest {
	s.AddedServers = v
	return s
}

func (s *ReplaceServersInServerGroupRequest) SetClientToken(v string) *ReplaceServersInServerGroupRequest {
	s.ClientToken = &v
	return s
}

func (s *ReplaceServersInServerGroupRequest) SetDryRun(v bool) *ReplaceServersInServerGroupRequest {
	s.DryRun = &v
	return s
}

func (s *ReplaceServersInServerGroupRequest) SetRemovedServers(v []*ReplaceServersInServerGroupRequestRemovedServers) *ReplaceServersInServerGroupRequest {
	s.RemovedServers = v
	return s
}

func (s *ReplaceServersInServerGroupRequest) SetServerGroupId(v string) *ReplaceServersInServerGroupRequest {
	s.ServerGroupId = &v
	return s
}

func (s *ReplaceServersInServerGroupRequest) Validate() error {
	if s.AddedServers != nil {
		for _, item := range s.AddedServers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RemovedServers != nil {
		for _, item := range s.RemovedServers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ReplaceServersInServerGroupRequestAddedServers struct {
	// The description of the backend server. The description must be 2 to 256 characters in length and cannot start with http:// or https://.
	//
	// example:
	//
	// test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The port used by the backend server group. Valid values: **1*	- to **65535**. You can specify up to 200 servers in a single request.
	//
	// example:
	//
	// 80
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
	// The backend server ID. You can specify up to 200 servers in a single request.
	//
	// - If the server group type is **Instance**, set this parameter to the ID of an **Ecs**, **Eni**, or **Eci*	- resource.
	//
	// - If the server group type is **Ip**, set this parameter to an IP address.
	//
	// >Server groups of the Function Compute type do not support replacing backend servers. You can call [ListServerGroups](https://help.aliyun.com/document_detail/213627.html) to query the server group type.
	//
	// example:
	//
	// ecs-123
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	// The IP address.
	//
	// If **ServerType*	- is set to **Eni**, you can specify the primary private IP address or a secondary private IP address of the ENI.
	//
	// example:
	//
	// 192.168.1.1
	ServerIp *string `json:"ServerIp,omitempty" xml:"ServerIp,omitempty"`
	// The backend server type. You can specify up to 200 servers in a single call. Valid values:
	//
	// - **Ecs**: ECS instance.
	//
	// - **Eni**: ENI network interface controller (NIC) instance.
	//
	// - **Eci**: ECI elastic container.
	//
	// - **Ip**: IP address.
	//
	// - **Fc**: Function Compute.
	//
	// example:
	//
	// ecs
	ServerType *string `json:"ServerType,omitempty" xml:"ServerType,omitempty"`
	// The weight of the backend server. You can specify up to 200 servers in a single request.
	//
	// Valid values: **0*	- to **100**. Default value: **100**. If the weight is set to **0**, no requests are forwarded to the backend server.
	//
	// example:
	//
	// 100
	Weight *int32 `json:"Weight,omitempty" xml:"Weight,omitempty"`
}

func (s ReplaceServersInServerGroupRequestAddedServers) String() string {
	return dara.Prettify(s)
}

func (s ReplaceServersInServerGroupRequestAddedServers) GoString() string {
	return s.String()
}

func (s *ReplaceServersInServerGroupRequestAddedServers) GetDescription() *string {
	return s.Description
}

func (s *ReplaceServersInServerGroupRequestAddedServers) GetPort() *int32 {
	return s.Port
}

func (s *ReplaceServersInServerGroupRequestAddedServers) GetServerId() *string {
	return s.ServerId
}

func (s *ReplaceServersInServerGroupRequestAddedServers) GetServerIp() *string {
	return s.ServerIp
}

func (s *ReplaceServersInServerGroupRequestAddedServers) GetServerType() *string {
	return s.ServerType
}

func (s *ReplaceServersInServerGroupRequestAddedServers) GetWeight() *int32 {
	return s.Weight
}

func (s *ReplaceServersInServerGroupRequestAddedServers) SetDescription(v string) *ReplaceServersInServerGroupRequestAddedServers {
	s.Description = &v
	return s
}

func (s *ReplaceServersInServerGroupRequestAddedServers) SetPort(v int32) *ReplaceServersInServerGroupRequestAddedServers {
	s.Port = &v
	return s
}

func (s *ReplaceServersInServerGroupRequestAddedServers) SetServerId(v string) *ReplaceServersInServerGroupRequestAddedServers {
	s.ServerId = &v
	return s
}

func (s *ReplaceServersInServerGroupRequestAddedServers) SetServerIp(v string) *ReplaceServersInServerGroupRequestAddedServers {
	s.ServerIp = &v
	return s
}

func (s *ReplaceServersInServerGroupRequestAddedServers) SetServerType(v string) *ReplaceServersInServerGroupRequestAddedServers {
	s.ServerType = &v
	return s
}

func (s *ReplaceServersInServerGroupRequestAddedServers) SetWeight(v int32) *ReplaceServersInServerGroupRequestAddedServers {
	s.Weight = &v
	return s
}

func (s *ReplaceServersInServerGroupRequestAddedServers) Validate() error {
	return dara.Validate(s)
}

type ReplaceServersInServerGroupRequestRemovedServers struct {
	// The port used by the backend server. Valid values: **1*	- to **65535**. You can specify up to 200 servers in a single request.
	//
	// example:
	//
	// 81
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
	// The backend server ID. You can specify up to 200 servers in a single request.
	//
	// - If the server group type is **Instance**, set this parameter to the ID of an **Ecs**, **Eni**, or **Eci*	- resource.
	//
	// - If the server group type is **Ip**, set this parameter to an IP address.
	//
	// >Server groups of the Function Compute type do not support replacing backend servers. You can call [ListServerGroups](https://help.aliyun.com/document_detail/213627.html) to query the server group type.
	//
	// This parameter is required.
	//
	// example:
	//
	// i-bp1f9kdprbgy9uiu****
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	// The IP address.
	//
	// If **ServerType*	- is set to **Eni**, you can specify the primary private IP address or a secondary private IP address of the ENI.
	//
	// example:
	//
	// 192.168.1.12
	ServerIp *string `json:"ServerIp,omitempty" xml:"ServerIp,omitempty"`
	// The backend server type. You can specify up to 200 servers in a single call. Valid values:
	//
	// - **Ecs**: ECS instance.
	//
	// - **Eni**: ENI network interface controller (NIC) instance.
	//
	// - **Eci**: ECI elastic container.
	//
	// - **Ip**: IP address.
	//
	// example:
	//
	// ecs
	ServerType *string `json:"ServerType,omitempty" xml:"ServerType,omitempty"`
}

func (s ReplaceServersInServerGroupRequestRemovedServers) String() string {
	return dara.Prettify(s)
}

func (s ReplaceServersInServerGroupRequestRemovedServers) GoString() string {
	return s.String()
}

func (s *ReplaceServersInServerGroupRequestRemovedServers) GetPort() *int32 {
	return s.Port
}

func (s *ReplaceServersInServerGroupRequestRemovedServers) GetServerId() *string {
	return s.ServerId
}

func (s *ReplaceServersInServerGroupRequestRemovedServers) GetServerIp() *string {
	return s.ServerIp
}

func (s *ReplaceServersInServerGroupRequestRemovedServers) GetServerType() *string {
	return s.ServerType
}

func (s *ReplaceServersInServerGroupRequestRemovedServers) SetPort(v int32) *ReplaceServersInServerGroupRequestRemovedServers {
	s.Port = &v
	return s
}

func (s *ReplaceServersInServerGroupRequestRemovedServers) SetServerId(v string) *ReplaceServersInServerGroupRequestRemovedServers {
	s.ServerId = &v
	return s
}

func (s *ReplaceServersInServerGroupRequestRemovedServers) SetServerIp(v string) *ReplaceServersInServerGroupRequestRemovedServers {
	s.ServerIp = &v
	return s
}

func (s *ReplaceServersInServerGroupRequestRemovedServers) SetServerType(v string) *ReplaceServersInServerGroupRequestRemovedServers {
	s.ServerType = &v
	return s
}

func (s *ReplaceServersInServerGroupRequestRemovedServers) Validate() error {
	return dara.Validate(s)
}
