// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUniRestorePlanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDatabase(v string) *CreateUniRestorePlanRequest
	GetDatabase() *string
	SetInstanceUuid(v string) *CreateUniRestorePlanRequest
	GetInstanceUuid() *string
	SetPolicyId(v int64) *CreateUniRestorePlanRequest
	GetPolicyId() *int64
	SetResetScn(v string) *CreateUniRestorePlanRequest
	GetResetScn() *string
	SetResetTime(v string) *CreateUniRestorePlanRequest
	GetResetTime() *string
	SetResourceDirectoryAccountId(v int64) *CreateUniRestorePlanRequest
	GetResourceDirectoryAccountId() *int64
	SetRestoreInfo(v string) *CreateUniRestorePlanRequest
	GetRestoreInfo() *string
	SetTimePoint(v int64) *CreateUniRestorePlanRequest
	GetTimePoint() *int64
}

type CreateUniRestorePlanRequest struct {
	// The name of the database.
	//
	// example:
	//
	// qtc
	Database *string `json:"Database,omitempty" xml:"Database,omitempty"`
	// The unique identifier of the database backup client on the target server for restoration.
	//
	// > You can call the [DescribeUniBackupDatabase](~~DescribeUniBackupDatabase~~) operation to obtain this parameter.
	//
	// example:
	//
	// ac457b30598d11ed800000163e02****
	InstanceUuid *string `json:"InstanceUuid,omitempty" xml:"InstanceUuid,omitempty"`
	// The ID of the database anti-ransomware backup policy.
	//
	// > You can call the [DescribeUniBackupPolicies](~~DescribeUniBackupPolicies~~) operation to obtain this parameter.
	//
	// Before you call this operation, complete the following steps in sequence:
	//
	// 1. Install the Security Center agent on the ECS instance and deploy a MySQL, Oracle, or MSSQL database.
	//
	// 2. Call the StartDiscoverDatabaseTask operation to discover the database.
	//
	// 3. Call the CreateUniBackupPolicy operation to create a backup policy and obtain the PolicyId.
	//
	// 4. Wait for the policy to complete at least one successful backup.
	//
	// Dependency sequence: Database and agent preparation → Database discovery → Backup policy creation → Successful backup → Restoration plan creation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	PolicyId *int64 `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The **reset_scn*	- value of the selected record in the queried restorable points in time for an Oracle database backup.
	//
	// > You can call the [DescribeUniRecoverableList](~~DescribeUniRecoverableList~~) operation to obtain this parameter.
	//
	// example:
	//
	// 925702.0
	ResetScn *string `json:"ResetScn,omitempty" xml:"ResetScn,omitempty"`
	// The **reset_time*	- value of the selected record in the queried restorable points in time for an Oracle database backup.
	//
	// > You can call the [DescribeUniRecoverableList](~~DescribeUniRecoverableList~~) operation to obtain this parameter. The format is YYYY-MM-DD HH:mm:ss.
	//
	// example:
	//
	// 2022-10-29 01:06:24
	ResetTime *string `json:"ResetTime,omitempty" xml:"ResetTime,omitempty"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The database restoration information when the restored database type is MSSQL. The value is a JSON string that contains the following fields:
	//
	// - **name**: The name of the database.
	//
	// - **files**: The path of the database files.
	//
	// > You can call the [DescribeUniRecoverableList](~~DescribeUniRecoverableList~~) operation to obtain this parameter.
	//
	// example:
	//
	// {"files": {"qtc":"F:\\database\\qtc.mdf","qtc_log":"F:\\database\\qtc_0.ldf"},
	//
	// "name":"qtc"}
	RestoreInfo *string `json:"RestoreInfo,omitempty" xml:"RestoreInfo,omitempty"`
	// The restoration point in time.
	//
	// > You can call the [DescribeRestorePlans](~~DescribeRestorePlans~~) operation to obtain this parameter. The value is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1656957664000
	TimePoint *int64 `json:"TimePoint,omitempty" xml:"TimePoint,omitempty"`
}

func (s CreateUniRestorePlanRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateUniRestorePlanRequest) GoString() string {
	return s.String()
}

func (s *CreateUniRestorePlanRequest) GetDatabase() *string {
	return s.Database
}

func (s *CreateUniRestorePlanRequest) GetInstanceUuid() *string {
	return s.InstanceUuid
}

func (s *CreateUniRestorePlanRequest) GetPolicyId() *int64 {
	return s.PolicyId
}

func (s *CreateUniRestorePlanRequest) GetResetScn() *string {
	return s.ResetScn
}

func (s *CreateUniRestorePlanRequest) GetResetTime() *string {
	return s.ResetTime
}

func (s *CreateUniRestorePlanRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateUniRestorePlanRequest) GetRestoreInfo() *string {
	return s.RestoreInfo
}

func (s *CreateUniRestorePlanRequest) GetTimePoint() *int64 {
	return s.TimePoint
}

func (s *CreateUniRestorePlanRequest) SetDatabase(v string) *CreateUniRestorePlanRequest {
	s.Database = &v
	return s
}

func (s *CreateUniRestorePlanRequest) SetInstanceUuid(v string) *CreateUniRestorePlanRequest {
	s.InstanceUuid = &v
	return s
}

func (s *CreateUniRestorePlanRequest) SetPolicyId(v int64) *CreateUniRestorePlanRequest {
	s.PolicyId = &v
	return s
}

func (s *CreateUniRestorePlanRequest) SetResetScn(v string) *CreateUniRestorePlanRequest {
	s.ResetScn = &v
	return s
}

func (s *CreateUniRestorePlanRequest) SetResetTime(v string) *CreateUniRestorePlanRequest {
	s.ResetTime = &v
	return s
}

func (s *CreateUniRestorePlanRequest) SetResourceDirectoryAccountId(v int64) *CreateUniRestorePlanRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateUniRestorePlanRequest) SetRestoreInfo(v string) *CreateUniRestorePlanRequest {
	s.RestoreInfo = &v
	return s
}

func (s *CreateUniRestorePlanRequest) SetTimePoint(v int64) *CreateUniRestorePlanRequest {
	s.TimePoint = &v
	return s
}

func (s *CreateUniRestorePlanRequest) Validate() error {
	return dara.Validate(s)
}
