// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateOnlineDDLParamsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCleanStrategy(v string) *UpdateOnlineDDLParamsRequest
	GetCleanStrategy() *string
	SetCopyChunkMode(v string) *UpdateOnlineDDLParamsRequest
	GetCopyChunkMode() *string
	SetCopyChunkSize(v string) *UpdateOnlineDDLParamsRequest
	GetCopyChunkSize() *string
	SetCutoverFailRetryTimes(v string) *UpdateOnlineDDLParamsRequest
	GetCutoverFailRetryTimes() *string
	SetCutoverLockTimeSeconds(v string) *UpdateOnlineDDLParamsRequest
	GetCutoverLockTimeSeconds() *string
	SetCutoverWindowEndTime(v string) *UpdateOnlineDDLParamsRequest
	GetCutoverWindowEndTime() *string
	SetCutoverWindowStartTime(v string) *UpdateOnlineDDLParamsRequest
	GetCutoverWindowStartTime() *string
	SetJobDetailId(v string) *UpdateOnlineDDLParamsRequest
	GetJobDetailId() *string
	SetTid(v int64) *UpdateOnlineDDLParamsRequest
	GetTid() *int64
}

type UpdateOnlineDDLParamsRequest struct {
	// The cleanup strategy for the original table after table cutover is completed. Valid values:
	//
	// - DROP: Automatically deletes the invalidated original table.
	//
	// - MOVE: Moves the invalidated original table to the test database for manual cleanup.
	//
	// - NOTHING: Retains the invalidated original table in the original database for manual cleanup.
	//
	// example:
	//
	// DROP
	CleanStrategy *string `json:"CleanStrategy,omitempty" xml:"CleanStrategy,omitempty"`
	// The full copy strategy. Valid values:
	//
	// - AUTO: DMS dynamically adjusts the single copy size based on database performance. Do not specify CopyChunkSize at the same time.
	//
	// - RUNNING: Copies data at a specified fixed size. You must specify CopyChunkSize at the same time.
	//
	// example:
	//
	// RUNNING
	CopyChunkMode *string `json:"CopyChunkMode,omitempty" xml:"CopyChunkMode,omitempty"`
	// The number of rows for a single full copy. Pass this parameter as a string of an integer. Valid values: 1 to 60000. Set this parameter only when CopyChunkMode is set to RUNNING, and you must specify this parameter together with CopyChunkMode. A larger number of rows per copy usually shortens the full copy time but has a greater impact on your business.
	//
	// example:
	//
	// 1000
	CopyChunkSize *string `json:"CopyChunkSize,omitempty" xml:"CopyChunkSize,omitempty"`
	// The number of retries when table cutover fails. Pass this parameter as a string of an integer. Valid values: 1 to 30.
	//
	// example:
	//
	// 3
	CutoverFailRetryTimes *string `json:"CutoverFailRetryTimes,omitempty" xml:"CutoverFailRetryTimes,omitempty"`
	// The lock timeout period during table cutover, in seconds. Pass this parameter as a string of an integer. Valid values: 1 to 30.
	//
	// example:
	//
	// 2
	CutoverLockTimeSeconds *string `json:"CutoverLockTimeSeconds,omitempty" xml:"CutoverLockTimeSeconds,omitempty"`
	// The end time of the table cutover time window, in the HH:mm:ss format. You must specify this parameter together with CutoverWindowStartTime. The end time must be later than the start time by at least 30 minutes. Cross-day windows are not supported.
	//
	// example:
	//
	// 13:00:00
	CutoverWindowEndTime *string `json:"CutoverWindowEndTime,omitempty" xml:"CutoverWindowEndTime,omitempty"`
	// The start time of the table cutover time window, in the HH:mm:ss format. You must specify this parameter together with CutoverWindowEndTime. The end time must be later than the start time by at least 30 minutes. Cross-day windows are not supported. After the task meets the cutover conditions, the cutover is performed only within the specified window.
	//
	// example:
	//
	// 12:00:00
	CutoverWindowStartTime *string `json:"CutoverWindowStartTime,omitempty" xml:"CutoverWindowStartTime,omitempty"`
	// The task details ID of the lock-free structure change SQL statement. Pass this parameter as a numeric string. You can call ListDBTaskSQLJobDetail to obtain this parameter. This parameter is the same as the JobDetailId in GetOnlineDDLProgress.
	//
	// This parameter is required.
	//
	// example:
	//
	// 15***
	JobDetailId *string `json:"JobDetailId,omitempty" xml:"JobDetailId,omitempty"`
	// The DMS tenant ID. You can view the tenant information by clicking the avatar in the upper-right corner of the DMS console. If this parameter is not specified, the default tenant to which the current caller belongs is used.
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s UpdateOnlineDDLParamsRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateOnlineDDLParamsRequest) GoString() string {
	return s.String()
}

func (s *UpdateOnlineDDLParamsRequest) GetCleanStrategy() *string {
	return s.CleanStrategy
}

func (s *UpdateOnlineDDLParamsRequest) GetCopyChunkMode() *string {
	return s.CopyChunkMode
}

func (s *UpdateOnlineDDLParamsRequest) GetCopyChunkSize() *string {
	return s.CopyChunkSize
}

func (s *UpdateOnlineDDLParamsRequest) GetCutoverFailRetryTimes() *string {
	return s.CutoverFailRetryTimes
}

func (s *UpdateOnlineDDLParamsRequest) GetCutoverLockTimeSeconds() *string {
	return s.CutoverLockTimeSeconds
}

func (s *UpdateOnlineDDLParamsRequest) GetCutoverWindowEndTime() *string {
	return s.CutoverWindowEndTime
}

func (s *UpdateOnlineDDLParamsRequest) GetCutoverWindowStartTime() *string {
	return s.CutoverWindowStartTime
}

func (s *UpdateOnlineDDLParamsRequest) GetJobDetailId() *string {
	return s.JobDetailId
}

func (s *UpdateOnlineDDLParamsRequest) GetTid() *int64 {
	return s.Tid
}

func (s *UpdateOnlineDDLParamsRequest) SetCleanStrategy(v string) *UpdateOnlineDDLParamsRequest {
	s.CleanStrategy = &v
	return s
}

func (s *UpdateOnlineDDLParamsRequest) SetCopyChunkMode(v string) *UpdateOnlineDDLParamsRequest {
	s.CopyChunkMode = &v
	return s
}

func (s *UpdateOnlineDDLParamsRequest) SetCopyChunkSize(v string) *UpdateOnlineDDLParamsRequest {
	s.CopyChunkSize = &v
	return s
}

func (s *UpdateOnlineDDLParamsRequest) SetCutoverFailRetryTimes(v string) *UpdateOnlineDDLParamsRequest {
	s.CutoverFailRetryTimes = &v
	return s
}

func (s *UpdateOnlineDDLParamsRequest) SetCutoverLockTimeSeconds(v string) *UpdateOnlineDDLParamsRequest {
	s.CutoverLockTimeSeconds = &v
	return s
}

func (s *UpdateOnlineDDLParamsRequest) SetCutoverWindowEndTime(v string) *UpdateOnlineDDLParamsRequest {
	s.CutoverWindowEndTime = &v
	return s
}

func (s *UpdateOnlineDDLParamsRequest) SetCutoverWindowStartTime(v string) *UpdateOnlineDDLParamsRequest {
	s.CutoverWindowStartTime = &v
	return s
}

func (s *UpdateOnlineDDLParamsRequest) SetJobDetailId(v string) *UpdateOnlineDDLParamsRequest {
	s.JobDetailId = &v
	return s
}

func (s *UpdateOnlineDDLParamsRequest) SetTid(v int64) *UpdateOnlineDDLParamsRequest {
	s.Tid = &v
	return s
}

func (s *UpdateOnlineDDLParamsRequest) Validate() error {
	return dara.Validate(s)
}
