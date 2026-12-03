// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFailbackRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRecoveryCpu(v int32) *FailbackRequest
	GetRecoveryCpu() *int32
	SetRecoveryInfrastructureId(v string) *FailbackRequest
	GetRecoveryInfrastructureId() *string
	SetRecoveryInstanceName(v string) *FailbackRequest
	GetRecoveryInstanceName() *string
	SetRecoveryInstanceType(v string) *FailbackRequest
	GetRecoveryInstanceType() *string
	SetRecoveryIpAddress(v string) *FailbackRequest
	GetRecoveryIpAddress() *string
	SetRecoveryMemory(v int64) *FailbackRequest
	GetRecoveryMemory() *int64
	SetRecoveryNetwork(v string) *FailbackRequest
	GetRecoveryNetwork() *string
	SetRecoveryPointId(v string) *FailbackRequest
	GetRecoveryPointId() *string
	SetRecoveryPostScriptContent(v string) *FailbackRequest
	GetRecoveryPostScriptContent() *string
	SetRecoveryPostScriptType(v string) *FailbackRequest
	GetRecoveryPostScriptType() *string
	SetRecoveryReserveIp(v bool) *FailbackRequest
	GetRecoveryReserveIp() *bool
	SetRecoveryUseDhcp(v bool) *FailbackRequest
	GetRecoveryUseDhcp() *bool
	SetSecurityToken(v string) *FailbackRequest
	GetSecurityToken() *string
	SetServerId(v string) *FailbackRequest
	GetServerId() *string
}

type FailbackRequest struct {
	// Number of CPU cores for the disaster recovery instance
	//
	// example:
	//
	// 4
	RecoveryCpu *int32 `json:"RecoveryCpu,omitempty" xml:"RecoveryCpu,omitempty"`
	// Recovery site infrastructure ID
	//
	// example:
	//
	// is-0007rvzart0rz2byr2x0
	RecoveryInfrastructureId *string `json:"RecoveryInfrastructureId,omitempty" xml:"RecoveryInfrastructureId,omitempty"`
	// Instance name for disaster recovery
	//
	// example:
	//
	// HDR_Recovery-sr-0007rvzart0rz2bv9fzm
	RecoveryInstanceName *string `json:"RecoveryInstanceName,omitempty" xml:"RecoveryInstanceName,omitempty"`
	// Instance type for disaster recovery. If not specified, the system automatically selects an available instance type based on the number of CPU cores and memory size.
	//
	// example:
	//
	// ecs.c5.2xlarge
	RecoveryInstanceType *string `json:"RecoveryInstanceType,omitempty" xml:"RecoveryInstanceType,omitempty"`
	// Manually set the IP address for the failback instance
	//
	// example:
	//
	// 192.168.2.2
	RecoveryIpAddress *string `json:"RecoveryIpAddress,omitempty" xml:"RecoveryIpAddress,omitempty"`
	// Memory size for the disaster recovery instance, in MB
	//
	// example:
	//
	// 4294967296
	RecoveryMemory *int64 `json:"RecoveryMemory,omitempty" xml:"RecoveryMemory,omitempty"`
	// VSwitch ID of the failback instance
	//
	// example:
	//
	// vsw-bp1xmea0mkjtxqoubk7q8
	RecoveryNetwork *string `json:"RecoveryNetwork,omitempty" xml:"RecoveryNetwork,omitempty"`
	// Recovery point ID
	//
	// example:
	//
	// rp-0001625ljmig7ahibe0y
	RecoveryPointId *string `json:"RecoveryPointId,omitempty" xml:"RecoveryPointId,omitempty"`
	// Script content to run after the failback instance starts
	//
	// example:
	//
	// "echo \"127.0.0.1 kubernetes.docker.internal\" >> /etc/hosts"
	RecoveryPostScriptContent *string `json:"RecoveryPostScriptContent,omitempty" xml:"RecoveryPostScriptContent,omitempty"`
	// Script type to run after the failback instance starts
	//
	// example:
	//
	// SHELL
	RecoveryPostScriptType *string `json:"RecoveryPostScriptType,omitempty" xml:"RecoveryPostScriptType,omitempty"`
	// Retain the original IP address for the failback instance
	//
	// example:
	//
	// true
	RecoveryReserveIp *bool `json:"RecoveryReserveIp,omitempty" xml:"RecoveryReserveIp,omitempty"`
	// Use DHCP to assign an IP address to the failback instance
	//
	// example:
	//
	// false
	RecoveryUseDhcp *bool   `json:"RecoveryUseDhcp,omitempty" xml:"RecoveryUseDhcp,omitempty"`
	SecurityToken   *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// Protected server ID
	//
	// example:
	//
	// sr-000bzkmmlwghj95tnx15
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s FailbackRequest) String() string {
	return dara.Prettify(s)
}

func (s FailbackRequest) GoString() string {
	return s.String()
}

func (s *FailbackRequest) GetRecoveryCpu() *int32 {
	return s.RecoveryCpu
}

func (s *FailbackRequest) GetRecoveryInfrastructureId() *string {
	return s.RecoveryInfrastructureId
}

func (s *FailbackRequest) GetRecoveryInstanceName() *string {
	return s.RecoveryInstanceName
}

func (s *FailbackRequest) GetRecoveryInstanceType() *string {
	return s.RecoveryInstanceType
}

func (s *FailbackRequest) GetRecoveryIpAddress() *string {
	return s.RecoveryIpAddress
}

func (s *FailbackRequest) GetRecoveryMemory() *int64 {
	return s.RecoveryMemory
}

func (s *FailbackRequest) GetRecoveryNetwork() *string {
	return s.RecoveryNetwork
}

func (s *FailbackRequest) GetRecoveryPointId() *string {
	return s.RecoveryPointId
}

func (s *FailbackRequest) GetRecoveryPostScriptContent() *string {
	return s.RecoveryPostScriptContent
}

func (s *FailbackRequest) GetRecoveryPostScriptType() *string {
	return s.RecoveryPostScriptType
}

func (s *FailbackRequest) GetRecoveryReserveIp() *bool {
	return s.RecoveryReserveIp
}

func (s *FailbackRequest) GetRecoveryUseDhcp() *bool {
	return s.RecoveryUseDhcp
}

func (s *FailbackRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *FailbackRequest) GetServerId() *string {
	return s.ServerId
}

func (s *FailbackRequest) SetRecoveryCpu(v int32) *FailbackRequest {
	s.RecoveryCpu = &v
	return s
}

func (s *FailbackRequest) SetRecoveryInfrastructureId(v string) *FailbackRequest {
	s.RecoveryInfrastructureId = &v
	return s
}

func (s *FailbackRequest) SetRecoveryInstanceName(v string) *FailbackRequest {
	s.RecoveryInstanceName = &v
	return s
}

func (s *FailbackRequest) SetRecoveryInstanceType(v string) *FailbackRequest {
	s.RecoveryInstanceType = &v
	return s
}

func (s *FailbackRequest) SetRecoveryIpAddress(v string) *FailbackRequest {
	s.RecoveryIpAddress = &v
	return s
}

func (s *FailbackRequest) SetRecoveryMemory(v int64) *FailbackRequest {
	s.RecoveryMemory = &v
	return s
}

func (s *FailbackRequest) SetRecoveryNetwork(v string) *FailbackRequest {
	s.RecoveryNetwork = &v
	return s
}

func (s *FailbackRequest) SetRecoveryPointId(v string) *FailbackRequest {
	s.RecoveryPointId = &v
	return s
}

func (s *FailbackRequest) SetRecoveryPostScriptContent(v string) *FailbackRequest {
	s.RecoveryPostScriptContent = &v
	return s
}

func (s *FailbackRequest) SetRecoveryPostScriptType(v string) *FailbackRequest {
	s.RecoveryPostScriptType = &v
	return s
}

func (s *FailbackRequest) SetRecoveryReserveIp(v bool) *FailbackRequest {
	s.RecoveryReserveIp = &v
	return s
}

func (s *FailbackRequest) SetRecoveryUseDhcp(v bool) *FailbackRequest {
	s.RecoveryUseDhcp = &v
	return s
}

func (s *FailbackRequest) SetSecurityToken(v string) *FailbackRequest {
	s.SecurityToken = &v
	return s
}

func (s *FailbackRequest) SetServerId(v string) *FailbackRequest {
	s.ServerId = &v
	return s
}

func (s *FailbackRequest) Validate() error {
	return dara.Validate(s)
}
