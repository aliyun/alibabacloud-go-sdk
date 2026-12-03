// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeServersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeServersResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeServersResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeServersResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeServersResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeServersResponseBody
	GetRequestId() *string
	SetServers(v *DescribeServersResponseBodyServers) *DescribeServersResponseBody
	GetServers() *DescribeServersResponseBodyServers
	SetSuccess(v bool) *DescribeServersResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DescribeServersResponseBody
	GetTotalCount() *int32
}

type DescribeServersResponseBody struct {
	// The status code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number.
	//
	// example:
	//
	// 2
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page in a paging query.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// D2B255D3-9736-5169-B488-C735A8BBCD79
	RequestId *string                             `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Servers   *DescribeServersResponseBodyServers `json:"Servers,omitempty" xml:"Servers,omitempty" type:"Struct"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 10
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeServersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeServersResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeServersResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeServersResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeServersResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeServersResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeServersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeServersResponseBody) GetServers() *DescribeServersResponseBodyServers {
	return s.Servers
}

func (s *DescribeServersResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeServersResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeServersResponseBody) SetCode(v string) *DescribeServersResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeServersResponseBody) SetMessage(v string) *DescribeServersResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeServersResponseBody) SetPageNumber(v int32) *DescribeServersResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeServersResponseBody) SetPageSize(v int32) *DescribeServersResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeServersResponseBody) SetRequestId(v string) *DescribeServersResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeServersResponseBody) SetServers(v *DescribeServersResponseBodyServers) *DescribeServersResponseBody {
	s.Servers = v
	return s
}

func (s *DescribeServersResponseBody) SetSuccess(v bool) *DescribeServersResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeServersResponseBody) SetTotalCount(v int32) *DescribeServersResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeServersResponseBody) Validate() error {
	if s.Servers != nil {
		if err := s.Servers.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeServersResponseBodyServers struct {
	Server []*DescribeServersResponseBodyServersServer `json:"server,omitempty" xml:"server,omitempty" type:"Repeated"`
}

func (s DescribeServersResponseBodyServers) String() string {
	return dara.Prettify(s)
}

func (s DescribeServersResponseBodyServers) GoString() string {
	return s.String()
}

func (s *DescribeServersResponseBodyServers) GetServer() []*DescribeServersResponseBodyServersServer {
	return s.Server
}

func (s *DescribeServersResponseBodyServers) SetServer(v []*DescribeServersResponseBodyServersServer) *DescribeServersResponseBodyServers {
	s.Server = v
	return s
}

func (s *DescribeServersResponseBodyServers) Validate() error {
	if s.Server != nil {
		for _, item := range s.Server {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeServersResponseBodyServersServer struct {
	AgentPort                      *int32  `json:"AgentPort,omitempty" xml:"AgentPort,omitempty"`
	AgentVersion                   *string `json:"AgentVersion,omitempty" xml:"AgentVersion,omitempty"`
	Alias                          *string `json:"Alias,omitempty" xml:"Alias,omitempty"`
	ConnectionStatus               *string `json:"ConnectionStatus,omitempty" xml:"ConnectionStatus,omitempty"`
	Consistent                     *bool   `json:"Consistent,omitempty" xml:"Consistent,omitempty"`
	Cpu                            *int32  `json:"Cpu,omitempty" xml:"Cpu,omitempty"`
	CrashConsistentPointPolicy     *string `json:"CrashConsistentPointPolicy,omitempty" xml:"CrashConsistentPointPolicy,omitempty"`
	Disks                          *string `json:"Disks,omitempty" xml:"Disks,omitempty"`
	Errno                          *string `json:"Errno,omitempty" xml:"Errno,omitempty"`
	FullSyncCurrentSize            *int64  `json:"FullSyncCurrentSize,omitempty" xml:"FullSyncCurrentSize,omitempty"`
	FullSyncProgress               *int32  `json:"FullSyncProgress,omitempty" xml:"FullSyncProgress,omitempty"`
	FullSyncStartTime              *int64  `json:"FullSyncStartTime,omitempty" xml:"FullSyncStartTime,omitempty"`
	FullSyncTotalSize              *int64  `json:"FullSyncTotalSize,omitempty" xml:"FullSyncTotalSize,omitempty"`
	Hostname                       *string `json:"Hostname,omitempty" xml:"Hostname,omitempty"`
	IncrementalSyncStartTime       *int64  `json:"IncrementalSyncStartTime,omitempty" xml:"IncrementalSyncStartTime,omitempty"`
	InstanceId                     *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	IpAddress                      *string `json:"IpAddress,omitempty" xml:"IpAddress,omitempty"`
	LatestRecoveryPointTime        *int64  `json:"LatestRecoveryPointTime,omitempty" xml:"LatestRecoveryPointTime,omitempty"`
	Memory                         *int64  `json:"Memory,omitempty" xml:"Memory,omitempty"`
	Operations                     *string `json:"Operations,omitempty" xml:"Operations,omitempty"`
	OriginalInstanceId             *string `json:"OriginalInstanceId,omitempty" xml:"OriginalInstanceId,omitempty"`
	OsDetail                       *string `json:"OsDetail,omitempty" xml:"OsDetail,omitempty"`
	OsType                         *string `json:"OsType,omitempty" xml:"OsType,omitempty"`
	PrimarySiteId                  *string `json:"PrimarySiteId,omitempty" xml:"PrimarySiteId,omitempty"`
	RecoveredInstanceId            *string `json:"RecoveredInstanceId,omitempty" xml:"RecoveredInstanceId,omitempty"`
	RecoveredInstanceName          *string `json:"RecoveredInstanceName,omitempty" xml:"RecoveredInstanceName,omitempty"`
	RecoveredIpAddress             *string `json:"RecoveredIpAddress,omitempty" xml:"RecoveredIpAddress,omitempty"`
	RecoveryCpu                    *int32  `json:"RecoveryCpu,omitempty" xml:"RecoveryCpu,omitempty"`
	RecoveryEssdPerformanceLevel   *string `json:"RecoveryEssdPerformanceLevel,omitempty" xml:"RecoveryEssdPerformanceLevel,omitempty"`
	RecoveryInstanceName           *string `json:"RecoveryInstanceName,omitempty" xml:"RecoveryInstanceName,omitempty"`
	RecoveryInstanceType           *string `json:"RecoveryInstanceType,omitempty" xml:"RecoveryInstanceType,omitempty"`
	RecoveryIpAddress              *string `json:"RecoveryIpAddress,omitempty" xml:"RecoveryIpAddress,omitempty"`
	RecoveryMemory                 *int64  `json:"RecoveryMemory,omitempty" xml:"RecoveryMemory,omitempty"`
	RecoveryNetwork                *string `json:"RecoveryNetwork,omitempty" xml:"RecoveryNetwork,omitempty"`
	RecoveryPostScriptContent      *string `json:"RecoveryPostScriptContent,omitempty" xml:"RecoveryPostScriptContent,omitempty"`
	RecoveryPostScriptType         *string `json:"RecoveryPostScriptType,omitempty" xml:"RecoveryPostScriptType,omitempty"`
	RecoveryReserveIp              *bool   `json:"RecoveryReserveIp,omitempty" xml:"RecoveryReserveIp,omitempty"`
	RecoveryUseDhcp                *bool   `json:"RecoveryUseDhcp,omitempty" xml:"RecoveryUseDhcp,omitempty"`
	RecoveryUseEssd                *bool   `json:"RecoveryUseEssd,omitempty" xml:"RecoveryUseEssd,omitempty"`
	RecoveryUseSsd                 *bool   `json:"RecoveryUseSsd,omitempty" xml:"RecoveryUseSsd,omitempty"`
	ReplicationInfrastructureId    *string `json:"ReplicationInfrastructureId,omitempty" xml:"ReplicationInfrastructureId,omitempty"`
	ReplicationInfrastructureType  *string `json:"ReplicationInfrastructureType,omitempty" xml:"ReplicationInfrastructureType,omitempty"`
	ReplicationNetwork             *string `json:"ReplicationNetwork,omitempty" xml:"ReplicationNetwork,omitempty"`
	ReplicationUseDhcp             *bool   `json:"ReplicationUseDhcp,omitempty" xml:"ReplicationUseDhcp,omitempty"`
	ReplicationUseEssd             *bool   `json:"ReplicationUseEssd,omitempty" xml:"ReplicationUseEssd,omitempty"`
	ReplicationUseOriginalInstance *bool   `json:"ReplicationUseOriginalInstance,omitempty" xml:"ReplicationUseOriginalInstance,omitempty"`
	ReplicationUseSsd              *bool   `json:"ReplicationUseSsd,omitempty" xml:"ReplicationUseSsd,omitempty"`
	Rpo                            *int32  `json:"Rpo,omitempty" xml:"Rpo,omitempty"`
	SecondarySiteId                *string `json:"SecondarySiteId,omitempty" xml:"SecondarySiteId,omitempty"`
	ServerId                       *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	SourceGatewayVersion           *string `json:"SourceGatewayVersion,omitempty" xml:"SourceGatewayVersion,omitempty"`
	Status                         *string `json:"Status,omitempty" xml:"Status,omitempty"`
	TargetGatewayVersion           *string `json:"TargetGatewayVersion,omitempty" xml:"TargetGatewayVersion,omitempty"`
	TaskId                         *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	TestFailoverStatus             *string `json:"TestFailoverStatus,omitempty" xml:"TestFailoverStatus,omitempty"`
	TestRecoveredInstanceId        *string `json:"TestRecoveredInstanceId,omitempty" xml:"TestRecoveredInstanceId,omitempty"`
	TestRecoveredInstanceName      *string `json:"TestRecoveredInstanceName,omitempty" xml:"TestRecoveredInstanceName,omitempty"`
	TestRecoveredIpAddress         *string `json:"TestRecoveredIpAddress,omitempty" xml:"TestRecoveredIpAddress,omitempty"`
}

func (s DescribeServersResponseBodyServersServer) String() string {
	return dara.Prettify(s)
}

func (s DescribeServersResponseBodyServersServer) GoString() string {
	return s.String()
}

func (s *DescribeServersResponseBodyServersServer) GetAgentPort() *int32 {
	return s.AgentPort
}

func (s *DescribeServersResponseBodyServersServer) GetAgentVersion() *string {
	return s.AgentVersion
}

func (s *DescribeServersResponseBodyServersServer) GetAlias() *string {
	return s.Alias
}

func (s *DescribeServersResponseBodyServersServer) GetConnectionStatus() *string {
	return s.ConnectionStatus
}

func (s *DescribeServersResponseBodyServersServer) GetConsistent() *bool {
	return s.Consistent
}

func (s *DescribeServersResponseBodyServersServer) GetCpu() *int32 {
	return s.Cpu
}

func (s *DescribeServersResponseBodyServersServer) GetCrashConsistentPointPolicy() *string {
	return s.CrashConsistentPointPolicy
}

func (s *DescribeServersResponseBodyServersServer) GetDisks() *string {
	return s.Disks
}

func (s *DescribeServersResponseBodyServersServer) GetErrno() *string {
	return s.Errno
}

func (s *DescribeServersResponseBodyServersServer) GetFullSyncCurrentSize() *int64 {
	return s.FullSyncCurrentSize
}

func (s *DescribeServersResponseBodyServersServer) GetFullSyncProgress() *int32 {
	return s.FullSyncProgress
}

func (s *DescribeServersResponseBodyServersServer) GetFullSyncStartTime() *int64 {
	return s.FullSyncStartTime
}

func (s *DescribeServersResponseBodyServersServer) GetFullSyncTotalSize() *int64 {
	return s.FullSyncTotalSize
}

func (s *DescribeServersResponseBodyServersServer) GetHostname() *string {
	return s.Hostname
}

func (s *DescribeServersResponseBodyServersServer) GetIncrementalSyncStartTime() *int64 {
	return s.IncrementalSyncStartTime
}

func (s *DescribeServersResponseBodyServersServer) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeServersResponseBodyServersServer) GetIpAddress() *string {
	return s.IpAddress
}

func (s *DescribeServersResponseBodyServersServer) GetLatestRecoveryPointTime() *int64 {
	return s.LatestRecoveryPointTime
}

func (s *DescribeServersResponseBodyServersServer) GetMemory() *int64 {
	return s.Memory
}

func (s *DescribeServersResponseBodyServersServer) GetOperations() *string {
	return s.Operations
}

func (s *DescribeServersResponseBodyServersServer) GetOriginalInstanceId() *string {
	return s.OriginalInstanceId
}

func (s *DescribeServersResponseBodyServersServer) GetOsDetail() *string {
	return s.OsDetail
}

func (s *DescribeServersResponseBodyServersServer) GetOsType() *string {
	return s.OsType
}

func (s *DescribeServersResponseBodyServersServer) GetPrimarySiteId() *string {
	return s.PrimarySiteId
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveredInstanceId() *string {
	return s.RecoveredInstanceId
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveredInstanceName() *string {
	return s.RecoveredInstanceName
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveredIpAddress() *string {
	return s.RecoveredIpAddress
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveryCpu() *int32 {
	return s.RecoveryCpu
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveryEssdPerformanceLevel() *string {
	return s.RecoveryEssdPerformanceLevel
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveryInstanceName() *string {
	return s.RecoveryInstanceName
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveryInstanceType() *string {
	return s.RecoveryInstanceType
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveryIpAddress() *string {
	return s.RecoveryIpAddress
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveryMemory() *int64 {
	return s.RecoveryMemory
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveryNetwork() *string {
	return s.RecoveryNetwork
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveryPostScriptContent() *string {
	return s.RecoveryPostScriptContent
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveryPostScriptType() *string {
	return s.RecoveryPostScriptType
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveryReserveIp() *bool {
	return s.RecoveryReserveIp
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveryUseDhcp() *bool {
	return s.RecoveryUseDhcp
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveryUseEssd() *bool {
	return s.RecoveryUseEssd
}

func (s *DescribeServersResponseBodyServersServer) GetRecoveryUseSsd() *bool {
	return s.RecoveryUseSsd
}

func (s *DescribeServersResponseBodyServersServer) GetReplicationInfrastructureId() *string {
	return s.ReplicationInfrastructureId
}

func (s *DescribeServersResponseBodyServersServer) GetReplicationInfrastructureType() *string {
	return s.ReplicationInfrastructureType
}

func (s *DescribeServersResponseBodyServersServer) GetReplicationNetwork() *string {
	return s.ReplicationNetwork
}

func (s *DescribeServersResponseBodyServersServer) GetReplicationUseDhcp() *bool {
	return s.ReplicationUseDhcp
}

func (s *DescribeServersResponseBodyServersServer) GetReplicationUseEssd() *bool {
	return s.ReplicationUseEssd
}

func (s *DescribeServersResponseBodyServersServer) GetReplicationUseOriginalInstance() *bool {
	return s.ReplicationUseOriginalInstance
}

func (s *DescribeServersResponseBodyServersServer) GetReplicationUseSsd() *bool {
	return s.ReplicationUseSsd
}

func (s *DescribeServersResponseBodyServersServer) GetRpo() *int32 {
	return s.Rpo
}

func (s *DescribeServersResponseBodyServersServer) GetSecondarySiteId() *string {
	return s.SecondarySiteId
}

func (s *DescribeServersResponseBodyServersServer) GetServerId() *string {
	return s.ServerId
}

func (s *DescribeServersResponseBodyServersServer) GetSourceGatewayVersion() *string {
	return s.SourceGatewayVersion
}

func (s *DescribeServersResponseBodyServersServer) GetStatus() *string {
	return s.Status
}

func (s *DescribeServersResponseBodyServersServer) GetTargetGatewayVersion() *string {
	return s.TargetGatewayVersion
}

func (s *DescribeServersResponseBodyServersServer) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeServersResponseBodyServersServer) GetTestFailoverStatus() *string {
	return s.TestFailoverStatus
}

func (s *DescribeServersResponseBodyServersServer) GetTestRecoveredInstanceId() *string {
	return s.TestRecoveredInstanceId
}

func (s *DescribeServersResponseBodyServersServer) GetTestRecoveredInstanceName() *string {
	return s.TestRecoveredInstanceName
}

func (s *DescribeServersResponseBodyServersServer) GetTestRecoveredIpAddress() *string {
	return s.TestRecoveredIpAddress
}

func (s *DescribeServersResponseBodyServersServer) SetAgentPort(v int32) *DescribeServersResponseBodyServersServer {
	s.AgentPort = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetAgentVersion(v string) *DescribeServersResponseBodyServersServer {
	s.AgentVersion = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetAlias(v string) *DescribeServersResponseBodyServersServer {
	s.Alias = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetConnectionStatus(v string) *DescribeServersResponseBodyServersServer {
	s.ConnectionStatus = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetConsistent(v bool) *DescribeServersResponseBodyServersServer {
	s.Consistent = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetCpu(v int32) *DescribeServersResponseBodyServersServer {
	s.Cpu = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetCrashConsistentPointPolicy(v string) *DescribeServersResponseBodyServersServer {
	s.CrashConsistentPointPolicy = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetDisks(v string) *DescribeServersResponseBodyServersServer {
	s.Disks = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetErrno(v string) *DescribeServersResponseBodyServersServer {
	s.Errno = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetFullSyncCurrentSize(v int64) *DescribeServersResponseBodyServersServer {
	s.FullSyncCurrentSize = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetFullSyncProgress(v int32) *DescribeServersResponseBodyServersServer {
	s.FullSyncProgress = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetFullSyncStartTime(v int64) *DescribeServersResponseBodyServersServer {
	s.FullSyncStartTime = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetFullSyncTotalSize(v int64) *DescribeServersResponseBodyServersServer {
	s.FullSyncTotalSize = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetHostname(v string) *DescribeServersResponseBodyServersServer {
	s.Hostname = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetIncrementalSyncStartTime(v int64) *DescribeServersResponseBodyServersServer {
	s.IncrementalSyncStartTime = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetInstanceId(v string) *DescribeServersResponseBodyServersServer {
	s.InstanceId = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetIpAddress(v string) *DescribeServersResponseBodyServersServer {
	s.IpAddress = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetLatestRecoveryPointTime(v int64) *DescribeServersResponseBodyServersServer {
	s.LatestRecoveryPointTime = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetMemory(v int64) *DescribeServersResponseBodyServersServer {
	s.Memory = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetOperations(v string) *DescribeServersResponseBodyServersServer {
	s.Operations = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetOriginalInstanceId(v string) *DescribeServersResponseBodyServersServer {
	s.OriginalInstanceId = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetOsDetail(v string) *DescribeServersResponseBodyServersServer {
	s.OsDetail = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetOsType(v string) *DescribeServersResponseBodyServersServer {
	s.OsType = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetPrimarySiteId(v string) *DescribeServersResponseBodyServersServer {
	s.PrimarySiteId = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveredInstanceId(v string) *DescribeServersResponseBodyServersServer {
	s.RecoveredInstanceId = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveredInstanceName(v string) *DescribeServersResponseBodyServersServer {
	s.RecoveredInstanceName = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveredIpAddress(v string) *DescribeServersResponseBodyServersServer {
	s.RecoveredIpAddress = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveryCpu(v int32) *DescribeServersResponseBodyServersServer {
	s.RecoveryCpu = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveryEssdPerformanceLevel(v string) *DescribeServersResponseBodyServersServer {
	s.RecoveryEssdPerformanceLevel = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveryInstanceName(v string) *DescribeServersResponseBodyServersServer {
	s.RecoveryInstanceName = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveryInstanceType(v string) *DescribeServersResponseBodyServersServer {
	s.RecoveryInstanceType = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveryIpAddress(v string) *DescribeServersResponseBodyServersServer {
	s.RecoveryIpAddress = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveryMemory(v int64) *DescribeServersResponseBodyServersServer {
	s.RecoveryMemory = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveryNetwork(v string) *DescribeServersResponseBodyServersServer {
	s.RecoveryNetwork = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveryPostScriptContent(v string) *DescribeServersResponseBodyServersServer {
	s.RecoveryPostScriptContent = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveryPostScriptType(v string) *DescribeServersResponseBodyServersServer {
	s.RecoveryPostScriptType = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveryReserveIp(v bool) *DescribeServersResponseBodyServersServer {
	s.RecoveryReserveIp = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveryUseDhcp(v bool) *DescribeServersResponseBodyServersServer {
	s.RecoveryUseDhcp = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveryUseEssd(v bool) *DescribeServersResponseBodyServersServer {
	s.RecoveryUseEssd = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRecoveryUseSsd(v bool) *DescribeServersResponseBodyServersServer {
	s.RecoveryUseSsd = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetReplicationInfrastructureId(v string) *DescribeServersResponseBodyServersServer {
	s.ReplicationInfrastructureId = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetReplicationInfrastructureType(v string) *DescribeServersResponseBodyServersServer {
	s.ReplicationInfrastructureType = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetReplicationNetwork(v string) *DescribeServersResponseBodyServersServer {
	s.ReplicationNetwork = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetReplicationUseDhcp(v bool) *DescribeServersResponseBodyServersServer {
	s.ReplicationUseDhcp = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetReplicationUseEssd(v bool) *DescribeServersResponseBodyServersServer {
	s.ReplicationUseEssd = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetReplicationUseOriginalInstance(v bool) *DescribeServersResponseBodyServersServer {
	s.ReplicationUseOriginalInstance = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetReplicationUseSsd(v bool) *DescribeServersResponseBodyServersServer {
	s.ReplicationUseSsd = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetRpo(v int32) *DescribeServersResponseBodyServersServer {
	s.Rpo = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetSecondarySiteId(v string) *DescribeServersResponseBodyServersServer {
	s.SecondarySiteId = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetServerId(v string) *DescribeServersResponseBodyServersServer {
	s.ServerId = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetSourceGatewayVersion(v string) *DescribeServersResponseBodyServersServer {
	s.SourceGatewayVersion = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetStatus(v string) *DescribeServersResponseBodyServersServer {
	s.Status = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetTargetGatewayVersion(v string) *DescribeServersResponseBodyServersServer {
	s.TargetGatewayVersion = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetTaskId(v string) *DescribeServersResponseBodyServersServer {
	s.TaskId = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetTestFailoverStatus(v string) *DescribeServersResponseBodyServersServer {
	s.TestFailoverStatus = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetTestRecoveredInstanceId(v string) *DescribeServersResponseBodyServersServer {
	s.TestRecoveredInstanceId = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetTestRecoveredInstanceName(v string) *DescribeServersResponseBodyServersServer {
	s.TestRecoveredInstanceName = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) SetTestRecoveredIpAddress(v string) *DescribeServersResponseBodyServersServer {
	s.TestRecoveredIpAddress = &v
	return s
}

func (s *DescribeServersResponseBodyServersServer) Validate() error {
	return dara.Validate(s)
}
