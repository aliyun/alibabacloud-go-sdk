// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReversedRegisterServerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentVersion(v string) *ReversedRegisterServerRequest
	GetAgentVersion() *string
	SetBootMode(v string) *ReversedRegisterServerRequest
	GetBootMode() *string
	SetCpu(v int32) *ReversedRegisterServerRequest
	GetCpu() *int32
	SetDisks(v string) *ReversedRegisterServerRequest
	GetDisks() *string
	SetGatewayId(v string) *ReversedRegisterServerRequest
	GetGatewayId() *string
	SetHostname(v string) *ReversedRegisterServerRequest
	GetHostname() *string
	SetIpAddress(v string) *ReversedRegisterServerRequest
	GetIpAddress() *string
	SetMemory(v int64) *ReversedRegisterServerRequest
	GetMemory() *int64
	SetOsDetail(v string) *ReversedRegisterServerRequest
	GetOsDetail() *string
	SetOsType(v string) *ReversedRegisterServerRequest
	GetOsType() *string
	SetSecurityToken(v string) *ReversedRegisterServerRequest
	GetSecurityToken() *string
	SetServerId(v string) *ReversedRegisterServerRequest
	GetServerId() *string
	SetUserUid(v int64) *ReversedRegisterServerRequest
	GetUserUid() *int64
	SetVolumes(v string) *ReversedRegisterServerRequest
	GetVolumes() *string
}

type ReversedRegisterServerRequest struct {
	// The agent version.
	//
	// example:
	//
	// 3.7.3
	AgentVersion *string `json:"AgentVersion,omitempty" xml:"AgentVersion,omitempty"`
	// The boot mode.
	//
	// example:
	//
	// bios
	BootMode *string `json:"BootMode,omitempty" xml:"BootMode,omitempty"`
	// The number of CPU cores.
	//
	// example:
	//
	// 4
	Cpu *int32 `json:"Cpu,omitempty" xml:"Cpu,omitempty"`
	// The disk information.
	//
	// example:
	//
	// [{"id":"/dev/vda","boot":true,"size":21474836480}]
	Disks *string `json:"Disks,omitempty" xml:"Disks,omitempty"`
	// The ID of the gateway.
	//
	// example:
	//
	// gw-0004ka624vrxrkwvnerl
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The hostname.
	//
	// example:
	//
	// test
	Hostname *string `json:"Hostname,omitempty" xml:"Hostname,omitempty"`
	// The internal IP address.
	//
	// example:
	//
	// 192.168.2.2
	IpAddress *string `json:"IpAddress,omitempty" xml:"IpAddress,omitempty"`
	// The memory size.
	//
	// example:
	//
	// 4294967295
	Memory *int64 `json:"Memory,omitempty" xml:"Memory,omitempty"`
	// The operating system details.
	//
	// example:
	//
	// CentOS;7.8.2003
	OsDetail *string `json:"OsDetail,omitempty" xml:"OsDetail,omitempty"`
	// The operating system type.
	//
	// example:
	//
	// linux
	OsType        *string `json:"OsType,omitempty" xml:"OsType,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The ID of the protected server.
	//
	// example:
	//
	// sr-000ikcyl8ucxtxl5f7pi
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	// The UID of the Alibaba Cloud account to which the protected instance belongs.
	//
	// example:
	//
	// 1234567890123456
	UserUid *int64 `json:"UserUid,omitempty" xml:"UserUid,omitempty"`
	// The data volume information.
	//
	// example:
	//
	// [{"capacity":21473787904,"fsType":"ext4","label":"","used":-1}]
	Volumes *string `json:"Volumes,omitempty" xml:"Volumes,omitempty"`
}

func (s ReversedRegisterServerRequest) String() string {
	return dara.Prettify(s)
}

func (s ReversedRegisterServerRequest) GoString() string {
	return s.String()
}

func (s *ReversedRegisterServerRequest) GetAgentVersion() *string {
	return s.AgentVersion
}

func (s *ReversedRegisterServerRequest) GetBootMode() *string {
	return s.BootMode
}

func (s *ReversedRegisterServerRequest) GetCpu() *int32 {
	return s.Cpu
}

func (s *ReversedRegisterServerRequest) GetDisks() *string {
	return s.Disks
}

func (s *ReversedRegisterServerRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ReversedRegisterServerRequest) GetHostname() *string {
	return s.Hostname
}

func (s *ReversedRegisterServerRequest) GetIpAddress() *string {
	return s.IpAddress
}

func (s *ReversedRegisterServerRequest) GetMemory() *int64 {
	return s.Memory
}

func (s *ReversedRegisterServerRequest) GetOsDetail() *string {
	return s.OsDetail
}

func (s *ReversedRegisterServerRequest) GetOsType() *string {
	return s.OsType
}

func (s *ReversedRegisterServerRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *ReversedRegisterServerRequest) GetServerId() *string {
	return s.ServerId
}

func (s *ReversedRegisterServerRequest) GetUserUid() *int64 {
	return s.UserUid
}

func (s *ReversedRegisterServerRequest) GetVolumes() *string {
	return s.Volumes
}

func (s *ReversedRegisterServerRequest) SetAgentVersion(v string) *ReversedRegisterServerRequest {
	s.AgentVersion = &v
	return s
}

func (s *ReversedRegisterServerRequest) SetBootMode(v string) *ReversedRegisterServerRequest {
	s.BootMode = &v
	return s
}

func (s *ReversedRegisterServerRequest) SetCpu(v int32) *ReversedRegisterServerRequest {
	s.Cpu = &v
	return s
}

func (s *ReversedRegisterServerRequest) SetDisks(v string) *ReversedRegisterServerRequest {
	s.Disks = &v
	return s
}

func (s *ReversedRegisterServerRequest) SetGatewayId(v string) *ReversedRegisterServerRequest {
	s.GatewayId = &v
	return s
}

func (s *ReversedRegisterServerRequest) SetHostname(v string) *ReversedRegisterServerRequest {
	s.Hostname = &v
	return s
}

func (s *ReversedRegisterServerRequest) SetIpAddress(v string) *ReversedRegisterServerRequest {
	s.IpAddress = &v
	return s
}

func (s *ReversedRegisterServerRequest) SetMemory(v int64) *ReversedRegisterServerRequest {
	s.Memory = &v
	return s
}

func (s *ReversedRegisterServerRequest) SetOsDetail(v string) *ReversedRegisterServerRequest {
	s.OsDetail = &v
	return s
}

func (s *ReversedRegisterServerRequest) SetOsType(v string) *ReversedRegisterServerRequest {
	s.OsType = &v
	return s
}

func (s *ReversedRegisterServerRequest) SetSecurityToken(v string) *ReversedRegisterServerRequest {
	s.SecurityToken = &v
	return s
}

func (s *ReversedRegisterServerRequest) SetServerId(v string) *ReversedRegisterServerRequest {
	s.ServerId = &v
	return s
}

func (s *ReversedRegisterServerRequest) SetUserUid(v int64) *ReversedRegisterServerRequest {
	s.UserUid = &v
	return s
}

func (s *ReversedRegisterServerRequest) SetVolumes(v string) *ReversedRegisterServerRequest {
	s.Volumes = &v
	return s
}

func (s *ReversedRegisterServerRequest) Validate() error {
	return dara.Validate(s)
}
