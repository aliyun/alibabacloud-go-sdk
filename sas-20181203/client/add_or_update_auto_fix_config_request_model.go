// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddOrUpdateAutoFixConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAllUuid(v int32) *AddOrUpdateAutoFixConfigRequest
	GetAllUuid() *int32
	SetClientToken(v string) *AddOrUpdateAutoFixConfigRequest
	GetClientToken() *string
	SetConfigId(v string) *AddOrUpdateAutoFixConfigRequest
	GetConfigId() *string
	SetEnable(v int32) *AddOrUpdateAutoFixConfigRequest
	GetEnable() *int32
	SetNecessity(v string) *AddOrUpdateAutoFixConfigRequest
	GetNecessity() *string
	SetNeedSnapshot(v int32) *AddOrUpdateAutoFixConfigRequest
	GetNeedSnapshot() *int32
	SetPeriodUnit(v string) *AddOrUpdateAutoFixConfigRequest
	GetPeriodUnit() *string
	SetRules(v string) *AddOrUpdateAutoFixConfigRequest
	GetRules() *string
	SetSnapshotName(v string) *AddOrUpdateAutoFixConfigRequest
	GetSnapshotName() *string
	SetSnapshotTime(v int32) *AddOrUpdateAutoFixConfigRequest
	GetSnapshotTime() *int32
	SetStartTime(v int64) *AddOrUpdateAutoFixConfigRequest
	GetStartTime() *int64
	SetTargetEndTime(v int32) *AddOrUpdateAutoFixConfigRequest
	GetTargetEndTime() *int32
	SetTargetStartTime(v int32) *AddOrUpdateAutoFixConfigRequest
	GetTargetStartTime() *int32
	SetType(v string) *AddOrUpdateAutoFixConfigRequest
	GetType() *string
}

type AddOrUpdateAutoFixConfigRequest struct {
	// Specifies whether the configuration applies to all assets. Valid values:
	//
	// - **0**: No. The configuration applies only to the assets specified by Uuids.
	//
	// - **1**: Yes.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	AllUuid *int32 `json:"AllUuid,omitempty" xml:"AllUuid,omitempty"`
	// The idempotency parameter.
	//
	// example:
	//
	// 02fb3da4-130e-11e9-8e44-0016e04115b
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The ID of the automatic fix configuration.
	//
	// example:
	//
	// 12345
	ConfigId *string `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
	// Specifies whether the automatic fix configuration is enabled. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Enable *int32 `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The priority levels of the vulnerabilities to be fixed. Separate multiple levels with commas (,). Valid values:
	//
	// - **asap**: High priority.
	//
	// - **later**: Medium priority.
	//
	// - **nntf**: Low priority.
	//
	// example:
	//
	// asap,later,nntf
	Necessity *string `json:"Necessity,omitempty" xml:"Necessity,omitempty"`
	// Specifies whether to create a snapshot before the fix. Valid values:
	//
	// - **0**: Do not create a snapshot.
	//
	// - **1**: Create a snapshot.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	NeedSnapshot *int32 `json:"NeedSnapshot,omitempty" xml:"NeedSnapshot,omitempty"`
	// The unit of the fix cycle. Valid values:
	//
	// - **day**: Day.
	//
	// - **week**: Week. Default value: day.
	//
	// example:
	//
	// day
	PeriodUnit *string `json:"PeriodUnit,omitempty" xml:"PeriodUnit,omitempty"`
	// The list of vulnerability rules for automatic fixes. The value is a JSON string. Array elements include type (vulnerability type) and name (vulnerability name).
	//
	// example:
	//
	// [{"type":"cve","name":"anolisos:8.4:ANSA-2022:0001"}]
	Rules *string `json:"Rules,omitempty" xml:"Rules,omitempty"`
	// The name of the snapshot to be created when the fix operation is executed.
	//
	// example:
	//
	// sas_fix_2024-12-04
	SnapshotName *string `json:"SnapshotName,omitempty" xml:"SnapshotName,omitempty"`
	// The retention period of the snapshot created before the fix. Unit: days.
	//
	// example:
	//
	// 7
	SnapshotTime *int32 `json:"SnapshotTime,omitempty" xml:"SnapshotTime,omitempty"`
	// The start time of the automatic fix task. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1657244824669
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The end hour of the daily execution window for the fix task. Valid values: 0 to 24. Default value: 24. Unit: hours.
	//
	// example:
	//
	// 24
	TargetEndTime *int32 `json:"TargetEndTime,omitempty" xml:"TargetEndTime,omitempty"`
	// The start hour of the daily execution window for the fix task. Valid values: 0 to 24. Default value: 0.
	//
	// example:
	//
	// 0
	TargetStartTime *int32 `json:"TargetStartTime,omitempty" xml:"TargetStartTime,omitempty"`
	// The type of the automatic fix task. Valid values:
	//
	// - **cron**: Periodic task.
	//
	// - **once**: One-time task.
	//
	// example:
	//
	// cron
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s AddOrUpdateAutoFixConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s AddOrUpdateAutoFixConfigRequest) GoString() string {
	return s.String()
}

func (s *AddOrUpdateAutoFixConfigRequest) GetAllUuid() *int32 {
	return s.AllUuid
}

func (s *AddOrUpdateAutoFixConfigRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AddOrUpdateAutoFixConfigRequest) GetConfigId() *string {
	return s.ConfigId
}

func (s *AddOrUpdateAutoFixConfigRequest) GetEnable() *int32 {
	return s.Enable
}

func (s *AddOrUpdateAutoFixConfigRequest) GetNecessity() *string {
	return s.Necessity
}

func (s *AddOrUpdateAutoFixConfigRequest) GetNeedSnapshot() *int32 {
	return s.NeedSnapshot
}

func (s *AddOrUpdateAutoFixConfigRequest) GetPeriodUnit() *string {
	return s.PeriodUnit
}

func (s *AddOrUpdateAutoFixConfigRequest) GetRules() *string {
	return s.Rules
}

func (s *AddOrUpdateAutoFixConfigRequest) GetSnapshotName() *string {
	return s.SnapshotName
}

func (s *AddOrUpdateAutoFixConfigRequest) GetSnapshotTime() *int32 {
	return s.SnapshotTime
}

func (s *AddOrUpdateAutoFixConfigRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *AddOrUpdateAutoFixConfigRequest) GetTargetEndTime() *int32 {
	return s.TargetEndTime
}

func (s *AddOrUpdateAutoFixConfigRequest) GetTargetStartTime() *int32 {
	return s.TargetStartTime
}

func (s *AddOrUpdateAutoFixConfigRequest) GetType() *string {
	return s.Type
}

func (s *AddOrUpdateAutoFixConfigRequest) SetAllUuid(v int32) *AddOrUpdateAutoFixConfigRequest {
	s.AllUuid = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) SetClientToken(v string) *AddOrUpdateAutoFixConfigRequest {
	s.ClientToken = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) SetConfigId(v string) *AddOrUpdateAutoFixConfigRequest {
	s.ConfigId = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) SetEnable(v int32) *AddOrUpdateAutoFixConfigRequest {
	s.Enable = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) SetNecessity(v string) *AddOrUpdateAutoFixConfigRequest {
	s.Necessity = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) SetNeedSnapshot(v int32) *AddOrUpdateAutoFixConfigRequest {
	s.NeedSnapshot = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) SetPeriodUnit(v string) *AddOrUpdateAutoFixConfigRequest {
	s.PeriodUnit = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) SetRules(v string) *AddOrUpdateAutoFixConfigRequest {
	s.Rules = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) SetSnapshotName(v string) *AddOrUpdateAutoFixConfigRequest {
	s.SnapshotName = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) SetSnapshotTime(v int32) *AddOrUpdateAutoFixConfigRequest {
	s.SnapshotTime = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) SetStartTime(v int64) *AddOrUpdateAutoFixConfigRequest {
	s.StartTime = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) SetTargetEndTime(v int32) *AddOrUpdateAutoFixConfigRequest {
	s.TargetEndTime = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) SetTargetStartTime(v int32) *AddOrUpdateAutoFixConfigRequest {
	s.TargetStartTime = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) SetType(v string) *AddOrUpdateAutoFixConfigRequest {
	s.Type = &v
	return s
}

func (s *AddOrUpdateAutoFixConfigRequest) Validate() error {
	return dara.Validate(s)
}
