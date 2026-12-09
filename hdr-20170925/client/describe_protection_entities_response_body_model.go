// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionEntitiesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeProtectionEntitiesResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeProtectionEntitiesResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeProtectionEntitiesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeProtectionEntitiesResponseBody
	GetPageSize() *int32
	SetProtectionEntities(v *DescribeProtectionEntitiesResponseBodyProtectionEntities) *DescribeProtectionEntitiesResponseBody
	GetProtectionEntities() *DescribeProtectionEntitiesResponseBodyProtectionEntities
	SetRequestId(v string) *DescribeProtectionEntitiesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeProtectionEntitiesResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *DescribeProtectionEntitiesResponseBody
	GetTotalCount() *int64
}

type DescribeProtectionEntitiesResponseBody struct {
	// The error code or status code corresponding to the event. For ALARM events, this is the HDR business error code. For other event types, this field may be empty.
	//
	// example:
	//
	// hdr.replicaGroup.ReplicaGroupInInvalidStatus
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned message. The value is successful if the call succeeds, or an error description if the call fails.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The current page number for paging in the paged query. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The paging Settings for the number of entries per page in the paged query. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The protection instances.
	ProtectionEntities *DescribeProtectionEntitiesResponseBodyProtectionEntities `json:"ProtectionEntities,omitempty" xml:"ProtectionEntities,omitempty" type:"Struct"`
	// The request ID. This ID is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. If the value is false, the gateway maps the response to an API error based on the Code and Message fields.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of records that meet the query conditions.
	//
	// example:
	//
	// 21
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeProtectionEntitiesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionEntitiesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeProtectionEntitiesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeProtectionEntitiesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeProtectionEntitiesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeProtectionEntitiesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeProtectionEntitiesResponseBody) GetProtectionEntities() *DescribeProtectionEntitiesResponseBodyProtectionEntities {
	return s.ProtectionEntities
}

func (s *DescribeProtectionEntitiesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeProtectionEntitiesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeProtectionEntitiesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeProtectionEntitiesResponseBody) SetCode(v string) *DescribeProtectionEntitiesResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBody) SetMessage(v string) *DescribeProtectionEntitiesResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBody) SetPageNumber(v int32) *DescribeProtectionEntitiesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBody) SetPageSize(v int32) *DescribeProtectionEntitiesResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBody) SetProtectionEntities(v *DescribeProtectionEntitiesResponseBodyProtectionEntities) *DescribeProtectionEntitiesResponseBody {
	s.ProtectionEntities = v
	return s
}

func (s *DescribeProtectionEntitiesResponseBody) SetRequestId(v string) *DescribeProtectionEntitiesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBody) SetSuccess(v bool) *DescribeProtectionEntitiesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBody) SetTotalCount(v int64) *DescribeProtectionEntitiesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBody) Validate() error {
	if s.ProtectionEntities != nil {
		if err := s.ProtectionEntities.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeProtectionEntitiesResponseBodyProtectionEntities struct {
	// The list of protection instances.
	ProtectionEntity []*DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity `json:"ProtectionEntity,omitempty" xml:"ProtectionEntity,omitempty" type:"Repeated"`
}

func (s DescribeProtectionEntitiesResponseBodyProtectionEntities) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionEntitiesResponseBodyProtectionEntities) GoString() string {
	return s.String()
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntities) GetProtectionEntity() []*DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	return s.ProtectionEntity
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntities) SetProtectionEntity(v []*DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) *DescribeProtectionEntitiesResponseBodyProtectionEntities {
	s.ProtectionEntity = v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntities) Validate() error {
	if s.ProtectionEntity != nil {
		for _, item := range s.ProtectionEntity {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity struct {
	// The actual RPO, in seconds.
	//
	// example:
	//
	// 900
	ActualRpo *int32 `json:"ActualRpo,omitempty" xml:"ActualRpo,omitempty"`
	// The list of operations that can be executed on the protection instance. This list is determined by the protection instance status and the drill status. The values are the enumeration names of ProtectionInstanceAction. Common values include enableReplication (start replication), disableReplication (stop replication), testFailover (drill switch), testCleanup (drill cleanup), forcedFailover (forced fault switch), commitFailover (commit fault switch), failback (fault switchback), commitFailback (commit fault switchback), changeRecoveryPoint (change recovery point), reversedEnableReplication (start reverse replication), restart (restart), and unregister (unregister). An empty array is returned if no operations can be executed.
	AllowActions []*string `json:"AllowActions,omitempty" xml:"AllowActions,omitempty" type:"Repeated"`
	// The extended information for continuous replication disaster recovery (hdr_cdp). This field is empty for cloud disk asynchronous replication (hdr_ebs).
	CdrExtendDTO *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO `json:"CdrExtendDTO,omitempty" xml:"CdrExtendDTO,omitempty" type:"Struct"`
	// Indicates whether release protection is enabled for the production instance. Valid values:
	//
	// - true: Release protection is enabled. The protection instance cannot be removed from the protection group.
	//
	// - false: Release protection is disabled.
	DeletionProtection *bool `json:"DeletionProtection,omitempty" xml:"DeletionProtection,omitempty"`
	// The current replication direction. Valid values:
	//
	// - FORWARD: Forward replication from the production site to the disaster recovery site.
	//
	// - REVERSED: Reverse replication from the disaster recovery site to the production site.
	//
	// example:
	//
	// FORWARD
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The number of protected cloud disks.
	//
	// example:
	//
	// 2
	DiskCount *int32 `json:"DiskCount,omitempty" xml:"DiskCount,omitempty"`
	// The total capacity of the protected cloud disks, in GB.
	//
	// example:
	//
	// 100
	DiskSize *int32 `json:"DiskSize,omitempty" xml:"DiskSize,omitempty"`
	// The billing type of the disaster recovery site.
	//
	// example:
	//
	// PostPaid
	DrChargeType *string `json:"DrChargeType,omitempty" xml:"DrChargeType,omitempty"`
	// The ECS instance ID at the disaster recovery site.
	//
	// example:
	//
	// i-0007l1j3pd3vpljjlpv3
	DrInstanceId *string `json:"DrInstanceId,omitempty" xml:"DrInstanceId,omitempty"`
	// The name of the ECS instance at the disaster recovery site.
	//
	// example:
	//
	// iZ0007l1j3pd3vpljjZ
	DrInstanceName *string `json:"DrInstanceName,omitempty" xml:"DrInstanceName,omitempty"`
	// The drill ECS instance ID at the disaster recovery site.
	//
	// example:
	//
	// i-0007l1j3pd3vpljjlpv3
	DrillInstanceId *string `json:"DrillInstanceId,omitempty" xml:"DrillInstanceId,omitempty"`
	// The name of the drill ECS instance at the disaster recovery site.
	//
	// example:
	//
	// iZ0007l1j3pd3vpljjZ
	DrillInstanceName *string `json:"DrillInstanceName,omitempty" xml:"DrillInstanceName,omitempty"`
	// The drill ECS instance status. Valid values:
	//
	// - testFailovering: Drill switch in progress.
	//
	// - testFailovered: Drill switch completed.
	//
	// - testFailoverError: Drill switch failed.
	//
	// - testCleanuping: Drill cleanup in progress.
	//
	// - testCleanupError: Drill cleanup failed.
	//
	// This field is empty if no drill has been performed.
	//
	// example:
	//
	// testFailovered
	DrillStatus *string `json:"DrillStatus,omitempty" xml:"DrillStatus,omitempty"`
	// **[Deprecated]*	- Use ProtectionInstanceId instead.
	//
	// example:
	//
	// pi-0007l1j3pd3vpljjlpv3
	EntityId *string `json:"EntityId,omitempty" xml:"EntityId,omitempty"`
	// The error code. This field is returned when the protection instance is in an abnormal state and is used to locate faults in the replication task.
	//
	// example:
	//
	// hdr.replicaGroup.ReplicaGroupInInvalidStatus
	Errno *string `json:"Errno,omitempty" xml:"Errno,omitempty"`
	// The list of events for the protection instance, which records recent alerts and configuration change events for the instance. An empty array is returned if no events exist.
	Events []*DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents `json:"Events,omitempty" xml:"Events,omitempty" type:"Repeated"`
	// The expected recovery point objective (RPO), in seconds.
	//
	// example:
	//
	// 900
	ExpectRpo *int32 `json:"ExpectRpo,omitempty" xml:"ExpectRpo,omitempty"`
	// The recovery policy. This field is returned only for continuous replication disaster recovery (hdr_cdp) and is empty for cloud disk asynchronous replication (hdr_ebs).
	FailoverStrategy *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityFailoverStrategy `json:"FailoverStrategy,omitempty" xml:"FailoverStrategy,omitempty" type:"Struct"`
	// The size of replicated data, in bytes.
	//
	// example:
	//
	// 900000
	FullSyncCurrentSize *int64 `json:"FullSyncCurrentSize,omitempty" xml:"FullSyncCurrentSize,omitempty"`
	// The progress of full replication, as an integer percentage ranging from 0 to 100. This field is returned only when the instance is in the full replication state.
	//
	// example:
	//
	// 90
	FullSyncProgress *int32 `json:"FullSyncProgress,omitempty" xml:"FullSyncProgress,omitempty"`
	// The start time of full replication. The value is a UNIX timestamp in seconds (UTC). This field is returned only when the instance is in the full replication state.
	//
	// example:
	//
	// 1680016800
	FullSyncStartTime *int64 `json:"FullSyncStartTime,omitempty" xml:"FullSyncStartTime,omitempty"`
	// The total size of full replication, in bytes.
	//
	// example:
	//
	// 10244444
	FullSyncTotalSize *int64 `json:"FullSyncTotalSize,omitempty" xml:"FullSyncTotalSize,omitempty"`
	// The protection group ID used to filter the results.
	//
	// example:
	//
	// pg-0006k0i2oc2uokiikou2
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The billing type of the production site.
	//
	// example:
	//
	// PostPaid
	ProductChargeType *string `json:"ProductChargeType,omitempty" xml:"ProductChargeType,omitempty"`
	// The ECS instance ID at the production site, which is the protected instance.
	//
	// example:
	//
	// i-0007l1j3pd3vpljjlpv3
	ProductInstanceId *string `json:"ProductInstanceId,omitempty" xml:"ProductInstanceId,omitempty"`
	// The name of the ECS instance at the production site.
	//
	// example:
	//
	// iZ0007l1j3pd3vpljjZ
	ProductInstanceName *string `json:"ProductInstanceName,omitempty" xml:"ProductInstanceName,omitempty"`
	// The protection instance ID used to filter the results. If this parameter is specified and no results are found, the ProtectionInstanceNotExist error code is returned.
	//
	// example:
	//
	// pi-0007l1j3pd3vpljjlpv3
	ProtectionInstanceId *string `json:"ProtectionInstanceId,omitempty" xml:"ProtectionInstanceId,omitempty"`
	// **[Deprecated]*	- Use DrInstanceId instead.
	//
	// example:
	//
	// i-0007l1j3pd3vpljjlpv3
	RecoveredInstanceId *string `json:"RecoveredInstanceId,omitempty" xml:"RecoveredInstanceId,omitempty"`
	// **[Deprecated]*	- Use DrInstanceName instead.
	//
	// example:
	//
	// iZ0007l1j3pd3vpljjZ
	RecoveredInstanceName *string `json:"RecoveredInstanceName,omitempty" xml:"RecoveredInstanceName,omitempty"`
	// The replication health status. Valid values:
	//
	// - healthy: Normal.
	//
	// example:
	//
	// healthy
	ReplicationHealth *string `json:"ReplicationHealth,omitempty" xml:"ReplicationHealth,omitempty"`
	// The replication instance ID at the disaster recovery site. This field is returned only for continuous replication disaster recovery (hdr_cdp).
	//
	// example:
	//
	// i-0007l1j3pd3vpljjlpv3
	ReplicationInstanceId *string `json:"ReplicationInstanceId,omitempty" xml:"ReplicationInstanceId,omitempty"`
	// The name of the replication instance at the disaster recovery site. This field is returned only for continuous replication disaster recovery (hdr_cdp).
	//
	// example:
	//
	// iZ0007l1j3pd3vpljjZ
	ReplicationInstanceName *string `json:"ReplicationInstanceName,omitempty" xml:"ReplicationInstanceName,omitempty"`
	// The replication policy. This field is returned only for continuous replication disaster recovery (hdr_cdp) and is empty for cloud disk asynchronous replication (hdr_ebs).
	ReplicationStrategy *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy `json:"ReplicationStrategy,omitempty" xml:"ReplicationStrategy,omitempty" type:"Struct"`
	// The ID of the site pair.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// **[Deprecated]*	- Use ProductInstanceId instead.
	//
	// example:
	//
	// i-0007l1j3pd3vpljjlpv3
	SourceInstanceId *string `json:"SourceInstanceId,omitempty" xml:"SourceInstanceId,omitempty"`
	// **[Deprecated]*	- Use ProductInstanceName instead.
	//
	// example:
	//
	// iZ0007l1j3pd3vpljjZ
	SourceInstanceName *string `json:"SourceInstanceName,omitempty" xml:"SourceInstanceName,omitempty"`
	// The time when protection was enabled. The value is a UNIX timestamp in seconds (UTC).
	//
	// example:
	//
	// 1680016800
	StartProtectTimestamp *string `json:"StartProtectTimestamp,omitempty" xml:"StartProtectTimestamp,omitempty"`
	// The protection instance status. Valid values:
	//
	// - preparing: Preparing.
	//
	// - agentInstalling: Installing the agent.
	//
	// - agentInstalled: Agent installed.
	//
	// - agentInstallError: Agent installation failed.
	//
	// - registering: Registering.
	//
	// - registered: Registered.
	//
	// - registerError: Registration failed.
	//
	// - initialized: Initialized.
	//
	// - enableReplicating: Starting replication.
	//
	// - enableReplicatingError: Failed to start replication.
	//
	// - initialFullSync: Performing full replication.
	//
	// - replicating: Performing incremental replication.
	//
	// - replicatingError: Replication fault.
	//
	// - disableReplicating: Stopping replication.
	//
	// - disableReplicatingError: Failed to stop replication.
	//
	// - failovering: Fault switch in progress.
	//
	// - failovered: Fault switch completed.
	//
	// - failoverError: Fault switch failed.
	//
	// - committing: Committing.
	//
	// - committed: Committed.
	//
	// - commitError: Commit failed.
	//
	// - failbackCommitting: Committing fault switchback.
	//
	// - failbackCommitError: Fault switchback commit failed.
	//
	// - reversedRegistering: Performing reverse registration.
	//
	// - reversedRegistered: Reverse registration completed.
	//
	// - reversedRegisterError: Reverse registration failed.
	//
	// - reversedInitialized: Reverse initialization completed.
	//
	// - reversedEnableReplicating: Starting reverse replication.
	//
	// - reversedEnableReplicatingError: Failed to start reverse replication.
	//
	// - reversedInitialFullSync: Performing reverse full replication.
	//
	// - reversedReplicating: Performing reverse incremental replication.
	//
	// - reversedReplicatingError: Reverse replication fault.
	//
	// - reversedDisableReplicating: Stopping reverse replication.
	//
	// - reversedDisableReplicatingError: Failed to stop reverse replication.
	//
	// - failbacking: Performing fault switchback.
	//
	// - failbacked: Fault switchback completed.
	//
	// - failbackError: Fault switchback failed.
	//
	// - unregistering: Unregistering.
	//
	// - unregisterError: Unregistration failed.
	//
	// - repairReplicating: Repairing replication.
	//
	// - repairReplicatingError: Replication repair failed.
	//
	// example:
	//
	// replicating
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The recovery instance ID at the disaster recovery site. This field is returned only for continuous replication disaster recovery (hdr_cdp) and is empty for cloud disk asynchronous replication (hdr_ebs).
	//
	// example:
	//
	// i-0007l1j3pd3vpljjlpv3
	TargetInstanceId *string `json:"TargetInstanceId,omitempty" xml:"TargetInstanceId,omitempty"`
	// The name of the recovery instance at the disaster recovery site. This field is returned only for continuous replication disaster recovery (hdr_cdp).
	//
	// example:
	//
	// iZ0007l1j3pd3vpljjZ
	TargetInstanceName *string `json:"TargetInstanceName,omitempty" xml:"TargetInstanceName,omitempty"`
	// The ID of the task that is currently being executed on the protection instance. This field is empty if no task is being executed.
	//
	// example:
	//
	// t-000kyewg2qg82ywwy28g
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// **[Deprecated]*	- Use DrillInstanceId instead.
	//
	// example:
	//
	// i-0007l1j3pd3vpljjlpv3
	TestRecoveredInstanceId *string `json:"TestRecoveredInstanceId,omitempty" xml:"TestRecoveredInstanceId,omitempty"`
	// **[Deprecated]*	- Use DrillInstanceName instead.
	//
	// example:
	//
	// iZ0007l1j3pd3vpljjZ
	TestRecoveredInstanceName *string `json:"TestRecoveredInstanceName,omitempty" xml:"TestRecoveredInstanceName,omitempty"`
	// The instance protection type. This field is not used in the current version and the returned value has no business meaning.
	//
	// example:
	//
	// type
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GoString() string {
	return s.String()
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetActualRpo() *int32 {
	return s.ActualRpo
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetAllowActions() []*string {
	return s.AllowActions
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetCdrExtendDTO() *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	return s.CdrExtendDTO
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetDeletionProtection() *bool {
	return s.DeletionProtection
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetDirection() *string {
	return s.Direction
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetDiskCount() *int32 {
	return s.DiskCount
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetDiskSize() *int32 {
	return s.DiskSize
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetDrChargeType() *string {
	return s.DrChargeType
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetDrInstanceId() *string {
	return s.DrInstanceId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetDrInstanceName() *string {
	return s.DrInstanceName
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetDrillInstanceId() *string {
	return s.DrillInstanceId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetDrillInstanceName() *string {
	return s.DrillInstanceName
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetDrillStatus() *string {
	return s.DrillStatus
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetEntityId() *string {
	return s.EntityId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetErrno() *string {
	return s.Errno
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetEvents() []*DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents {
	return s.Events
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetExpectRpo() *int32 {
	return s.ExpectRpo
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetFailoverStrategy() *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityFailoverStrategy {
	return s.FailoverStrategy
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetFullSyncCurrentSize() *int64 {
	return s.FullSyncCurrentSize
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetFullSyncProgress() *int32 {
	return s.FullSyncProgress
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetFullSyncStartTime() *int64 {
	return s.FullSyncStartTime
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetFullSyncTotalSize() *int64 {
	return s.FullSyncTotalSize
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetGroupId() *string {
	return s.GroupId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetProductChargeType() *string {
	return s.ProductChargeType
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetProductInstanceId() *string {
	return s.ProductInstanceId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetProductInstanceName() *string {
	return s.ProductInstanceName
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetProtectionInstanceId() *string {
	return s.ProtectionInstanceId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetRecoveredInstanceId() *string {
	return s.RecoveredInstanceId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetRecoveredInstanceName() *string {
	return s.RecoveredInstanceName
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetReplicationHealth() *string {
	return s.ReplicationHealth
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetReplicationInstanceId() *string {
	return s.ReplicationInstanceId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetReplicationInstanceName() *string {
	return s.ReplicationInstanceName
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetReplicationStrategy() *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy {
	return s.ReplicationStrategy
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetSourceInstanceId() *string {
	return s.SourceInstanceId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetSourceInstanceName() *string {
	return s.SourceInstanceName
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetStartProtectTimestamp() *string {
	return s.StartProtectTimestamp
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetStatus() *string {
	return s.Status
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetTargetInstanceId() *string {
	return s.TargetInstanceId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetTargetInstanceName() *string {
	return s.TargetInstanceName
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetTestRecoveredInstanceId() *string {
	return s.TestRecoveredInstanceId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetTestRecoveredInstanceName() *string {
	return s.TestRecoveredInstanceName
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) GetType() *string {
	return s.Type
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetActualRpo(v int32) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.ActualRpo = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetAllowActions(v []*string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.AllowActions = v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetCdrExtendDTO(v *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.CdrExtendDTO = v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetDeletionProtection(v bool) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.DeletionProtection = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetDirection(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.Direction = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetDiskCount(v int32) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.DiskCount = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetDiskSize(v int32) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.DiskSize = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetDrChargeType(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.DrChargeType = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetDrInstanceId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.DrInstanceId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetDrInstanceName(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.DrInstanceName = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetDrillInstanceId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.DrillInstanceId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetDrillInstanceName(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.DrillInstanceName = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetDrillStatus(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.DrillStatus = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetEntityId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.EntityId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetErrno(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.Errno = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetEvents(v []*DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.Events = v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetExpectRpo(v int32) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.ExpectRpo = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetFailoverStrategy(v *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityFailoverStrategy) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.FailoverStrategy = v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetFullSyncCurrentSize(v int64) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.FullSyncCurrentSize = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetFullSyncProgress(v int32) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.FullSyncProgress = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetFullSyncStartTime(v int64) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.FullSyncStartTime = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetFullSyncTotalSize(v int64) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.FullSyncTotalSize = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetGroupId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.GroupId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetProductChargeType(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.ProductChargeType = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetProductInstanceId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.ProductInstanceId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetProductInstanceName(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.ProductInstanceName = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetProtectionInstanceId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.ProtectionInstanceId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetRecoveredInstanceId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.RecoveredInstanceId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetRecoveredInstanceName(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.RecoveredInstanceName = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetReplicationHealth(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.ReplicationHealth = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetReplicationInstanceId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.ReplicationInstanceId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetReplicationInstanceName(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.ReplicationInstanceName = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetReplicationStrategy(v *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.ReplicationStrategy = v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetSitePairId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.SitePairId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetSourceInstanceId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.SourceInstanceId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetSourceInstanceName(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.SourceInstanceName = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetStartProtectTimestamp(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.StartProtectTimestamp = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetStatus(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.Status = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetTargetInstanceId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.TargetInstanceId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetTargetInstanceName(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.TargetInstanceName = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetTaskId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.TaskId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetTestRecoveredInstanceId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.TestRecoveredInstanceId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetTestRecoveredInstanceName(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.TestRecoveredInstanceName = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) SetType(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity {
	s.Type = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntity) Validate() error {
	if s.CdrExtendDTO != nil {
		if err := s.CdrExtendDTO.Validate(); err != nil {
			return err
		}
	}
	if s.Events != nil {
		for _, item := range s.Events {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.FailoverStrategy != nil {
		if err := s.FailoverStrategy.Validate(); err != nil {
			return err
		}
	}
	if s.ReplicationStrategy != nil {
		if err := s.ReplicationStrategy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO struct {
	// The protection instance ID used to filter the results. If this parameter is specified and no results are found, the ProtectionInstanceNotExist error code is returned.
	//
	// example:
	//
	// pi-0007l1j3pd3vpljjlpv3
	ProtectionInstanceId *string `json:"ProtectionInstanceId,omitempty" xml:"ProtectionInstanceId,omitempty"`
	// The number of vCPUs of the ECS instance at the disaster recovery site.
	//
	// example:
	//
	// 2
	RecoveryCpu *int32 `json:"RecoveryCpu,omitempty" xml:"RecoveryCpu,omitempty"`
	// The cloud disk category of the ECS instance at the disaster recovery site. Valid values: cloud, cloud_efficiency, cloud_ssd, cloud_pperf, cloud_sperf, cloud_essd, local_ssd_pro, local_hdd_pro, ephemeral, and ephemeral_ssd.
	//
	// example:
	//
	// cloud_essd
	RecoveryDiskCategory *string `json:"RecoveryDiskCategory,omitempty" xml:"RecoveryDiskCategory,omitempty"`
	// The elastic IP address (EIP) instance ID attached to the ECS instance at the disaster recovery site. This field is empty if no EIP is specified.
	//
	// example:
	//
	// eip-0007l1j3pd3vpljjlpv3
	RecoveryEipAddressId *string `json:"RecoveryEipAddressId,omitempty" xml:"RecoveryEipAddressId,omitempty"`
	// The name of the ECS instance at the disaster recovery site.
	//
	// example:
	//
	// iZ0007l1j3pd3vpljjZ
	RecoveryInstanceName *string `json:"RecoveryInstanceName,omitempty" xml:"RecoveryInstanceName,omitempty"`
	// The instance type of the ECS instance at the disaster recovery site.
	//
	// example:
	//
	// ecs.c6.large
	RecoveryInstanceType *string `json:"RecoveryInstanceType,omitempty" xml:"RecoveryInstanceType,omitempty"`
	// The memory size of the ECS instance at the disaster recovery site, in MB.
	//
	// example:
	//
	// 2048
	RecoveryMemory *int64 `json:"RecoveryMemory,omitempty" xml:"RecoveryMemory,omitempty"`
	// The ID of the recovery point.
	//
	// example:
	//
	// rp-0007l1j3pd3vpljjlpv3
	RecoveryPointId *string `json:"RecoveryPointId,omitempty" xml:"RecoveryPointId,omitempty"`
	// The time of the recovery point. The value is a UNIX timestamp in seconds (UTC).
	//
	// example:
	//
	// 1680016800
	RecoveryPointTime *int64 `json:"RecoveryPointTime,omitempty" xml:"RecoveryPointTime,omitempty"`
	// The content of the script to execute after recovery. This field is empty if the script type is NONE.
	//
	// example:
	//
	// #!/bin/sh
	//
	// echo hello
	RecoveryPostScriptContent *string `json:"RecoveryPostScriptContent,omitempty" xml:"RecoveryPostScriptContent,omitempty"`
	// The type of script to execute after the ECS instance at the disaster recovery site is recovered. Valid values:
	//
	// - NONE: No script is executed.
	//
	// - BAT: Windows batch script.
	//
	// - POWERSHELL: PowerShell script.
	//
	// - SHELL: Shell script.
	//
	// example:
	//
	// SHELL
	RecoveryPostScriptType *string `json:"RecoveryPostScriptType,omitempty" xml:"RecoveryPostScriptType,omitempty"`
	// The ID of the storage set at the disaster recovery site.
	//
	// example:
	//
	// ss-0007l1j3pd3vpljjlpv3
	RecoveryStorageSetId *string `json:"RecoveryStorageSetId,omitempty" xml:"RecoveryStorageSetId,omitempty"`
	// The number of partitions in the storage set at the disaster recovery site.
	//
	// example:
	//
	// 2
	RecoveryStorageSetPartitionNumber *int32 `json:"RecoveryStorageSetPartitionNumber,omitempty" xml:"RecoveryStorageSetPartitionNumber,omitempty"`
	// Specifies whether to reuse the original ECS instance at the production site for replication. Valid values:
	//
	// - true: Reuses the original instance.
	//
	// - false: Creates a new disaster recovery instance.
	ReplicationUseOriginalInstance *bool `json:"ReplicationUseOriginalInstance,omitempty" xml:"ReplicationUseOriginalInstance,omitempty"`
}

func (s DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GoString() string {
	return s.String()
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetProtectionInstanceId() *string {
	return s.ProtectionInstanceId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetRecoveryCpu() *int32 {
	return s.RecoveryCpu
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetRecoveryDiskCategory() *string {
	return s.RecoveryDiskCategory
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetRecoveryEipAddressId() *string {
	return s.RecoveryEipAddressId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetRecoveryInstanceName() *string {
	return s.RecoveryInstanceName
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetRecoveryInstanceType() *string {
	return s.RecoveryInstanceType
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetRecoveryMemory() *int64 {
	return s.RecoveryMemory
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetRecoveryPointId() *string {
	return s.RecoveryPointId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetRecoveryPointTime() *int64 {
	return s.RecoveryPointTime
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetRecoveryPostScriptContent() *string {
	return s.RecoveryPostScriptContent
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetRecoveryPostScriptType() *string {
	return s.RecoveryPostScriptType
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetRecoveryStorageSetId() *string {
	return s.RecoveryStorageSetId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetRecoveryStorageSetPartitionNumber() *int32 {
	return s.RecoveryStorageSetPartitionNumber
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) GetReplicationUseOriginalInstance() *bool {
	return s.ReplicationUseOriginalInstance
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetProtectionInstanceId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.ProtectionInstanceId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetRecoveryCpu(v int32) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.RecoveryCpu = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetRecoveryDiskCategory(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.RecoveryDiskCategory = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetRecoveryEipAddressId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.RecoveryEipAddressId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetRecoveryInstanceName(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.RecoveryInstanceName = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetRecoveryInstanceType(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.RecoveryInstanceType = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetRecoveryMemory(v int64) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.RecoveryMemory = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetRecoveryPointId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.RecoveryPointId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetRecoveryPointTime(v int64) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.RecoveryPointTime = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetRecoveryPostScriptContent(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.RecoveryPostScriptContent = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetRecoveryPostScriptType(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.RecoveryPostScriptType = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetRecoveryStorageSetId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.RecoveryStorageSetId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetRecoveryStorageSetPartitionNumber(v int32) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.RecoveryStorageSetPartitionNumber = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) SetReplicationUseOriginalInstance(v bool) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO {
	s.ReplicationUseOriginalInstance = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityCdrExtendDTO) Validate() error {
	return dara.Validate(s)
}

type DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents struct {
	// The error code or status code corresponding to the event. For ALARM events, this is the HDR business error code. For other event types, this field may be empty.
	//
	// example:
	//
	// hdr.replicaGroup.ReplicaGroupInInvalidStatus
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The event type. Valid values:
	//
	// - ALARM: Alert event.
	//
	// - SET_IMAGE_ID: Set recovery image.
	//
	// - SET_INSTANCE_TYPE: Set recovery instance type.
	//
	// - RECEIVE_META_DATA: Receive instance metadata.
	//
	// - SET_USER_AKSK: Set access credentials.
	//
	// example:
	//
	// ALARM
	EventType *string `json:"EventType,omitempty" xml:"EventType,omitempty"`
	// The event level. Valid values:
	//
	// - CRITICAL: Critical.
	//
	// - WARNING: Warning.
	//
	// - INFO: Information.
	//
	// example:
	//
	// CRITICAL
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
	// The event detail parameters in JSON string format. The content varies depending on the event type.
	//
	// example:
	//
	// {}
	Param *string `json:"Param,omitempty" xml:"Param,omitempty"`
	// The ID of the resource associated with the event. The target resource varies depending on the event type.
	//
	// example:
	//
	// pi-0007l1j3pd3vpljjlpv3
	RelationId *string `json:"RelationId,omitempty" xml:"RelationId,omitempty"`
}

func (s DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) GoString() string {
	return s.String()
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) GetCode() *string {
	return s.Code
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) GetEventType() *string {
	return s.EventType
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) GetLevel() *string {
	return s.Level
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) GetParam() *string {
	return s.Param
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) GetRelationId() *string {
	return s.RelationId
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) SetCode(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents {
	s.Code = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) SetEventType(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents {
	s.EventType = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) SetLevel(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents {
	s.Level = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) SetParam(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents {
	s.Param = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) SetRelationId(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents {
	s.RelationId = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityEvents) Validate() error {
	return dara.Validate(s)
}

type DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityFailoverStrategy struct {
	// The custom user data of the ECS instance at the disaster recovery site, which must be Base64-encoded. This field is returned only for continuous replication disaster recovery (hdr_cdp).
	//
	// example:
	//
	// ZWNobyBoZWxsbyBlY3Mh
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityFailoverStrategy) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityFailoverStrategy) GoString() string {
	return s.String()
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityFailoverStrategy) GetUserData() *string {
	return s.UserData
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityFailoverStrategy) SetUserData(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityFailoverStrategy {
	s.UserData = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityFailoverStrategy) Validate() error {
	return dara.Validate(s)
}

type DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy struct {
	// The application consistency policy. This field is returned only for continuous replication disaster recovery (hdr_cdp).
	//
	// example:
	//
	// app
	AppConsistencyPolicy *string `json:"AppConsistencyPolicy,omitempty" xml:"AppConsistencyPolicy,omitempty"`
	// The consistency type. This field is returned only for continuous replication disaster recovery (hdr_cdp).
	//
	// example:
	//
	// crash
	ConsistentType *string `json:"ConsistentType,omitempty" xml:"ConsistentType,omitempty"`
	// The crash consistency policy. This field is returned only for continuous replication disaster recovery (hdr_cdp).
	//
	// example:
	//
	// crash
	CrashConsistencyPolicy *string `json:"CrashConsistencyPolicy,omitempty" xml:"CrashConsistencyPolicy,omitempty"`
}

func (s DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy) GoString() string {
	return s.String()
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy) GetAppConsistencyPolicy() *string {
	return s.AppConsistencyPolicy
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy) GetConsistentType() *string {
	return s.ConsistentType
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy) GetCrashConsistencyPolicy() *string {
	return s.CrashConsistencyPolicy
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy) SetAppConsistencyPolicy(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy {
	s.AppConsistencyPolicy = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy) SetConsistentType(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy {
	s.ConsistentType = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy) SetCrashConsistencyPolicy(v string) *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy {
	s.CrashConsistencyPolicy = &v
	return s
}

func (s *DescribeProtectionEntitiesResponseBodyProtectionEntitiesProtectionEntityReplicationStrategy) Validate() error {
	return dara.Validate(s)
}
