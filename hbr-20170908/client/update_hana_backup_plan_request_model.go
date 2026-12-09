// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateHanaBackupPlanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackupPrefix(v string) *UpdateHanaBackupPlanRequest
	GetBackupPrefix() *string
	SetClusterId(v string) *UpdateHanaBackupPlanRequest
	GetClusterId() *string
	SetPlanId(v string) *UpdateHanaBackupPlanRequest
	GetPlanId() *string
	SetPlanName(v string) *UpdateHanaBackupPlanRequest
	GetPlanName() *string
	SetResourceGroupId(v string) *UpdateHanaBackupPlanRequest
	GetResourceGroupId() *string
	SetSchedule(v string) *UpdateHanaBackupPlanRequest
	GetSchedule() *string
	SetVaultId(v string) *UpdateHanaBackupPlanRequest
	GetVaultId() *string
}

type UpdateHanaBackupPlanRequest struct {
	// The backup prefix.
	//
	// example:
	//
	// COMPLETE_DATA_BACKUP
	BackupPrefix *string `json:"BackupPrefix,omitempty" xml:"BackupPrefix,omitempty"`
	// The SAP HANA instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cl-0005dhe******f38
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The ID of the backup plan.
	//
	// This parameter is required.
	//
	// example:
	//
	// pl-000br3cm4dqvmtph7cul
	PlanId *string `json:"PlanId,omitempty" xml:"PlanId,omitempty"`
	// The name of the backup plan.
	//
	// example:
	//
	// plan-20211109-162411
	PlanName *string `json:"PlanName,omitempty" xml:"PlanName,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmze36euddwjq
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The backup policy. Valid format: `I|{startTime}|{interval}`. This format specifies that a backup job is executed at an interval of {interval} starting from {startTime}. Missed backup jobs are not compensated. If the previous backup job is not completed, the next backup job is not triggered. For example, `I|1631685600|P1D` specifies that a backup is performed every day starting from 14:00:00 on September 15, 2021.
	//
	// 	- startTime: the start time of the backup. The value is a UNIX timestamp in seconds.
	//
	// 	- interval: the ISO 8601 time interval. For example, PT1H specifies an interval of one hour, and P1D specifies an interval of one day.
	//
	// example:
	//
	// I|1602673264|P1D
	Schedule *string `json:"Schedule,omitempty" xml:"Schedule,omitempty"`
	// The ID of the backup vault.
	//
	// This parameter is required.
	//
	// example:
	//
	// v-0000rcw******5c6
	VaultId *string `json:"VaultId,omitempty" xml:"VaultId,omitempty"`
}

func (s UpdateHanaBackupPlanRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateHanaBackupPlanRequest) GoString() string {
	return s.String()
}

func (s *UpdateHanaBackupPlanRequest) GetBackupPrefix() *string {
	return s.BackupPrefix
}

func (s *UpdateHanaBackupPlanRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *UpdateHanaBackupPlanRequest) GetPlanId() *string {
	return s.PlanId
}

func (s *UpdateHanaBackupPlanRequest) GetPlanName() *string {
	return s.PlanName
}

func (s *UpdateHanaBackupPlanRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *UpdateHanaBackupPlanRequest) GetSchedule() *string {
	return s.Schedule
}

func (s *UpdateHanaBackupPlanRequest) GetVaultId() *string {
	return s.VaultId
}

func (s *UpdateHanaBackupPlanRequest) SetBackupPrefix(v string) *UpdateHanaBackupPlanRequest {
	s.BackupPrefix = &v
	return s
}

func (s *UpdateHanaBackupPlanRequest) SetClusterId(v string) *UpdateHanaBackupPlanRequest {
	s.ClusterId = &v
	return s
}

func (s *UpdateHanaBackupPlanRequest) SetPlanId(v string) *UpdateHanaBackupPlanRequest {
	s.PlanId = &v
	return s
}

func (s *UpdateHanaBackupPlanRequest) SetPlanName(v string) *UpdateHanaBackupPlanRequest {
	s.PlanName = &v
	return s
}

func (s *UpdateHanaBackupPlanRequest) SetResourceGroupId(v string) *UpdateHanaBackupPlanRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *UpdateHanaBackupPlanRequest) SetSchedule(v string) *UpdateHanaBackupPlanRequest {
	s.Schedule = &v
	return s
}

func (s *UpdateHanaBackupPlanRequest) SetVaultId(v string) *UpdateHanaBackupPlanRequest {
	s.VaultId = &v
	return s
}

func (s *UpdateHanaBackupPlanRequest) Validate() error {
	return dara.Validate(s)
}
