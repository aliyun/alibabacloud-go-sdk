// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionGroupsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeProtectionGroupsResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeProtectionGroupsResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeProtectionGroupsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeProtectionGroupsResponseBody
	GetPageSize() *int32
	SetProtectionGroups(v *DescribeProtectionGroupsResponseBodyProtectionGroups) *DescribeProtectionGroupsResponseBody
	GetProtectionGroups() *DescribeProtectionGroupsResponseBodyProtectionGroups
	SetRequestId(v string) *DescribeProtectionGroupsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeProtectionGroupsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *DescribeProtectionGroupsResponseBody
	GetTotalCount() *int64
}

type DescribeProtectionGroupsResponseBody struct {
	// The return code. A value of 200 indicates success. A numeric string indicates the corresponding error code upon failure.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned message. A value of successful indicates success. An error description indicates failure.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number of the current page in a paging query. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The Settings of the number of entries per page in a paging query. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The protection groups.
	ProtectionGroups *DescribeProtectionGroupsResponseBodyProtectionGroups `json:"ProtectionGroups,omitempty" xml:"ProtectionGroups,omitempty" type:"Struct"`
	// The ID of the request. The ID is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. If the value is false, the gateway maps the response to an API error based on the Code and Message parameters.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of records that meet the query conditions.
	//
	// example:
	//
	// 21
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeProtectionGroupsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionGroupsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeProtectionGroupsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeProtectionGroupsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeProtectionGroupsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeProtectionGroupsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeProtectionGroupsResponseBody) GetProtectionGroups() *DescribeProtectionGroupsResponseBodyProtectionGroups {
	return s.ProtectionGroups
}

func (s *DescribeProtectionGroupsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeProtectionGroupsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeProtectionGroupsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeProtectionGroupsResponseBody) SetCode(v string) *DescribeProtectionGroupsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBody) SetMessage(v string) *DescribeProtectionGroupsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBody) SetPageNumber(v int32) *DescribeProtectionGroupsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBody) SetPageSize(v int32) *DescribeProtectionGroupsResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBody) SetProtectionGroups(v *DescribeProtectionGroupsResponseBodyProtectionGroups) *DescribeProtectionGroupsResponseBody {
	s.ProtectionGroups = v
	return s
}

func (s *DescribeProtectionGroupsResponseBody) SetRequestId(v string) *DescribeProtectionGroupsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBody) SetSuccess(v bool) *DescribeProtectionGroupsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBody) SetTotalCount(v int64) *DescribeProtectionGroupsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBody) Validate() error {
	if s.ProtectionGroups != nil {
		if err := s.ProtectionGroups.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeProtectionGroupsResponseBodyProtectionGroups struct {
	// The list of protection groups.
	ProtectionGroup []*DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup `json:"ProtectionGroup,omitempty" xml:"ProtectionGroup,omitempty" type:"Repeated"`
}

func (s DescribeProtectionGroupsResponseBodyProtectionGroups) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionGroupsResponseBodyProtectionGroups) GoString() string {
	return s.String()
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroups) GetProtectionGroup() []*DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	return s.ProtectionGroup
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroups) SetProtectionGroup(v []*DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) *DescribeProtectionGroupsResponseBodyProtectionGroups {
	s.ProtectionGroup = v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroups) Validate() error {
	if s.ProtectionGroup != nil {
		for _, item := range s.ProtectionGroup {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup struct {
	// The list of active operations that can be executed on the site pair. CreateProtectionGroup is returned only when the site pair has secondary zone mappings, vSwitch mappings, and security group mappings. Otherwise, an empty array is returned.
	AllowActions []*string `json:"AllowActions,omitempty" xml:"AllowActions,omitempty" type:"Repeated"`
	// The creation time in ISO 8601 format.
	//
	// example:
	//
	// 2026-10-15T03:37:11Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The current replication direction. Valid values:
	//
	// - FORWARD: Forward replication.
	//
	// - REVERSED: Reverse replication.
	//
	// example:
	//
	// FORWARD
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The ID of the storage set at the production site.
	//
	// example:
	//
	// ss-000000000002
	DrStorageSetId *string `json:"DrStorageSetId,omitempty" xml:"DrStorageSetId,omitempty"`
	// The name of the storage set at the disaster recovery site.
	//
	// example:
	//
	// ssCluster2
	DrStorageSetName *string `json:"DrStorageSetName,omitempty" xml:"DrStorageSetName,omitempty"`
	// The ID of the drill group.
	//
	// example:
	//
	// dpg-000r5l3n9xnf953359fn
	DrillGroupId *string `json:"DrillGroupId,omitempty" xml:"DrillGroupId,omitempty"`
	// The error code returned when an exception occurs in the protection group. The error code is an i18n key. Tested values in the production environment include hdr.replicaGroup.ReplicaGroupInInvalidStatus and hdr.replicaGroup.ReplicaGroupNotExist.
	//
	// example:
	//
	// hdr.replicaGroup.ReplicaGroupInInvalidStatus
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The parameters attached to the error code in JSON string format. These parameters are used to fill placeholders in the error message.
	//
	// example:
	//
	// {"replicaGroupId":"pg-0007l1j3pd3vpljjlpv3","status":"invalid"}
	ErrorParams *string `json:"ErrorParams,omitempty" xml:"ErrorParams,omitempty"`
	// The list of events for the protection group. The events are stored as JSON strings in the database and deserialized upon output.
	Events []*DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents `json:"Events,omitempty" xml:"Events,omitempty" type:"Repeated"`
	// The progress of full replication as an integer percentage. Valid values: 0 to 100. This parameter is returned only when the protection group is in the full replication state.
	//
	// example:
	//
	// 90
	FullSyncProgress *int32 `json:"FullSyncProgress,omitempty" xml:"FullSyncProgress,omitempty"`
	// The estimated remaining time for full replication in seconds. Maximum value: 86400. This parameter is returned only when the protection group is in the full replication state.
	//
	// example:
	//
	// 22
	FullSyncRemainingTime *int64 `json:"FullSyncRemainingTime,omitempty" xml:"FullSyncRemainingTime,omitempty"`
	// The start time of full replication. The value is a UNIX timestamp in seconds (UTC). This parameter is returned only when the protection group is in the full replication state.
	//
	// example:
	//
	// 1680016800
	FullSyncStartTime *int64 `json:"FullSyncStartTime,omitempty" xml:"FullSyncStartTime,omitempty"`
	// The ID of the protection group.
	//
	// example:
	//
	// pg-0006k0i2oc2uokiikou2
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The actual recovery time objective (RTO) of the most recent failover or failback in seconds.
	//
	// example:
	//
	// 180
	LastRto *int32 `json:"LastRto,omitempty" xml:"LastRto,omitempty"`
	// The time of the latest recovery point. The value is a UNIX timestamp in seconds (UTC).
	//
	// example:
	//
	// 1788488333
	LatestRecoveryPoint *int64 `json:"LatestRecoveryPoint,omitempty" xml:"LatestRecoveryPoint,omitempty"`
	// The name of the protection group. The name must be 2 to 128 characters in length.
	//
	// example:
	//
	// PG-hkg-example
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The number of production instances added to the protection group.
	//
	// example:
	//
	// 1
	NumberOfEntities *int32 `json:"NumberOfEntities,omitempty" xml:"NumberOfEntities,omitempty"`
	// The zone ID of the production site.
	//
	// example:
	//
	// cn-hongkong-d
	PrimaryZoneId *string `json:"PrimaryZoneId,omitempty" xml:"PrimaryZoneId,omitempty"`
	// The ID of the storage set at the production site.
	//
	// example:
	//
	// ss-000000000001
	ProductStorageSetId *string `json:"ProductStorageSetId,omitempty" xml:"ProductStorageSetId,omitempty"`
	// The name of the storage set at the production site.
	//
	// example:
	//
	// ssCluster1
	ProductStorageSetName *string `json:"ProductStorageSetName,omitempty" xml:"ProductStorageSetName,omitempty"`
	// The actual current RPO of the protection group in seconds. Minimum value: 5.
	//
	// example:
	//
	// 300
	RealRpo *int64 `json:"RealRpo,omitempty" xml:"RealRpo,omitempty"`
	// The maximum replication bandwidth in Mbit/s. Valid values: 80 to 640. The value must be a multiple of 8. Default value: 640.
	//
	// example:
	//
	// 640
	ReplicaBandwidth *int64 `json:"ReplicaBandwidth,omitempty" xml:"ReplicaBandwidth,omitempty"`
	// Specifies whether replication is enabled. This parameter is derived from the status of the protection group. Valid values:
	//
	// - false: Replication is not enabled. The protection group is in the initial, addingEntities, addingEntitiesError, removingEntities, or removingEntitiesError state. You can call EnableReplicationForGroup to start replication.
	//
	// - true: Replication is enabled. The protection group is in other states, indicating that the replication relationship is established. This includes states such as starting replication, performing full replication, performing incremental replication, replication error, stopping replication, and states related to failover and reverse replication.
	//
	// example:
	//
	// true
	ReplicationEnabled *bool `json:"ReplicationEnabled,omitempty" xml:"ReplicationEnabled,omitempty"`
	// The expected recovery point objective (RPO) of the protection group in seconds. Valid values: 120 to 604800. Default value in the production environment: 900.
	//
	// example:
	//
	// 900
	Rpo *int64 `json:"Rpo,omitempty" xml:"Rpo,omitempty"`
	// The zone ID of the disaster recovery site.
	//
	// example:
	//
	// cn-hongkong-c
	SecondaryZoneId *string `json:"SecondaryZoneId,omitempty" xml:"SecondaryZoneId,omitempty"`
	// The site pair ID.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// The status of the protection group. Valid values:
	//
	// - initial: Initializing.
	//
	// - addingEntities: Adding instances.
	//
	// - addingEntitiesError: Failed to add instances.
	//
	// - removingEntities: Removing instances.
	//
	// - removingEntitiesError: Failed to remove instances.
	//
	// - enableReplicating: Starting replication.
	//
	// - enableReplicatingError: Failed to start replication.
	//
	// - disableReplicating: Stopping replication.
	//
	// - disableReplicatingError: Failed to stop replication.
	//
	// - fullReplicating: Performing full replication.
	//
	// - replicating: Performing incremental replication.
	//
	// - replicatingError: Replication error.
	//
	// - failovering: Performing failover.
	//
	// - failoverError: Failover error.
	//
	// - failovered: Failover completed.
	//
	// - committing: Confirming failover.
	//
	// - commitError: Failover confirmation error.
	//
	// - committed: Failover confirmation completed.
	//
	// - reversedRegistering: Performing reverse registration (continuous replication only).
	//
	// - reversedRegistered: Reverse registration completed (continuous replication only).
	//
	// - reversedRegisterError: Reverse registration error (continuous replication only).
	//
	// - reversedFullReplicating: Performing reverse full replication.
	//
	// - reversedReplicatingError: Reverse replication error.
	//
	// - reversedReplicating: Performing reverse incremental replication.
	//
	// - reversedEnableReplicating: Starting reverse replication.
	//
	// - reversedEnableReplicatingError: Failed to start reverse replication.
	//
	// - reversedDisableReplicating: Stopping reverse replication.
	//
	// - reversedDisableReplicatingError: Failed to stop reverse replication.
	//
	// - failbacking: Performing failback.
	//
	// - failbacked: Failback completed.
	//
	// - failbackError: Failback failed.
	//
	// example:
	//
	// initial
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the task. This parameter is returned when a task is being executed for the protection group. If no task is being executed, this parameter is empty.
	//
	// example:
	//
	// t-000kyewg2qg82ywwy28g
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The total number of target instances created on the disaster recovery side for the protection group.
	//
	// example:
	//
	// 1
	TotalTargetInstances *int32 `json:"TotalTargetInstances,omitempty" xml:"TotalTargetInstances,omitempty"`
}

func (s DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GoString() string {
	return s.String()
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetAllowActions() []*string {
	return s.AllowActions
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetDirection() *string {
	return s.Direction
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetDrStorageSetId() *string {
	return s.DrStorageSetId
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetDrStorageSetName() *string {
	return s.DrStorageSetName
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetDrillGroupId() *string {
	return s.DrillGroupId
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetErrorParams() *string {
	return s.ErrorParams
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetEvents() []*DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents {
	return s.Events
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetFullSyncProgress() *int32 {
	return s.FullSyncProgress
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetFullSyncRemainingTime() *int64 {
	return s.FullSyncRemainingTime
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetFullSyncStartTime() *int64 {
	return s.FullSyncStartTime
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetGroupId() *string {
	return s.GroupId
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetLastRto() *int32 {
	return s.LastRto
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetLatestRecoveryPoint() *int64 {
	return s.LatestRecoveryPoint
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetName() *string {
	return s.Name
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetNumberOfEntities() *int32 {
	return s.NumberOfEntities
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetPrimaryZoneId() *string {
	return s.PrimaryZoneId
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetProductStorageSetId() *string {
	return s.ProductStorageSetId
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetProductStorageSetName() *string {
	return s.ProductStorageSetName
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetRealRpo() *int64 {
	return s.RealRpo
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetReplicaBandwidth() *int64 {
	return s.ReplicaBandwidth
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetReplicationEnabled() *bool {
	return s.ReplicationEnabled
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetRpo() *int64 {
	return s.Rpo
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetSecondaryZoneId() *string {
	return s.SecondaryZoneId
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetStatus() *string {
	return s.Status
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) GetTotalTargetInstances() *int32 {
	return s.TotalTargetInstances
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetAllowActions(v []*string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.AllowActions = v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetCreateTime(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.CreateTime = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetDirection(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.Direction = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetDrStorageSetId(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.DrStorageSetId = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetDrStorageSetName(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.DrStorageSetName = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetDrillGroupId(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.DrillGroupId = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetErrorCode(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.ErrorCode = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetErrorParams(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.ErrorParams = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetEvents(v []*DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.Events = v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetFullSyncProgress(v int32) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.FullSyncProgress = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetFullSyncRemainingTime(v int64) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.FullSyncRemainingTime = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetFullSyncStartTime(v int64) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.FullSyncStartTime = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetGroupId(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.GroupId = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetLastRto(v int32) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.LastRto = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetLatestRecoveryPoint(v int64) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.LatestRecoveryPoint = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetName(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.Name = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetNumberOfEntities(v int32) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.NumberOfEntities = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetPrimaryZoneId(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.PrimaryZoneId = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetProductStorageSetId(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.ProductStorageSetId = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetProductStorageSetName(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.ProductStorageSetName = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetRealRpo(v int64) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.RealRpo = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetReplicaBandwidth(v int64) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.ReplicaBandwidth = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetReplicationEnabled(v bool) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.ReplicationEnabled = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetRpo(v int64) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.Rpo = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetSecondaryZoneId(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.SecondaryZoneId = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetSitePairId(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.SitePairId = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetStatus(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.Status = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetTaskId(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.TaskId = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) SetTotalTargetInstances(v int32) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup {
	s.TotalTargetInstances = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroup) Validate() error {
	if s.Events != nil {
		for _, item := range s.Events {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents struct {
	// The return code. A value of 200 indicates success. A numeric string indicates the corresponding error code upon failure.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The event type. Valid values: ALARM, SET_IMAGE_ID, SET_INSTANCE_TYPE, RECEIVE_META_DATA, and SET_USER_AKSK.
	//
	// example:
	//
	// ALARM
	EventType *string `json:"EventType,omitempty" xml:"EventType,omitempty"`
	// The level of the event. Valid values:
	//
	// - CRITICAL: Critical.
	//
	// - WARNING: Warning.
	//
	// - INFO: Info.
	//
	// example:
	//
	// CRITICAL
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
	// The event detail parameters in JSON string format.
	//
	// example:
	//
	// {}
	Param *string `json:"Param,omitempty" xml:"Param,omitempty"`
	// The ID of the associated resource.
	//
	// example:
	//
	// pg-0000000000001
	RelationId *string `json:"RelationId,omitempty" xml:"RelationId,omitempty"`
}

func (s DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) GoString() string {
	return s.String()
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) GetCode() *string {
	return s.Code
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) GetEventType() *string {
	return s.EventType
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) GetLevel() *string {
	return s.Level
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) GetParam() *string {
	return s.Param
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) GetRelationId() *string {
	return s.RelationId
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) SetCode(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents {
	s.Code = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) SetEventType(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents {
	s.EventType = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) SetLevel(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents {
	s.Level = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) SetParam(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents {
	s.Param = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) SetRelationId(v string) *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents {
	s.RelationId = &v
	return s
}

func (s *DescribeProtectionGroupsResponseBodyProtectionGroupsProtectionGroupEvents) Validate() error {
	return dara.Validate(s)
}
