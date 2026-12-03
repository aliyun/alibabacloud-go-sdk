// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChangeRecoveryPointRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEipAddressId(v string) *ChangeRecoveryPointRequest
	GetEipAddressId() *string
	SetRecoveryCpu(v int32) *ChangeRecoveryPointRequest
	GetRecoveryCpu() *int32
	SetRecoveryEssdPerformanceLevel(v string) *ChangeRecoveryPointRequest
	GetRecoveryEssdPerformanceLevel() *string
	SetRecoveryInstanceName(v string) *ChangeRecoveryPointRequest
	GetRecoveryInstanceName() *string
	SetRecoveryInstanceType(v string) *ChangeRecoveryPointRequest
	GetRecoveryInstanceType() *string
	SetRecoveryIpAddress(v string) *ChangeRecoveryPointRequest
	GetRecoveryIpAddress() *string
	SetRecoveryMemory(v int64) *ChangeRecoveryPointRequest
	GetRecoveryMemory() *int64
	SetRecoveryNetwork(v string) *ChangeRecoveryPointRequest
	GetRecoveryNetwork() *string
	SetRecoveryPointId(v string) *ChangeRecoveryPointRequest
	GetRecoveryPointId() *string
	SetRecoveryPointTime(v int64) *ChangeRecoveryPointRequest
	GetRecoveryPointTime() *int64
	SetRecoveryPostScriptContent(v string) *ChangeRecoveryPointRequest
	GetRecoveryPostScriptContent() *string
	SetRecoveryPostScriptType(v string) *ChangeRecoveryPointRequest
	GetRecoveryPostScriptType() *string
	SetRecoveryReserveIp(v bool) *ChangeRecoveryPointRequest
	GetRecoveryReserveIp() *bool
	SetRecoveryUseDhcp(v bool) *ChangeRecoveryPointRequest
	GetRecoveryUseDhcp() *bool
	SetRecoveryUseEssd(v bool) *ChangeRecoveryPointRequest
	GetRecoveryUseEssd() *bool
	SetRecoveryUseSsd(v bool) *ChangeRecoveryPointRequest
	GetRecoveryUseSsd() *bool
	SetSecurityToken(v string) *ChangeRecoveryPointRequest
	GetSecurityToken() *string
	SetServerId(v string) *ChangeRecoveryPointRequest
	GetServerId() *string
}

type ChangeRecoveryPointRequest struct {
	// The ID of the elastic network interfaces (ENIs) attached to the recovered instance, which acts as a network interface controller (NIC).
	//
	// example:
	//
	// eip-2zelae2qye2ztjfj82f9z
	EipAddressId *string `json:"EipAddressId,omitempty" xml:"EipAddressId,omitempty"`
	// The number of CPU cores for the recovered instance.
	//
	// example:
	//
	// 4
	RecoveryCpu *int32 `json:"RecoveryCpu,omitempty" xml:"RecoveryCpu,omitempty"`
	// The performance level (PL) of the ESSD. The supported PLs are determined based on the minimum cloud disk size.
	//
	// example:
	//
	// PL1
	RecoveryEssdPerformanceLevel *string `json:"RecoveryEssdPerformanceLevel,omitempty" xml:"RecoveryEssdPerformanceLevel,omitempty"`
	// The name of the recovered instance.
	//
	// example:
	//
	// HDR_Recovery-sr-000c9550g8gycc8oi4fb-cpr
	RecoveryInstanceName *string `json:"RecoveryInstanceName,omitempty" xml:"RecoveryInstanceName,omitempty"`
	// The instance type of the recovered instance.
	//
	// example:
	//
	// ecs.r6.3xlarge
	RecoveryInstanceType *string `json:"RecoveryInstanceType,omitempty" xml:"RecoveryInstanceType,omitempty"`
	// The manually specified IP address for the recovered instance.
	//
	// example:
	//
	// 192.168.2.2
	RecoveryIpAddress *string `json:"RecoveryIpAddress,omitempty" xml:"RecoveryIpAddress,omitempty"`
	// The memory size of the recovered instance.
	//
	// example:
	//
	// 4294967296
	RecoveryMemory *int64 `json:"RecoveryMemory,omitempty" xml:"RecoveryMemory,omitempty"`
	// The ID of the vSwitch to which the recovered instance belongs.
	//
	// example:
	//
	// vsw-uf61v3bg6r790ir22jqv4
	RecoveryNetwork *string `json:"RecoveryNetwork,omitempty" xml:"RecoveryNetwork,omitempty"`
	// The ID of the recovery point.
	//
	// example:
	//
	// rp-0001625ljmig7ahibe0y
	RecoveryPointId *string `json:"RecoveryPointId,omitempty" xml:"RecoveryPointId,omitempty"`
	// The time of the recovery point.
	//
	// example:
	//
	// 1637002799
	RecoveryPointTime *int64 `json:"RecoveryPointTime,omitempty" xml:"RecoveryPointTime,omitempty"`
	// The content of the script to be executed after the recovered instance starts.
	//
	// example:
	//
	// echo \"127.0.0.1 kubernetes.docker.internal\" >> /etc/hosts
	RecoveryPostScriptContent *string `json:"RecoveryPostScriptContent,omitempty" xml:"RecoveryPostScriptContent,omitempty"`
	// The type of the script to be executed after the recovered instance starts.
	//
	// example:
	//
	// SHELL
	RecoveryPostScriptType *string `json:"RecoveryPostScriptType,omitempty" xml:"RecoveryPostScriptType,omitempty"`
	// Specifies whether the recovered instance retains the IP address of the source server.
	//
	// example:
	//
	// false
	RecoveryReserveIp *bool `json:"RecoveryReserveIp,omitempty" xml:"RecoveryReserveIp,omitempty"`
	// Specifies whether the recovered instance uses DHCP to allocate IP addresses.
	//
	// example:
	//
	// true
	RecoveryUseDhcp *bool `json:"RecoveryUseDhcp,omitempty" xml:"RecoveryUseDhcp,omitempty"`
	// Specifies whether the recovered instance uses ESSDs.
	//
	// example:
	//
	// false
	RecoveryUseEssd *bool `json:"RecoveryUseEssd,omitempty" xml:"RecoveryUseEssd,omitempty"`
	// Specifies whether the recovered instance uses SSDs.
	//
	// example:
	//
	// false
	RecoveryUseSsd *bool   `json:"RecoveryUseSsd,omitempty" xml:"RecoveryUseSsd,omitempty"`
	SecurityToken  *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The ID of the protected server.
	//
	// example:
	//
	// sr-000bak4sdet6gv8q0c2j
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s ChangeRecoveryPointRequest) String() string {
	return dara.Prettify(s)
}

func (s ChangeRecoveryPointRequest) GoString() string {
	return s.String()
}

func (s *ChangeRecoveryPointRequest) GetEipAddressId() *string {
	return s.EipAddressId
}

func (s *ChangeRecoveryPointRequest) GetRecoveryCpu() *int32 {
	return s.RecoveryCpu
}

func (s *ChangeRecoveryPointRequest) GetRecoveryEssdPerformanceLevel() *string {
	return s.RecoveryEssdPerformanceLevel
}

func (s *ChangeRecoveryPointRequest) GetRecoveryInstanceName() *string {
	return s.RecoveryInstanceName
}

func (s *ChangeRecoveryPointRequest) GetRecoveryInstanceType() *string {
	return s.RecoveryInstanceType
}

func (s *ChangeRecoveryPointRequest) GetRecoveryIpAddress() *string {
	return s.RecoveryIpAddress
}

func (s *ChangeRecoveryPointRequest) GetRecoveryMemory() *int64 {
	return s.RecoveryMemory
}

func (s *ChangeRecoveryPointRequest) GetRecoveryNetwork() *string {
	return s.RecoveryNetwork
}

func (s *ChangeRecoveryPointRequest) GetRecoveryPointId() *string {
	return s.RecoveryPointId
}

func (s *ChangeRecoveryPointRequest) GetRecoveryPointTime() *int64 {
	return s.RecoveryPointTime
}

func (s *ChangeRecoveryPointRequest) GetRecoveryPostScriptContent() *string {
	return s.RecoveryPostScriptContent
}

func (s *ChangeRecoveryPointRequest) GetRecoveryPostScriptType() *string {
	return s.RecoveryPostScriptType
}

func (s *ChangeRecoveryPointRequest) GetRecoveryReserveIp() *bool {
	return s.RecoveryReserveIp
}

func (s *ChangeRecoveryPointRequest) GetRecoveryUseDhcp() *bool {
	return s.RecoveryUseDhcp
}

func (s *ChangeRecoveryPointRequest) GetRecoveryUseEssd() *bool {
	return s.RecoveryUseEssd
}

func (s *ChangeRecoveryPointRequest) GetRecoveryUseSsd() *bool {
	return s.RecoveryUseSsd
}

func (s *ChangeRecoveryPointRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *ChangeRecoveryPointRequest) GetServerId() *string {
	return s.ServerId
}

func (s *ChangeRecoveryPointRequest) SetEipAddressId(v string) *ChangeRecoveryPointRequest {
	s.EipAddressId = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryCpu(v int32) *ChangeRecoveryPointRequest {
	s.RecoveryCpu = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryEssdPerformanceLevel(v string) *ChangeRecoveryPointRequest {
	s.RecoveryEssdPerformanceLevel = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryInstanceName(v string) *ChangeRecoveryPointRequest {
	s.RecoveryInstanceName = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryInstanceType(v string) *ChangeRecoveryPointRequest {
	s.RecoveryInstanceType = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryIpAddress(v string) *ChangeRecoveryPointRequest {
	s.RecoveryIpAddress = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryMemory(v int64) *ChangeRecoveryPointRequest {
	s.RecoveryMemory = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryNetwork(v string) *ChangeRecoveryPointRequest {
	s.RecoveryNetwork = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryPointId(v string) *ChangeRecoveryPointRequest {
	s.RecoveryPointId = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryPointTime(v int64) *ChangeRecoveryPointRequest {
	s.RecoveryPointTime = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryPostScriptContent(v string) *ChangeRecoveryPointRequest {
	s.RecoveryPostScriptContent = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryPostScriptType(v string) *ChangeRecoveryPointRequest {
	s.RecoveryPostScriptType = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryReserveIp(v bool) *ChangeRecoveryPointRequest {
	s.RecoveryReserveIp = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryUseDhcp(v bool) *ChangeRecoveryPointRequest {
	s.RecoveryUseDhcp = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryUseEssd(v bool) *ChangeRecoveryPointRequest {
	s.RecoveryUseEssd = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetRecoveryUseSsd(v bool) *ChangeRecoveryPointRequest {
	s.RecoveryUseSsd = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetSecurityToken(v string) *ChangeRecoveryPointRequest {
	s.SecurityToken = &v
	return s
}

func (s *ChangeRecoveryPointRequest) SetServerId(v string) *ChangeRecoveryPointRequest {
	s.ServerId = &v
	return s
}

func (s *ChangeRecoveryPointRequest) Validate() error {
	return dara.Validate(s)
}
