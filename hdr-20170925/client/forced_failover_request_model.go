// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iForcedFailoverRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEipAddressId(v string) *ForcedFailoverRequest
	GetEipAddressId() *string
	SetRecoveryCpu(v int32) *ForcedFailoverRequest
	GetRecoveryCpu() *int32
	SetRecoveryEssdPerformanceLevel(v string) *ForcedFailoverRequest
	GetRecoveryEssdPerformanceLevel() *string
	SetRecoveryInstanceName(v string) *ForcedFailoverRequest
	GetRecoveryInstanceName() *string
	SetRecoveryInstanceType(v string) *ForcedFailoverRequest
	GetRecoveryInstanceType() *string
	SetRecoveryIpAddress(v string) *ForcedFailoverRequest
	GetRecoveryIpAddress() *string
	SetRecoveryMemory(v int64) *ForcedFailoverRequest
	GetRecoveryMemory() *int64
	SetRecoveryNetwork(v string) *ForcedFailoverRequest
	GetRecoveryNetwork() *string
	SetRecoveryPointId(v string) *ForcedFailoverRequest
	GetRecoveryPointId() *string
	SetRecoveryPointTime(v int64) *ForcedFailoverRequest
	GetRecoveryPointTime() *int64
	SetRecoveryPostScriptContent(v string) *ForcedFailoverRequest
	GetRecoveryPostScriptContent() *string
	SetRecoveryPostScriptType(v string) *ForcedFailoverRequest
	GetRecoveryPostScriptType() *string
	SetRecoveryReserveIp(v bool) *ForcedFailoverRequest
	GetRecoveryReserveIp() *bool
	SetRecoveryUseDhcp(v bool) *ForcedFailoverRequest
	GetRecoveryUseDhcp() *bool
	SetRecoveryUseEssd(v bool) *ForcedFailoverRequest
	GetRecoveryUseEssd() *bool
	SetRecoveryUseSsd(v bool) *ForcedFailoverRequest
	GetRecoveryUseSsd() *bool
	SetSecurityToken(v string) *ForcedFailoverRequest
	GetSecurityToken() *string
	SetServerId(v string) *ForcedFailoverRequest
	GetServerId() *string
}

type ForcedFailoverRequest struct {
	// The ID of the elastic network interface (ENI) that is attached to the instance for failover.
	//
	// example:
	//
	// eip-bp1x7nua6eab8m4vsis9k
	EipAddressId *string `json:"EipAddressId,omitempty" xml:"EipAddressId,omitempty"`
	// The number of vCPUs for the failover instance.
	//
	// example:
	//
	// 4
	RecoveryCpu *int32 `json:"RecoveryCpu,omitempty" xml:"RecoveryCpu,omitempty"`
	// The performance level (PL) of the ESSD. The supported PL is determined by the minimum cloud disk size.
	//
	// example:
	//
	// PL2
	RecoveryEssdPerformanceLevel *string `json:"RecoveryEssdPerformanceLevel,omitempty" xml:"RecoveryEssdPerformanceLevel,omitempty"`
	// The name of the failover instance.
	//
	// example:
	//
	// HDR_Recovery-sr-000bzkmmlwghq3soqry2
	RecoveryInstanceName *string `json:"RecoveryInstanceName,omitempty" xml:"RecoveryInstanceName,omitempty"`
	// The instance type of the failover instance.
	//
	// example:
	//
	// ecs.r5.3xlarge
	RecoveryInstanceType *string `json:"RecoveryInstanceType,omitempty" xml:"RecoveryInstanceType,omitempty"`
	// The IP address that is manually specified for the failover instance.
	//
	// example:
	//
	// 192.168.2.2
	RecoveryIpAddress *string `json:"RecoveryIpAddress,omitempty" xml:"RecoveryIpAddress,omitempty"`
	// The memory size of the failover instance.
	//
	// example:
	//
	// 4294967296
	RecoveryMemory *int64 `json:"RecoveryMemory,omitempty" xml:"RecoveryMemory,omitempty"`
	// The ID of the vSwitch where the failover instance is located.
	//
	// example:
	//
	// vsw-bp1fh05y7ybq9kep6rtwu
	RecoveryNetwork *string `json:"RecoveryNetwork,omitempty" xml:"RecoveryNetwork,omitempty"`
	// The recovery point ID.
	//
	// example:
	//
	// rp-000184qxs690bth6jyqn
	RecoveryPointId *string `json:"RecoveryPointId,omitempty" xml:"RecoveryPointId,omitempty"`
	// The time of the recovery point.
	//
	// example:
	//
	// 1636526948
	RecoveryPointTime *int64 `json:"RecoveryPointTime,omitempty" xml:"RecoveryPointTime,omitempty"`
	// The content of the script to execute after the failover instance starts.
	//
	// example:
	//
	// echo \"127.0.0.1 kubernetes.docker.internal\" >> /etc/hosts
	RecoveryPostScriptContent *string `json:"RecoveryPostScriptContent,omitempty" xml:"RecoveryPostScriptContent,omitempty"`
	// The type of the script to execute after the failover instance starts.
	//
	// example:
	//
	// SHELL
	RecoveryPostScriptType *string `json:"RecoveryPostScriptType,omitempty" xml:"RecoveryPostScriptType,omitempty"`
	// Indicates whether the failover instance retains the IP address of the source server.
	//
	// example:
	//
	// false
	RecoveryReserveIp *bool `json:"RecoveryReserveIp,omitempty" xml:"RecoveryReserveIp,omitempty"`
	// Indicates whether the failover instance uses Dynamic Host Configuration Protocol (DHCP) to assign an IP address.
	//
	// example:
	//
	// false
	RecoveryUseDhcp *bool `json:"RecoveryUseDhcp,omitempty" xml:"RecoveryUseDhcp,omitempty"`
	// Indicates whether the cloud disks of the failover instance are Enhanced SSDs (ESSDs).
	//
	// example:
	//
	// false
	RecoveryUseEssd *bool `json:"RecoveryUseEssd,omitempty" xml:"RecoveryUseEssd,omitempty"`
	// Indicates whether the cloud disks of the failover instance are solid-state drives (SSDs).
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
	// sr-000ih1rl47q6hksc910d
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s ForcedFailoverRequest) String() string {
	return dara.Prettify(s)
}

func (s ForcedFailoverRequest) GoString() string {
	return s.String()
}

func (s *ForcedFailoverRequest) GetEipAddressId() *string {
	return s.EipAddressId
}

func (s *ForcedFailoverRequest) GetRecoveryCpu() *int32 {
	return s.RecoveryCpu
}

func (s *ForcedFailoverRequest) GetRecoveryEssdPerformanceLevel() *string {
	return s.RecoveryEssdPerformanceLevel
}

func (s *ForcedFailoverRequest) GetRecoveryInstanceName() *string {
	return s.RecoveryInstanceName
}

func (s *ForcedFailoverRequest) GetRecoveryInstanceType() *string {
	return s.RecoveryInstanceType
}

func (s *ForcedFailoverRequest) GetRecoveryIpAddress() *string {
	return s.RecoveryIpAddress
}

func (s *ForcedFailoverRequest) GetRecoveryMemory() *int64 {
	return s.RecoveryMemory
}

func (s *ForcedFailoverRequest) GetRecoveryNetwork() *string {
	return s.RecoveryNetwork
}

func (s *ForcedFailoverRequest) GetRecoveryPointId() *string {
	return s.RecoveryPointId
}

func (s *ForcedFailoverRequest) GetRecoveryPointTime() *int64 {
	return s.RecoveryPointTime
}

func (s *ForcedFailoverRequest) GetRecoveryPostScriptContent() *string {
	return s.RecoveryPostScriptContent
}

func (s *ForcedFailoverRequest) GetRecoveryPostScriptType() *string {
	return s.RecoveryPostScriptType
}

func (s *ForcedFailoverRequest) GetRecoveryReserveIp() *bool {
	return s.RecoveryReserveIp
}

func (s *ForcedFailoverRequest) GetRecoveryUseDhcp() *bool {
	return s.RecoveryUseDhcp
}

func (s *ForcedFailoverRequest) GetRecoveryUseEssd() *bool {
	return s.RecoveryUseEssd
}

func (s *ForcedFailoverRequest) GetRecoveryUseSsd() *bool {
	return s.RecoveryUseSsd
}

func (s *ForcedFailoverRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *ForcedFailoverRequest) GetServerId() *string {
	return s.ServerId
}

func (s *ForcedFailoverRequest) SetEipAddressId(v string) *ForcedFailoverRequest {
	s.EipAddressId = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryCpu(v int32) *ForcedFailoverRequest {
	s.RecoveryCpu = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryEssdPerformanceLevel(v string) *ForcedFailoverRequest {
	s.RecoveryEssdPerformanceLevel = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryInstanceName(v string) *ForcedFailoverRequest {
	s.RecoveryInstanceName = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryInstanceType(v string) *ForcedFailoverRequest {
	s.RecoveryInstanceType = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryIpAddress(v string) *ForcedFailoverRequest {
	s.RecoveryIpAddress = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryMemory(v int64) *ForcedFailoverRequest {
	s.RecoveryMemory = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryNetwork(v string) *ForcedFailoverRequest {
	s.RecoveryNetwork = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryPointId(v string) *ForcedFailoverRequest {
	s.RecoveryPointId = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryPointTime(v int64) *ForcedFailoverRequest {
	s.RecoveryPointTime = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryPostScriptContent(v string) *ForcedFailoverRequest {
	s.RecoveryPostScriptContent = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryPostScriptType(v string) *ForcedFailoverRequest {
	s.RecoveryPostScriptType = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryReserveIp(v bool) *ForcedFailoverRequest {
	s.RecoveryReserveIp = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryUseDhcp(v bool) *ForcedFailoverRequest {
	s.RecoveryUseDhcp = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryUseEssd(v bool) *ForcedFailoverRequest {
	s.RecoveryUseEssd = &v
	return s
}

func (s *ForcedFailoverRequest) SetRecoveryUseSsd(v bool) *ForcedFailoverRequest {
	s.RecoveryUseSsd = &v
	return s
}

func (s *ForcedFailoverRequest) SetSecurityToken(v string) *ForcedFailoverRequest {
	s.SecurityToken = &v
	return s
}

func (s *ForcedFailoverRequest) SetServerId(v string) *ForcedFailoverRequest {
	s.ServerId = &v
	return s
}

func (s *ForcedFailoverRequest) Validate() error {
	return dara.Validate(s)
}
