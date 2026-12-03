// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeServerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgentPort(v int32) *DescribeServerResponseBody
	GetAgentPort() *int32
	SetAgentVersion(v string) *DescribeServerResponseBody
	GetAgentVersion() *string
	SetAlias(v string) *DescribeServerResponseBody
	GetAlias() *string
	SetCode(v string) *DescribeServerResponseBody
	GetCode() *string
	SetConnectionStatus(v string) *DescribeServerResponseBody
	GetConnectionStatus() *string
	SetConsistent(v bool) *DescribeServerResponseBody
	GetConsistent() *bool
	SetCpu(v int32) *DescribeServerResponseBody
	GetCpu() *int32
	SetCrashConsistentPointPolicy(v string) *DescribeServerResponseBody
	GetCrashConsistentPointPolicy() *string
	SetDisks(v string) *DescribeServerResponseBody
	GetDisks() *string
	SetErrno(v string) *DescribeServerResponseBody
	GetErrno() *string
	SetFullSyncCurrentSize(v int64) *DescribeServerResponseBody
	GetFullSyncCurrentSize() *int64
	SetFullSyncProgress(v int32) *DescribeServerResponseBody
	GetFullSyncProgress() *int32
	SetFullSyncStartTime(v int64) *DescribeServerResponseBody
	GetFullSyncStartTime() *int64
	SetFullSyncTotalSize(v int64) *DescribeServerResponseBody
	GetFullSyncTotalSize() *int64
	SetHostname(v string) *DescribeServerResponseBody
	GetHostname() *string
	SetIncrementalSyncStartTime(v int64) *DescribeServerResponseBody
	GetIncrementalSyncStartTime() *int64
	SetIpAddress(v string) *DescribeServerResponseBody
	GetIpAddress() *string
	SetLatestRecoveryPointTime(v string) *DescribeServerResponseBody
	GetLatestRecoveryPointTime() *string
	SetMemory(v int64) *DescribeServerResponseBody
	GetMemory() *int64
	SetMessage(v string) *DescribeServerResponseBody
	GetMessage() *string
	SetOperations(v string) *DescribeServerResponseBody
	GetOperations() *string
	SetOriginalInstanceId(v string) *DescribeServerResponseBody
	GetOriginalInstanceId() *string
	SetOsDetail(v string) *DescribeServerResponseBody
	GetOsDetail() *string
	SetOsType(v string) *DescribeServerResponseBody
	GetOsType() *string
	SetPrimarySiteId(v string) *DescribeServerResponseBody
	GetPrimarySiteId() *string
	SetRecoveredInstanceId(v string) *DescribeServerResponseBody
	GetRecoveredInstanceId() *string
	SetRecoveredIpAddress(v string) *DescribeServerResponseBody
	GetRecoveredIpAddress() *string
	SetRecoveryCpu(v int32) *DescribeServerResponseBody
	GetRecoveryCpu() *int32
	SetRecoveryEssdPerformanceLevel(v string) *DescribeServerResponseBody
	GetRecoveryEssdPerformanceLevel() *string
	SetRecoveryInstanceName(v string) *DescribeServerResponseBody
	GetRecoveryInstanceName() *string
	SetRecoveryInstanceType(v string) *DescribeServerResponseBody
	GetRecoveryInstanceType() *string
	SetRecoveryIpAddress(v string) *DescribeServerResponseBody
	GetRecoveryIpAddress() *string
	SetRecoveryMemory(v int64) *DescribeServerResponseBody
	GetRecoveryMemory() *int64
	SetRecoveryNetwork(v string) *DescribeServerResponseBody
	GetRecoveryNetwork() *string
	SetRecoveryPostScriptContent(v string) *DescribeServerResponseBody
	GetRecoveryPostScriptContent() *string
	SetRecoveryPostScriptType(v string) *DescribeServerResponseBody
	GetRecoveryPostScriptType() *string
	SetRecoveryReserveIp(v bool) *DescribeServerResponseBody
	GetRecoveryReserveIp() *bool
	SetRecoveryUseDhcp(v bool) *DescribeServerResponseBody
	GetRecoveryUseDhcp() *bool
	SetRecoveryUseEssd(v bool) *DescribeServerResponseBody
	GetRecoveryUseEssd() *bool
	SetRecoveryUseSsd(v bool) *DescribeServerResponseBody
	GetRecoveryUseSsd() *bool
	SetReplicationInfrastructureId(v string) *DescribeServerResponseBody
	GetReplicationInfrastructureId() *string
	SetReplicationInfrastructureType(v string) *DescribeServerResponseBody
	GetReplicationInfrastructureType() *string
	SetReplicationNetwork(v string) *DescribeServerResponseBody
	GetReplicationNetwork() *string
	SetReplicationUseDhcp(v bool) *DescribeServerResponseBody
	GetReplicationUseDhcp() *bool
	SetReplicationUseEssd(v bool) *DescribeServerResponseBody
	GetReplicationUseEssd() *bool
	SetReplicationUseOriginalInstance(v bool) *DescribeServerResponseBody
	GetReplicationUseOriginalInstance() *bool
	SetReplicationUseSsd(v bool) *DescribeServerResponseBody
	GetReplicationUseSsd() *bool
	SetRequestId(v string) *DescribeServerResponseBody
	GetRequestId() *string
	SetRpo(v int32) *DescribeServerResponseBody
	GetRpo() *int32
	SetSecondarySiteId(v string) *DescribeServerResponseBody
	GetSecondarySiteId() *string
	SetServerId(v string) *DescribeServerResponseBody
	GetServerId() *string
	SetSourceGatewayVersion(v string) *DescribeServerResponseBody
	GetSourceGatewayVersion() *string
	SetStatus(v string) *DescribeServerResponseBody
	GetStatus() *string
	SetSuccess(v bool) *DescribeServerResponseBody
	GetSuccess() *bool
	SetTargetGatewayVersion(v string) *DescribeServerResponseBody
	GetTargetGatewayVersion() *string
	SetTaskId(v string) *DescribeServerResponseBody
	GetTaskId() *string
	SetTestFailoverStatus(v string) *DescribeServerResponseBody
	GetTestFailoverStatus() *string
	SetTestRecoveredInstanceId(v string) *DescribeServerResponseBody
	GetTestRecoveredInstanceId() *string
	SetTestRecoveredInstanceName(v string) *DescribeServerResponseBody
	GetTestRecoveredInstanceName() *string
	SetTestRecoveredIpAddress(v string) *DescribeServerResponseBody
	GetTestRecoveredIpAddress() *string
}

type DescribeServerResponseBody struct {
	// The client agent port.
	//
	// example:
	//
	// 9080
	AgentPort *int32 `json:"AgentPort,omitempty" xml:"AgentPort,omitempty"`
	// The client version.
	//
	// example:
	//
	// 3.7.3
	AgentVersion *string `json:"AgentVersion,omitempty" xml:"AgentVersion,omitempty"`
	// The alias.
	//
	// example:
	//
	// bsdewmpci_rz
	Alias *string `json:"Alias,omitempty" xml:"Alias,omitempty"`
	// The status code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The connection status.
	//
	// example:
	//
	// connected
	ConnectionStatus *string `json:"ConnectionStatus,omitempty" xml:"ConnectionStatus,omitempty"`
	// Indicates whether the instance is in a consistent state.
	//
	// example:
	//
	// false
	Consistent *bool `json:"Consistent,omitempty" xml:"Consistent,omitempty"`
	// The number of CPU cores.
	//
	// example:
	//
	// 4
	Cpu *int32 `json:"Cpu,omitempty" xml:"Cpu,omitempty"`
	// The recovery point policy.
	CrashConsistentPointPolicy *string `json:"CrashConsistentPointPolicy,omitempty" xml:"CrashConsistentPointPolicy,omitempty"`
	// The disk list.
	//
	// example:
	//
	// [{\"id\":\"0\",\"boot\":true,\"size\":500363689984}]
	Disks *string `json:"Disks,omitempty" xml:"Disks,omitempty"`
	// The error cause.
	//
	// example:
	//
	// cdr.console.plugin.failed_to_connect
	Errno *string `json:"Errno,omitempty" xml:"Errno,omitempty"`
	// The completed size of full replication, in bytes.
	//
	// example:
	//
	// 3285276688384
	FullSyncCurrentSize *int64 `json:"FullSyncCurrentSize,omitempty" xml:"FullSyncCurrentSize,omitempty"`
	// The progress percentage of full replication.
	//
	// example:
	//
	// 17
	FullSyncProgress *int32 `json:"FullSyncProgress,omitempty" xml:"FullSyncProgress,omitempty"`
	// The start time of full replication.
	//
	// example:
	//
	// 0
	FullSyncStartTime *int64 `json:"FullSyncStartTime,omitempty" xml:"FullSyncStartTime,omitempty"`
	// The total size of full replication, in bytes.
	//
	// example:
	//
	// 365072220160
	FullSyncTotalSize *int64 `json:"FullSyncTotalSize,omitempty" xml:"FullSyncTotalSize,omitempty"`
	// The hostname.
	//
	// example:
	//
	// iZ2ze0jazgwtuxettbk1ywZ
	Hostname *string `json:"Hostname,omitempty" xml:"Hostname,omitempty"`
	// The start time of incremental replication.
	//
	// example:
	//
	// 0
	IncrementalSyncStartTime *int64 `json:"IncrementalSyncStartTime,omitempty" xml:"IncrementalSyncStartTime,omitempty"`
	// The IP address of the protected server.
	//
	// example:
	//
	// 30.42.105.6
	IpAddress *string `json:"IpAddress,omitempty" xml:"IpAddress,omitempty"`
	// The time when the latest recovery point was created.
	//
	// example:
	//
	// 1661419052
	LatestRecoveryPointTime *string `json:"LatestRecoveryPointTime,omitempty" xml:"LatestRecoveryPointTime,omitempty"`
	// The memory size.
	//
	// example:
	//
	// 8589934591
	Memory *int64 `json:"Memory,omitempty" xml:"Memory,omitempty"`
	// The returned message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The supported operations.
	//
	// example:
	//
	// "{\"Resynchronize\":true,\"TestFailover\":true,\"TestCleanup\":true,\"ChangeRecoveryPoint\":true,\"UnregisterServer\":true,\"ReversedEnableReplication\":true,\"ReversedDisableReplication\":true,\"DisableReplication\":true,\"CommitFailover\":true,\"RestartServer\":true,\"UpgradeServer\":true,\"ForcedFailover\":true,\"RepairReplication\":true,\"EnableReplication\":true,\"TriggerReversedRegister\":true,\"SetupAgent\":true,\"TriggerRegister\":true,\"CollectSupportBundle\":true,\"Failback\":true}"
	Operations *string `json:"Operations,omitempty" xml:"Operations,omitempty"`
	// The source instance ID.
	//
	// example:
	//
	// i-bp19axn91irnsi9204xg
	OriginalInstanceId *string `json:"OriginalInstanceId,omitempty" xml:"OriginalInstanceId,omitempty"`
	// The operating system details.
	//
	// example:
	//
	// CentOS;7.9.2009
	OsDetail *string `json:"OsDetail,omitempty" xml:"OsDetail,omitempty"`
	// The operating system type.
	//
	// example:
	//
	// linux
	OsType *string `json:"OsType,omitempty" xml:"OsType,omitempty"`
	// The ID of the primary site.
	//
	// example:
	//
	// si-0001jntih0phb0i2w1ya
	PrimarySiteId *string `json:"PrimarySiteId,omitempty" xml:"PrimarySiteId,omitempty"`
	// The ID of the failover instance.
	//
	// example:
	//
	// i-bp19axn91irnsi9204xg
	RecoveredInstanceId *string `json:"RecoveredInstanceId,omitempty" xml:"RecoveredInstanceId,omitempty"`
	// The IP address of the failover instance.
	//
	// example:
	//
	// 192.168.2.2
	RecoveredIpAddress *string `json:"RecoveredIpAddress,omitempty" xml:"RecoveredIpAddress,omitempty"`
	// The number of CPU cores of the failover instance.
	//
	// example:
	//
	// 4
	RecoveryCpu *int32 `json:"RecoveryCpu,omitempty" xml:"RecoveryCpu,omitempty"`
	// The performance level of the ESSD used by the drill or failover instance.
	//
	// example:
	//
	// PL1
	RecoveryEssdPerformanceLevel *string `json:"RecoveryEssdPerformanceLevel,omitempty" xml:"RecoveryEssdPerformanceLevel,omitempty"`
	// The name of the instance used for failover.
	//
	// example:
	//
	// HDR_Recovery-sr-000bzkmmlwghq3soqry2
	RecoveryInstanceName *string `json:"RecoveryInstanceName,omitempty" xml:"RecoveryInstanceName,omitempty"`
	// The instance type used for failover.
	//
	// example:
	//
	// ecs.c5.2xlarge
	RecoveryInstanceType *string `json:"RecoveryInstanceType,omitempty" xml:"RecoveryInstanceType,omitempty"`
	// The manually configured IP address of the failover instance.
	//
	// example:
	//
	// 192.168.2.2
	RecoveryIpAddress *string `json:"RecoveryIpAddress,omitempty" xml:"RecoveryIpAddress,omitempty"`
	// The memory size of the instance used for failover.
	//
	// example:
	//
	// 4294967296
	RecoveryMemory *int64 `json:"RecoveryMemory,omitempty" xml:"RecoveryMemory,omitempty"`
	// The vSwitch ID of the failover instance.
	//
	// example:
	//
	// vsw-uf61v3bg6r790ir22jqv4
	RecoveryNetwork *string `json:"RecoveryNetwork,omitempty" xml:"RecoveryNetwork,omitempty"`
	// The content of the script executed after the failover instance is started.
	//
	// example:
	//
	// echo \"127.0.0.1 kubernetes.docker.internal\" >> /etc/hosts
	RecoveryPostScriptContent *string `json:"RecoveryPostScriptContent,omitempty" xml:"RecoveryPostScriptContent,omitempty"`
	// The type of the script executed after the drill instance is started. Valid value: SHELL.
	//
	// example:
	//
	// SHELL
	RecoveryPostScriptType *string `json:"RecoveryPostScriptType,omitempty" xml:"RecoveryPostScriptType,omitempty"`
	// Specifies whether the drill instance retains the IP address of the source server. The vSwitch where the drill is performed must contain the corresponding CIDR block.
	//
	// example:
	//
	// false
	RecoveryReserveIp *bool `json:"RecoveryReserveIp,omitempty" xml:"RecoveryReserveIp,omitempty"`
	// Specifies whether DHCP is used to automatically assign an IP address during recovery.
	//
	// example:
	//
	// false
	RecoveryUseDhcp *bool `json:"RecoveryUseDhcp,omitempty" xml:"RecoveryUseDhcp,omitempty"`
	// Specifies whether ESSDs are used as the cloud disk type for the failover instance.
	//
	// example:
	//
	// false
	RecoveryUseEssd *bool `json:"RecoveryUseEssd,omitempty" xml:"RecoveryUseEssd,omitempty"`
	// Specifies whether standard SSDs are used as the cloud disk type for the failover instance.
	//
	// example:
	//
	// false
	RecoveryUseSsd *bool `json:"RecoveryUseSsd,omitempty" xml:"RecoveryUseSsd,omitempty"`
	// The infrastructure ID of the destination site.
	//
	// example:
	//
	// is-000bzkmmlwgibbduuoff
	ReplicationInfrastructureId *string `json:"ReplicationInfrastructureId,omitempty" xml:"ReplicationInfrastructureId,omitempty"`
	// The infrastructure type used for replication.
	//
	// example:
	//
	// aliyun
	ReplicationInfrastructureType *string `json:"ReplicationInfrastructureType,omitempty" xml:"ReplicationInfrastructureType,omitempty"`
	// The vSwitch ID of the replication network.
	//
	// example:
	//
	// vsw-bp1g0s2u3b2kbn46kiy53
	ReplicationNetwork *string `json:"ReplicationNetwork,omitempty" xml:"ReplicationNetwork,omitempty"`
	// Specifies whether DHCP is used for replication.
	//
	// example:
	//
	// false
	ReplicationUseDhcp *bool `json:"ReplicationUseDhcp,omitempty" xml:"ReplicationUseDhcp,omitempty"`
	// Specifies whether ESSDs are used for the shadow instance.
	//
	// example:
	//
	// false
	ReplicationUseEssd *bool `json:"ReplicationUseEssd,omitempty" xml:"ReplicationUseEssd,omitempty"`
	// Specifies whether the source server is used for reverse replication.
	//
	// example:
	//
	// false
	ReplicationUseOriginalInstance *bool `json:"ReplicationUseOriginalInstance,omitempty" xml:"ReplicationUseOriginalInstance,omitempty"`
	// Specifies whether standard SSDs are used for the shadow instance.
	//
	// example:
	//
	// false
	ReplicationUseSsd *bool `json:"ReplicationUseSsd,omitempty" xml:"ReplicationUseSsd,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// BBCC4082-98DF-5804-96C6-0E74C37C5867
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The recovery point objective, in seconds.
	//
	// example:
	//
	// 45
	Rpo *int32 `json:"Rpo,omitempty" xml:"Rpo,omitempty"`
	// The ID of the secondary site.
	//
	// example:
	//
	// si-000imvpcegvbh6i5kd2u
	SecondarySiteId *string `json:"SecondarySiteId,omitempty" xml:"SecondarySiteId,omitempty"`
	// The ID of the protected server.
	//
	// example:
	//
	// sr-0005qxusucbiip0g6t93
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	// The gateway version of the primary site.
	//
	// example:
	//
	// 3.7.3
	SourceGatewayVersion *string `json:"SourceGatewayVersion,omitempty" xml:"SourceGatewayVersion,omitempty"`
	// The instance status.
	//
	// example:
	//
	// replicating
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The gateway version of the destination.
	//
	// example:
	//
	// i-bp13zgzv13am2n2z92lb
	TargetGatewayVersion *string `json:"TargetGatewayVersion,omitempty" xml:"TargetGatewayVersion,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-0004ka624vrza82g46ne
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The status of disaster recovery drills.
	//
	// example:
	//
	// testFailovered
	TestFailoverStatus *string `json:"TestFailoverStatus,omitempty" xml:"TestFailoverStatus,omitempty"`
	// The ID of the instance used for disaster recovery drills.
	//
	// example:
	//
	// i-bp13zgzv13am2n2z92lb
	TestRecoveredInstanceId *string `json:"TestRecoveredInstanceId,omitempty" xml:"TestRecoveredInstanceId,omitempty"`
	// The name of the instance used for disaster recovery drills.
	//
	// example:
	//
	// HDR_Recovery-sr-000c2rz7q8tak59pt6sw
	TestRecoveredInstanceName *string `json:"TestRecoveredInstanceName,omitempty" xml:"TestRecoveredInstanceName,omitempty"`
	// The IP address of the instance used for disaster recovery drills.
	//
	// example:
	//
	// 192.168.2.2
	TestRecoveredIpAddress *string `json:"TestRecoveredIpAddress,omitempty" xml:"TestRecoveredIpAddress,omitempty"`
}

func (s DescribeServerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeServerResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeServerResponseBody) GetAgentPort() *int32 {
	return s.AgentPort
}

func (s *DescribeServerResponseBody) GetAgentVersion() *string {
	return s.AgentVersion
}

func (s *DescribeServerResponseBody) GetAlias() *string {
	return s.Alias
}

func (s *DescribeServerResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeServerResponseBody) GetConnectionStatus() *string {
	return s.ConnectionStatus
}

func (s *DescribeServerResponseBody) GetConsistent() *bool {
	return s.Consistent
}

func (s *DescribeServerResponseBody) GetCpu() *int32 {
	return s.Cpu
}

func (s *DescribeServerResponseBody) GetCrashConsistentPointPolicy() *string {
	return s.CrashConsistentPointPolicy
}

func (s *DescribeServerResponseBody) GetDisks() *string {
	return s.Disks
}

func (s *DescribeServerResponseBody) GetErrno() *string {
	return s.Errno
}

func (s *DescribeServerResponseBody) GetFullSyncCurrentSize() *int64 {
	return s.FullSyncCurrentSize
}

func (s *DescribeServerResponseBody) GetFullSyncProgress() *int32 {
	return s.FullSyncProgress
}

func (s *DescribeServerResponseBody) GetFullSyncStartTime() *int64 {
	return s.FullSyncStartTime
}

func (s *DescribeServerResponseBody) GetFullSyncTotalSize() *int64 {
	return s.FullSyncTotalSize
}

func (s *DescribeServerResponseBody) GetHostname() *string {
	return s.Hostname
}

func (s *DescribeServerResponseBody) GetIncrementalSyncStartTime() *int64 {
	return s.IncrementalSyncStartTime
}

func (s *DescribeServerResponseBody) GetIpAddress() *string {
	return s.IpAddress
}

func (s *DescribeServerResponseBody) GetLatestRecoveryPointTime() *string {
	return s.LatestRecoveryPointTime
}

func (s *DescribeServerResponseBody) GetMemory() *int64 {
	return s.Memory
}

func (s *DescribeServerResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeServerResponseBody) GetOperations() *string {
	return s.Operations
}

func (s *DescribeServerResponseBody) GetOriginalInstanceId() *string {
	return s.OriginalInstanceId
}

func (s *DescribeServerResponseBody) GetOsDetail() *string {
	return s.OsDetail
}

func (s *DescribeServerResponseBody) GetOsType() *string {
	return s.OsType
}

func (s *DescribeServerResponseBody) GetPrimarySiteId() *string {
	return s.PrimarySiteId
}

func (s *DescribeServerResponseBody) GetRecoveredInstanceId() *string {
	return s.RecoveredInstanceId
}

func (s *DescribeServerResponseBody) GetRecoveredIpAddress() *string {
	return s.RecoveredIpAddress
}

func (s *DescribeServerResponseBody) GetRecoveryCpu() *int32 {
	return s.RecoveryCpu
}

func (s *DescribeServerResponseBody) GetRecoveryEssdPerformanceLevel() *string {
	return s.RecoveryEssdPerformanceLevel
}

func (s *DescribeServerResponseBody) GetRecoveryInstanceName() *string {
	return s.RecoveryInstanceName
}

func (s *DescribeServerResponseBody) GetRecoveryInstanceType() *string {
	return s.RecoveryInstanceType
}

func (s *DescribeServerResponseBody) GetRecoveryIpAddress() *string {
	return s.RecoveryIpAddress
}

func (s *DescribeServerResponseBody) GetRecoveryMemory() *int64 {
	return s.RecoveryMemory
}

func (s *DescribeServerResponseBody) GetRecoveryNetwork() *string {
	return s.RecoveryNetwork
}

func (s *DescribeServerResponseBody) GetRecoveryPostScriptContent() *string {
	return s.RecoveryPostScriptContent
}

func (s *DescribeServerResponseBody) GetRecoveryPostScriptType() *string {
	return s.RecoveryPostScriptType
}

func (s *DescribeServerResponseBody) GetRecoveryReserveIp() *bool {
	return s.RecoveryReserveIp
}

func (s *DescribeServerResponseBody) GetRecoveryUseDhcp() *bool {
	return s.RecoveryUseDhcp
}

func (s *DescribeServerResponseBody) GetRecoveryUseEssd() *bool {
	return s.RecoveryUseEssd
}

func (s *DescribeServerResponseBody) GetRecoveryUseSsd() *bool {
	return s.RecoveryUseSsd
}

func (s *DescribeServerResponseBody) GetReplicationInfrastructureId() *string {
	return s.ReplicationInfrastructureId
}

func (s *DescribeServerResponseBody) GetReplicationInfrastructureType() *string {
	return s.ReplicationInfrastructureType
}

func (s *DescribeServerResponseBody) GetReplicationNetwork() *string {
	return s.ReplicationNetwork
}

func (s *DescribeServerResponseBody) GetReplicationUseDhcp() *bool {
	return s.ReplicationUseDhcp
}

func (s *DescribeServerResponseBody) GetReplicationUseEssd() *bool {
	return s.ReplicationUseEssd
}

func (s *DescribeServerResponseBody) GetReplicationUseOriginalInstance() *bool {
	return s.ReplicationUseOriginalInstance
}

func (s *DescribeServerResponseBody) GetReplicationUseSsd() *bool {
	return s.ReplicationUseSsd
}

func (s *DescribeServerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeServerResponseBody) GetRpo() *int32 {
	return s.Rpo
}

func (s *DescribeServerResponseBody) GetSecondarySiteId() *string {
	return s.SecondarySiteId
}

func (s *DescribeServerResponseBody) GetServerId() *string {
	return s.ServerId
}

func (s *DescribeServerResponseBody) GetSourceGatewayVersion() *string {
	return s.SourceGatewayVersion
}

func (s *DescribeServerResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DescribeServerResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeServerResponseBody) GetTargetGatewayVersion() *string {
	return s.TargetGatewayVersion
}

func (s *DescribeServerResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeServerResponseBody) GetTestFailoverStatus() *string {
	return s.TestFailoverStatus
}

func (s *DescribeServerResponseBody) GetTestRecoveredInstanceId() *string {
	return s.TestRecoveredInstanceId
}

func (s *DescribeServerResponseBody) GetTestRecoveredInstanceName() *string {
	return s.TestRecoveredInstanceName
}

func (s *DescribeServerResponseBody) GetTestRecoveredIpAddress() *string {
	return s.TestRecoveredIpAddress
}

func (s *DescribeServerResponseBody) SetAgentPort(v int32) *DescribeServerResponseBody {
	s.AgentPort = &v
	return s
}

func (s *DescribeServerResponseBody) SetAgentVersion(v string) *DescribeServerResponseBody {
	s.AgentVersion = &v
	return s
}

func (s *DescribeServerResponseBody) SetAlias(v string) *DescribeServerResponseBody {
	s.Alias = &v
	return s
}

func (s *DescribeServerResponseBody) SetCode(v string) *DescribeServerResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeServerResponseBody) SetConnectionStatus(v string) *DescribeServerResponseBody {
	s.ConnectionStatus = &v
	return s
}

func (s *DescribeServerResponseBody) SetConsistent(v bool) *DescribeServerResponseBody {
	s.Consistent = &v
	return s
}

func (s *DescribeServerResponseBody) SetCpu(v int32) *DescribeServerResponseBody {
	s.Cpu = &v
	return s
}

func (s *DescribeServerResponseBody) SetCrashConsistentPointPolicy(v string) *DescribeServerResponseBody {
	s.CrashConsistentPointPolicy = &v
	return s
}

func (s *DescribeServerResponseBody) SetDisks(v string) *DescribeServerResponseBody {
	s.Disks = &v
	return s
}

func (s *DescribeServerResponseBody) SetErrno(v string) *DescribeServerResponseBody {
	s.Errno = &v
	return s
}

func (s *DescribeServerResponseBody) SetFullSyncCurrentSize(v int64) *DescribeServerResponseBody {
	s.FullSyncCurrentSize = &v
	return s
}

func (s *DescribeServerResponseBody) SetFullSyncProgress(v int32) *DescribeServerResponseBody {
	s.FullSyncProgress = &v
	return s
}

func (s *DescribeServerResponseBody) SetFullSyncStartTime(v int64) *DescribeServerResponseBody {
	s.FullSyncStartTime = &v
	return s
}

func (s *DescribeServerResponseBody) SetFullSyncTotalSize(v int64) *DescribeServerResponseBody {
	s.FullSyncTotalSize = &v
	return s
}

func (s *DescribeServerResponseBody) SetHostname(v string) *DescribeServerResponseBody {
	s.Hostname = &v
	return s
}

func (s *DescribeServerResponseBody) SetIncrementalSyncStartTime(v int64) *DescribeServerResponseBody {
	s.IncrementalSyncStartTime = &v
	return s
}

func (s *DescribeServerResponseBody) SetIpAddress(v string) *DescribeServerResponseBody {
	s.IpAddress = &v
	return s
}

func (s *DescribeServerResponseBody) SetLatestRecoveryPointTime(v string) *DescribeServerResponseBody {
	s.LatestRecoveryPointTime = &v
	return s
}

func (s *DescribeServerResponseBody) SetMemory(v int64) *DescribeServerResponseBody {
	s.Memory = &v
	return s
}

func (s *DescribeServerResponseBody) SetMessage(v string) *DescribeServerResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeServerResponseBody) SetOperations(v string) *DescribeServerResponseBody {
	s.Operations = &v
	return s
}

func (s *DescribeServerResponseBody) SetOriginalInstanceId(v string) *DescribeServerResponseBody {
	s.OriginalInstanceId = &v
	return s
}

func (s *DescribeServerResponseBody) SetOsDetail(v string) *DescribeServerResponseBody {
	s.OsDetail = &v
	return s
}

func (s *DescribeServerResponseBody) SetOsType(v string) *DescribeServerResponseBody {
	s.OsType = &v
	return s
}

func (s *DescribeServerResponseBody) SetPrimarySiteId(v string) *DescribeServerResponseBody {
	s.PrimarySiteId = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveredInstanceId(v string) *DescribeServerResponseBody {
	s.RecoveredInstanceId = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveredIpAddress(v string) *DescribeServerResponseBody {
	s.RecoveredIpAddress = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveryCpu(v int32) *DescribeServerResponseBody {
	s.RecoveryCpu = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveryEssdPerformanceLevel(v string) *DescribeServerResponseBody {
	s.RecoveryEssdPerformanceLevel = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveryInstanceName(v string) *DescribeServerResponseBody {
	s.RecoveryInstanceName = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveryInstanceType(v string) *DescribeServerResponseBody {
	s.RecoveryInstanceType = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveryIpAddress(v string) *DescribeServerResponseBody {
	s.RecoveryIpAddress = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveryMemory(v int64) *DescribeServerResponseBody {
	s.RecoveryMemory = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveryNetwork(v string) *DescribeServerResponseBody {
	s.RecoveryNetwork = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveryPostScriptContent(v string) *DescribeServerResponseBody {
	s.RecoveryPostScriptContent = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveryPostScriptType(v string) *DescribeServerResponseBody {
	s.RecoveryPostScriptType = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveryReserveIp(v bool) *DescribeServerResponseBody {
	s.RecoveryReserveIp = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveryUseDhcp(v bool) *DescribeServerResponseBody {
	s.RecoveryUseDhcp = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveryUseEssd(v bool) *DescribeServerResponseBody {
	s.RecoveryUseEssd = &v
	return s
}

func (s *DescribeServerResponseBody) SetRecoveryUseSsd(v bool) *DescribeServerResponseBody {
	s.RecoveryUseSsd = &v
	return s
}

func (s *DescribeServerResponseBody) SetReplicationInfrastructureId(v string) *DescribeServerResponseBody {
	s.ReplicationInfrastructureId = &v
	return s
}

func (s *DescribeServerResponseBody) SetReplicationInfrastructureType(v string) *DescribeServerResponseBody {
	s.ReplicationInfrastructureType = &v
	return s
}

func (s *DescribeServerResponseBody) SetReplicationNetwork(v string) *DescribeServerResponseBody {
	s.ReplicationNetwork = &v
	return s
}

func (s *DescribeServerResponseBody) SetReplicationUseDhcp(v bool) *DescribeServerResponseBody {
	s.ReplicationUseDhcp = &v
	return s
}

func (s *DescribeServerResponseBody) SetReplicationUseEssd(v bool) *DescribeServerResponseBody {
	s.ReplicationUseEssd = &v
	return s
}

func (s *DescribeServerResponseBody) SetReplicationUseOriginalInstance(v bool) *DescribeServerResponseBody {
	s.ReplicationUseOriginalInstance = &v
	return s
}

func (s *DescribeServerResponseBody) SetReplicationUseSsd(v bool) *DescribeServerResponseBody {
	s.ReplicationUseSsd = &v
	return s
}

func (s *DescribeServerResponseBody) SetRequestId(v string) *DescribeServerResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeServerResponseBody) SetRpo(v int32) *DescribeServerResponseBody {
	s.Rpo = &v
	return s
}

func (s *DescribeServerResponseBody) SetSecondarySiteId(v string) *DescribeServerResponseBody {
	s.SecondarySiteId = &v
	return s
}

func (s *DescribeServerResponseBody) SetServerId(v string) *DescribeServerResponseBody {
	s.ServerId = &v
	return s
}

func (s *DescribeServerResponseBody) SetSourceGatewayVersion(v string) *DescribeServerResponseBody {
	s.SourceGatewayVersion = &v
	return s
}

func (s *DescribeServerResponseBody) SetStatus(v string) *DescribeServerResponseBody {
	s.Status = &v
	return s
}

func (s *DescribeServerResponseBody) SetSuccess(v bool) *DescribeServerResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeServerResponseBody) SetTargetGatewayVersion(v string) *DescribeServerResponseBody {
	s.TargetGatewayVersion = &v
	return s
}

func (s *DescribeServerResponseBody) SetTaskId(v string) *DescribeServerResponseBody {
	s.TaskId = &v
	return s
}

func (s *DescribeServerResponseBody) SetTestFailoverStatus(v string) *DescribeServerResponseBody {
	s.TestFailoverStatus = &v
	return s
}

func (s *DescribeServerResponseBody) SetTestRecoveredInstanceId(v string) *DescribeServerResponseBody {
	s.TestRecoveredInstanceId = &v
	return s
}

func (s *DescribeServerResponseBody) SetTestRecoveredInstanceName(v string) *DescribeServerResponseBody {
	s.TestRecoveredInstanceName = &v
	return s
}

func (s *DescribeServerResponseBody) SetTestRecoveredIpAddress(v string) *DescribeServerResponseBody {
	s.TestRecoveredIpAddress = &v
	return s
}

func (s *DescribeServerResponseBody) Validate() error {
	return dara.Validate(s)
}
