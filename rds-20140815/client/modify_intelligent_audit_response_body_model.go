// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyIntelligentAuditResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAuditRetentionDays(v int32) *ModifyIntelligentAuditResponseBody
	GetAuditRetentionDays() *int32
	SetAuditStatus(v string) *ModifyIntelligentAuditResponseBody
	GetAuditStatus() *string
	SetDBInstanceName(v string) *ModifyIntelligentAuditResponseBody
	GetDBInstanceName() *string
	SetKeepOldAudit(v bool) *ModifyIntelligentAuditResponseBody
	GetKeepOldAudit() *bool
	SetRequestId(v string) *ModifyIntelligentAuditResponseBody
	GetRequestId() *string
	SetTaskId(v int64) *ModifyIntelligentAuditResponseBody
	GetTaskId() *int64
}

type ModifyIntelligentAuditResponseBody struct {
	// The number of days for which audit details are retained.
	//
	// example:
	//
	// 7
	AuditRetentionDays *int32 `json:"AuditRetentionDays,omitempty" xml:"AuditRetentionDays,omitempty"`
	// The status of the SQL analysis task. After the current API operation delivers an asynchronous task, PENDING is returned.
	//
	// example:
	//
	// PENDING
	AuditStatus *string `json:"AuditStatus,omitempty" xml:"AuditStatus,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// rm-uf6wjk5xxxxxxx
	DBInstanceName *string `json:"DBInstanceName,omitempty" xml:"DBInstanceName,omitempty"`
	// Indicates whether the legacy Simple Log Service (SLS) audit log delivery is retained.
	//
	// example:
	//
	// false
	KeepOldAudit *bool `json:"KeepOldAudit,omitempty" xml:"KeepOldAudit,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 4C467B38-3910-447D-87BC-AC049166F216
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 99999
	TaskId *int64 `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s ModifyIntelligentAuditResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyIntelligentAuditResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyIntelligentAuditResponseBody) GetAuditRetentionDays() *int32 {
	return s.AuditRetentionDays
}

func (s *ModifyIntelligentAuditResponseBody) GetAuditStatus() *string {
	return s.AuditStatus
}

func (s *ModifyIntelligentAuditResponseBody) GetDBInstanceName() *string {
	return s.DBInstanceName
}

func (s *ModifyIntelligentAuditResponseBody) GetKeepOldAudit() *bool {
	return s.KeepOldAudit
}

func (s *ModifyIntelligentAuditResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyIntelligentAuditResponseBody) GetTaskId() *int64 {
	return s.TaskId
}

func (s *ModifyIntelligentAuditResponseBody) SetAuditRetentionDays(v int32) *ModifyIntelligentAuditResponseBody {
	s.AuditRetentionDays = &v
	return s
}

func (s *ModifyIntelligentAuditResponseBody) SetAuditStatus(v string) *ModifyIntelligentAuditResponseBody {
	s.AuditStatus = &v
	return s
}

func (s *ModifyIntelligentAuditResponseBody) SetDBInstanceName(v string) *ModifyIntelligentAuditResponseBody {
	s.DBInstanceName = &v
	return s
}

func (s *ModifyIntelligentAuditResponseBody) SetKeepOldAudit(v bool) *ModifyIntelligentAuditResponseBody {
	s.KeepOldAudit = &v
	return s
}

func (s *ModifyIntelligentAuditResponseBody) SetRequestId(v string) *ModifyIntelligentAuditResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyIntelligentAuditResponseBody) SetTaskId(v int64) *ModifyIntelligentAuditResponseBody {
	s.TaskId = &v
	return s
}

func (s *ModifyIntelligentAuditResponseBody) Validate() error {
	return dara.Validate(s)
}
