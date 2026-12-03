// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestFailoverRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEipAddressId(v string) *TestFailoverRequest
	GetEipAddressId() *string
	SetRecoveryCpu(v int32) *TestFailoverRequest
	GetRecoveryCpu() *int32
	SetRecoveryEssdPerformanceLevel(v string) *TestFailoverRequest
	GetRecoveryEssdPerformanceLevel() *string
	SetRecoveryInstanceName(v string) *TestFailoverRequest
	GetRecoveryInstanceName() *string
	SetRecoveryInstanceType(v string) *TestFailoverRequest
	GetRecoveryInstanceType() *string
	SetRecoveryIpAddress(v string) *TestFailoverRequest
	GetRecoveryIpAddress() *string
	SetRecoveryMemory(v int64) *TestFailoverRequest
	GetRecoveryMemory() *int64
	SetRecoveryNetwork(v string) *TestFailoverRequest
	GetRecoveryNetwork() *string
	SetRecoveryPointId(v string) *TestFailoverRequest
	GetRecoveryPointId() *string
	SetRecoveryPointTime(v int64) *TestFailoverRequest
	GetRecoveryPointTime() *int64
	SetRecoveryPostScriptContent(v string) *TestFailoverRequest
	GetRecoveryPostScriptContent() *string
	SetRecoveryPostScriptType(v string) *TestFailoverRequest
	GetRecoveryPostScriptType() *string
	SetRecoveryReserveIp(v bool) *TestFailoverRequest
	GetRecoveryReserveIp() *bool
	SetRecoveryUseDhcp(v bool) *TestFailoverRequest
	GetRecoveryUseDhcp() *bool
	SetRecoveryUseEssd(v bool) *TestFailoverRequest
	GetRecoveryUseEssd() *bool
	SetRecoveryUseSsd(v bool) *TestFailoverRequest
	GetRecoveryUseSsd() *bool
	SetSecurityToken(v string) *TestFailoverRequest
	GetSecurityToken() *string
	SetServerId(v string) *TestFailoverRequest
	GetServerId() *string
}

type TestFailoverRequest struct {
	// Elastic IP Address ID bound to the drill instance
	//
	// example:
	//
	// eip-bp1nf283u9p060q4gim7m
	EipAddressId *string `json:"EipAddressId,omitempty" xml:"EipAddressId,omitempty"`
	// Number of CPU cores for the drill instance
	//
	// example:
	//
	// 2
	RecoveryCpu *int32 `json:"RecoveryCpu,omitempty" xml:"RecoveryCpu,omitempty"`
	// PL level of the ESSD disk. Supported PL levels are determined by the minimum cloud disk size.
	//
	// example:
	//
	// PL3
	RecoveryEssdPerformanceLevel *string `json:"RecoveryEssdPerformanceLevel,omitempty" xml:"RecoveryEssdPerformanceLevel,omitempty"`
	// Instance name for the drill
	//
	// example:
	//
	// test-failover-instance
	RecoveryInstanceName *string `json:"RecoveryInstanceName,omitempty" xml:"RecoveryInstanceName,omitempty"`
	// Instance type for the drill. If not specified, the system automatically finds an available instance type based on the specified number of CPU cores and memory size.
	//
	// example:
	//
	// ecs.c5.large
	RecoveryInstanceType *string `json:"RecoveryInstanceType,omitempty" xml:"RecoveryInstanceType,omitempty"`
	// IP address of the drill instance
	//
	// example:
	//
	// 10.10.10.10
	RecoveryIpAddress *string `json:"RecoveryIpAddress,omitempty" xml:"RecoveryIpAddress,omitempty"`
	// Memory size of the drill instance, in MB
	//
	// example:
	//
	// 4294967296
	RecoveryMemory *int64 `json:"RecoveryMemory,omitempty" xml:"RecoveryMemory,omitempty"`
	// VSwitch ID where the drill instance resides
	//
	// example:
	//
	// vsw-bp1g0s2u3b2kbn46kiy53
	RecoveryNetwork *string `json:"RecoveryNetwork,omitempty" xml:"RecoveryNetwork,omitempty"`
	// Recovery point ID used by the drill instance
	//
	// example:
	//
	// rp-0001cgurtbrvrkj2p2pp
	RecoveryPointId *string `json:"RecoveryPointId,omitempty" xml:"RecoveryPointId,omitempty"`
	// Recovery point time. If the recovery point ID is not specified, query available recovery points based on the recovery point time.
	//
	// example:
	//
	// 1646046000
	RecoveryPointTime *int64 `json:"RecoveryPointTime,omitempty" xml:"RecoveryPointTime,omitempty"`
	// Script to execute after the drill instance starts
	//
	// example:
	//
	// echo \"127.0.0.1 kubernetes.docker.internal\" >> /etc/hosts
	RecoveryPostScriptContent *string `json:"RecoveryPostScriptContent,omitempty" xml:"RecoveryPostScriptContent,omitempty"`
	// Script type to execute after the drill instance starts. Options: SHELL
	//
	// example:
	//
	// SHELL
	RecoveryPostScriptType *string `json:"RecoveryPostScriptType,omitempty" xml:"RecoveryPostScriptType,omitempty"`
	// Whether the drill instance retains the source machine\"s IP address (requires the VSwitch where the drill runs to include the corresponding CIDR block)
	//
	// example:
	//
	// false
	RecoveryReserveIp *bool `json:"RecoveryReserveIp,omitempty" xml:"RecoveryReserveIp,omitempty"`
	// Whether the drill instance uses DHCP to assign an IP address
	//
	// example:
	//
	// false
	RecoveryUseDhcp *bool `json:"RecoveryUseDhcp,omitempty" xml:"RecoveryUseDhcp,omitempty"`
	// Whether the drill instance uses ESSD cloud disks
	//
	// example:
	//
	// false
	RecoveryUseEssd *bool `json:"RecoveryUseEssd,omitempty" xml:"RecoveryUseEssd,omitempty"`
	// Whether the drill instance uses SSD cloud disks
	//
	// example:
	//
	// false
	RecoveryUseSsd *bool   `json:"RecoveryUseSsd,omitempty" xml:"RecoveryUseSsd,omitempty"`
	SecurityToken  *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// Protected server ID
	//
	// example:
	//
	// sr-000cvyfewfi7eudxml1a
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s TestFailoverRequest) String() string {
	return dara.Prettify(s)
}

func (s TestFailoverRequest) GoString() string {
	return s.String()
}

func (s *TestFailoverRequest) GetEipAddressId() *string {
	return s.EipAddressId
}

func (s *TestFailoverRequest) GetRecoveryCpu() *int32 {
	return s.RecoveryCpu
}

func (s *TestFailoverRequest) GetRecoveryEssdPerformanceLevel() *string {
	return s.RecoveryEssdPerformanceLevel
}

func (s *TestFailoverRequest) GetRecoveryInstanceName() *string {
	return s.RecoveryInstanceName
}

func (s *TestFailoverRequest) GetRecoveryInstanceType() *string {
	return s.RecoveryInstanceType
}

func (s *TestFailoverRequest) GetRecoveryIpAddress() *string {
	return s.RecoveryIpAddress
}

func (s *TestFailoverRequest) GetRecoveryMemory() *int64 {
	return s.RecoveryMemory
}

func (s *TestFailoverRequest) GetRecoveryNetwork() *string {
	return s.RecoveryNetwork
}

func (s *TestFailoverRequest) GetRecoveryPointId() *string {
	return s.RecoveryPointId
}

func (s *TestFailoverRequest) GetRecoveryPointTime() *int64 {
	return s.RecoveryPointTime
}

func (s *TestFailoverRequest) GetRecoveryPostScriptContent() *string {
	return s.RecoveryPostScriptContent
}

func (s *TestFailoverRequest) GetRecoveryPostScriptType() *string {
	return s.RecoveryPostScriptType
}

func (s *TestFailoverRequest) GetRecoveryReserveIp() *bool {
	return s.RecoveryReserveIp
}

func (s *TestFailoverRequest) GetRecoveryUseDhcp() *bool {
	return s.RecoveryUseDhcp
}

func (s *TestFailoverRequest) GetRecoveryUseEssd() *bool {
	return s.RecoveryUseEssd
}

func (s *TestFailoverRequest) GetRecoveryUseSsd() *bool {
	return s.RecoveryUseSsd
}

func (s *TestFailoverRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *TestFailoverRequest) GetServerId() *string {
	return s.ServerId
}

func (s *TestFailoverRequest) SetEipAddressId(v string) *TestFailoverRequest {
	s.EipAddressId = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryCpu(v int32) *TestFailoverRequest {
	s.RecoveryCpu = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryEssdPerformanceLevel(v string) *TestFailoverRequest {
	s.RecoveryEssdPerformanceLevel = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryInstanceName(v string) *TestFailoverRequest {
	s.RecoveryInstanceName = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryInstanceType(v string) *TestFailoverRequest {
	s.RecoveryInstanceType = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryIpAddress(v string) *TestFailoverRequest {
	s.RecoveryIpAddress = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryMemory(v int64) *TestFailoverRequest {
	s.RecoveryMemory = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryNetwork(v string) *TestFailoverRequest {
	s.RecoveryNetwork = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryPointId(v string) *TestFailoverRequest {
	s.RecoveryPointId = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryPointTime(v int64) *TestFailoverRequest {
	s.RecoveryPointTime = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryPostScriptContent(v string) *TestFailoverRequest {
	s.RecoveryPostScriptContent = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryPostScriptType(v string) *TestFailoverRequest {
	s.RecoveryPostScriptType = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryReserveIp(v bool) *TestFailoverRequest {
	s.RecoveryReserveIp = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryUseDhcp(v bool) *TestFailoverRequest {
	s.RecoveryUseDhcp = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryUseEssd(v bool) *TestFailoverRequest {
	s.RecoveryUseEssd = &v
	return s
}

func (s *TestFailoverRequest) SetRecoveryUseSsd(v bool) *TestFailoverRequest {
	s.RecoveryUseSsd = &v
	return s
}

func (s *TestFailoverRequest) SetSecurityToken(v string) *TestFailoverRequest {
	s.SecurityToken = &v
	return s
}

func (s *TestFailoverRequest) SetServerId(v string) *TestFailoverRequest {
	s.ServerId = &v
	return s
}

func (s *TestFailoverRequest) Validate() error {
	return dara.Validate(s)
}
