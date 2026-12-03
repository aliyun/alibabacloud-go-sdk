// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOperationHistoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v int64) *ListOperationHistoryRequest
	GetEndTime() *int64
	SetInstanceId(v string) *ListOperationHistoryRequest
	GetInstanceId() *string
	SetOperationId(v string) *ListOperationHistoryRequest
	GetOperationId() *string
	SetOperationStatus(v string) *ListOperationHistoryRequest
	GetOperationStatus() *string
	SetOperationType(v string) *ListOperationHistoryRequest
	GetOperationType() *string
	SetPageNumber(v int32) *ListOperationHistoryRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListOperationHistoryRequest
	GetPageSize() *int32
	SetStartTime(v int64) *ListOperationHistoryRequest
	GetStartTime() *int64
}

type ListOperationHistoryRequest struct {
	// The end time of the operation. The time is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1742179008000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// c-b25e21e24388****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The operation ID.
	//
	// example:
	//
	// op-f49743caa809****
	OperationId *string `json:"OperationId,omitempty" xml:"OperationId,omitempty"`
	// The operation status. Valid values:
	//
	// - COMPLETED: completed
	//
	// - TERMINATED: terminated
	//
	// - HUMAN_PROCESSING: pending manual processing
	//
	// example:
	//
	// COMPLETED
	OperationStatus *string `json:"OperationStatus,omitempty" xml:"OperationStatus,omitempty"`
	// The operation type. Valid values:
	//
	// - trial_to_official: upgrade from the trial edition to the standard edition
	//
	// - upgrade_version: version upgrade
	//
	// - update_configuration: configuration update
	//
	// - update_public_network_status: update the public network status
	//
	// - create_cluster: create a cluster
	//
	// - delete_cluster: delete a cluster
	//
	// - disable_cluster: stop a cluster
	//
	// - enable_cluster: recover a cluster
	//
	// - restart_cluster: restart a cluster
	//
	// - migrate_cluster: migrate a cluster
	//
	// - renew_cluster: cluster renewal
	//
	// - modify_charge_type: change the billing method
	//
	// - UPGRADE: upgrade a cluster
	//
	// - DOWNGRADE: downgrade a cluster
	//
	// - create_node_group: create a node group
	//
	// - delete_node_group: delete a node group
	//
	// - disable_node_group: stop a node group
	//
	// - enable_node_group: recover a node group
	//
	// - sre_operation: perform O&M on a cluster
	//
	// - resource_change: resource change
	//
	// - disable_postpaid_resource: disable pay-as-you-go resources
	//
	// - enable_postpaid_resource: recover pay-as-you-go resources
	//
	// - restart_node_group: restart a compute group
	//
	// - enable_ha_cluster: enable high availability (HA) for a cluster to keep it active
	//
	// - restart_node: restart a node
	//
	// - backup: data backup
	//
	// - delete_backup: delete a data backup
	//
	// - cancel_backup_task: cancel a data backup task
	//
	// - modify_timezone: change the system time zone
	//
	// - restore: recover data
	//
	// - switch_az: switch the primary and secondary active zones
	//
	// - rollback_upgrade_version: roll back a version upgrade
	//
	// - scale_out_fe: scale out FE nodes
	//
	// - scale_in_fe: scale in FE nodes
	//
	// - upgrade_fe_cu: upgrade FE CU specifications
	//
	// - downgrade_fe_cu: decrease the quota of FE CU specifications
	//
	// - increase_fe_disk_size: increase the FE disk size
	//
	// - decrease_fe_disk_size: decrease the FE disk size
	//
	// - increase_fe_disk_number: increase the number of FE disks
	//
	// - decrease_fe_disk_number: decrease the number of FE disks
	//
	// - upgrade_fe_disk_performance_level: upgrade the FE disk performance level (PL)
	//
	// - downgrade_fe_disk_performance_level: decrease the quota of the FE disk performance level (PL)
	//
	// - create_agent: create an agent
	//
	// - upgrade_agent_cu: upgrade agent CU specifications
	//
	// - scale_out_be: scale out BE nodes
	//
	// - scale_in_be: scale in BE nodes
	//
	// - upgrade_be_cu: upgrade BE CU specifications
	//
	// - downgrade_be_cu: decrease the quota of BE CU specifications
	//
	// - increase_be_disk_size: increase the BE disk size
	//
	// - decrease_be_disk_size: decrease the BE disk size
	//
	// - increase_be_disk_number: increase the number of BE disks
	//
	// - decrease_be_disk_number: decrease the number of BE disks
	//
	// - upgrade_be_disk_performance_level: upgrade the BE disk performance level (PL)
	//
	// - downgrade_be_disk_performance_level: decrease the quota of the BE disk performance level (PL)
	//
	// - upgrade_be_spec_type: upgrade the BE specification type
	//
	// - downgrade_be_spec_type: decrease the quota of the BE specification type
	//
	// - scale_out_cn: scale out CN nodes
	//
	// - scale_in_cn: scale in CN nodes
	//
	// - upgrade_cn_cu: upgrade CN CU specifications
	//
	// - downgrade_cn_cu: decrease the quota of CN CU specifications
	//
	// - increase_cn_disk_size: increase the CN disk size
	//
	// - decrease_cn_disk_size: decrease the CN disk size
	//
	// - increase_cn_disk_number: increase the number of CN disks
	//
	// - decrease_cn_disk_number: decrease the number of CN disks
	//
	// - upgrade_cn_disk_performance: upgrade the CN disk performance level (PL)
	//
	// - downgrade_cn_disk_performance: decrease the quota of the CN disk performance level (PL)
	//
	// - upgrade_cn_spec_type: upgrade the CN specification type
	//
	// - downgrade_cn_spec_type: decrease the quota of the CN specification type
	//
	// - elastic_scale_out_cn: elastically scale out CN nodes
	//
	// - elastic_scale_in_cn: elastically scale in CN nodes
	//
	// example:
	//
	// update_configuration
	OperationType *string `json:"OperationType,omitempty" xml:"OperationType,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page in a paging query. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The start time of the operation. The time is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1742179008000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s ListOperationHistoryRequest) String() string {
	return dara.Prettify(s)
}

func (s ListOperationHistoryRequest) GoString() string {
	return s.String()
}

func (s *ListOperationHistoryRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListOperationHistoryRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListOperationHistoryRequest) GetOperationId() *string {
	return s.OperationId
}

func (s *ListOperationHistoryRequest) GetOperationStatus() *string {
	return s.OperationStatus
}

func (s *ListOperationHistoryRequest) GetOperationType() *string {
	return s.OperationType
}

func (s *ListOperationHistoryRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListOperationHistoryRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListOperationHistoryRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListOperationHistoryRequest) SetEndTime(v int64) *ListOperationHistoryRequest {
	s.EndTime = &v
	return s
}

func (s *ListOperationHistoryRequest) SetInstanceId(v string) *ListOperationHistoryRequest {
	s.InstanceId = &v
	return s
}

func (s *ListOperationHistoryRequest) SetOperationId(v string) *ListOperationHistoryRequest {
	s.OperationId = &v
	return s
}

func (s *ListOperationHistoryRequest) SetOperationStatus(v string) *ListOperationHistoryRequest {
	s.OperationStatus = &v
	return s
}

func (s *ListOperationHistoryRequest) SetOperationType(v string) *ListOperationHistoryRequest {
	s.OperationType = &v
	return s
}

func (s *ListOperationHistoryRequest) SetPageNumber(v int32) *ListOperationHistoryRequest {
	s.PageNumber = &v
	return s
}

func (s *ListOperationHistoryRequest) SetPageSize(v int32) *ListOperationHistoryRequest {
	s.PageSize = &v
	return s
}

func (s *ListOperationHistoryRequest) SetStartTime(v int64) *ListOperationHistoryRequest {
	s.StartTime = &v
	return s
}

func (s *ListOperationHistoryRequest) Validate() error {
	return dara.Validate(s)
}
