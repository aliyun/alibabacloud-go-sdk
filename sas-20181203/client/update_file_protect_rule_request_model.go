// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFileProtectRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertLevel(v int32) *UpdateFileProtectRuleRequest
	GetAlertLevel() *int32
	SetFileOps(v []*string) *UpdateFileProtectRuleRequest
	GetFileOps() []*string
	SetFilePaths(v []*string) *UpdateFileProtectRuleRequest
	GetFilePaths() []*string
	SetId(v int64) *UpdateFileProtectRuleRequest
	GetId() *int64
	SetProcPaths(v []*string) *UpdateFileProtectRuleRequest
	GetProcPaths() []*string
	SetResourceDirectoryAccountId(v int64) *UpdateFileProtectRuleRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleAction(v string) *UpdateFileProtectRuleRequest
	GetRuleAction() *string
	SetRuleName(v string) *UpdateFileProtectRuleRequest
	GetRuleName() *string
	SetStatus(v int32) *UpdateFileProtectRuleRequest
	GetStatus() *int32
}

type UpdateFileProtectRuleRequest struct {
	// The alert notification level. Valid values:
	//
	// - 0: No alert.
	//
	// - 1: Reminder.
	//
	// - 2: Suspicious.
	//
	// - 3: High-risk.
	//
	// example:
	//
	// 0
	AlertLevel *int32 `json:"AlertLevel,omitempty" xml:"AlertLevel,omitempty"`
	// The list of operations performed on files.
	//
	// This parameter is required.
	FileOps []*string `json:"FileOps,omitempty" xml:"FileOps,omitempty" type:"Repeated"`
	// The list of file paths to monitor. Wildcards are supported.
	//
	// This parameter is required.
	FilePaths []*string `json:"FilePaths,omitempty" xml:"FilePaths,omitempty" type:"Repeated"`
	// The ID of the rule.
	//
	// example:
	//
	// 1062
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The list of paths monitored for processes.
	//
	// This parameter is required.
	ProcPaths []*string `json:"ProcPaths,omitempty" xml:"ProcPaths,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The action of the rule on the client. Valid values:
	//
	// - pass: Allow.
	//
	// - alert: Alert.
	//
	// example:
	//
	// pass
	RuleAction *string `json:"RuleAction,omitempty" xml:"RuleAction,omitempty"`
	// The name of the rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// test-rule-1
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The status of the rule. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s UpdateFileProtectRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateFileProtectRuleRequest) GoString() string {
	return s.String()
}

func (s *UpdateFileProtectRuleRequest) GetAlertLevel() *int32 {
	return s.AlertLevel
}

func (s *UpdateFileProtectRuleRequest) GetFileOps() []*string {
	return s.FileOps
}

func (s *UpdateFileProtectRuleRequest) GetFilePaths() []*string {
	return s.FilePaths
}

func (s *UpdateFileProtectRuleRequest) GetId() *int64 {
	return s.Id
}

func (s *UpdateFileProtectRuleRequest) GetProcPaths() []*string {
	return s.ProcPaths
}

func (s *UpdateFileProtectRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateFileProtectRuleRequest) GetRuleAction() *string {
	return s.RuleAction
}

func (s *UpdateFileProtectRuleRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *UpdateFileProtectRuleRequest) GetStatus() *int32 {
	return s.Status
}

func (s *UpdateFileProtectRuleRequest) SetAlertLevel(v int32) *UpdateFileProtectRuleRequest {
	s.AlertLevel = &v
	return s
}

func (s *UpdateFileProtectRuleRequest) SetFileOps(v []*string) *UpdateFileProtectRuleRequest {
	s.FileOps = v
	return s
}

func (s *UpdateFileProtectRuleRequest) SetFilePaths(v []*string) *UpdateFileProtectRuleRequest {
	s.FilePaths = v
	return s
}

func (s *UpdateFileProtectRuleRequest) SetId(v int64) *UpdateFileProtectRuleRequest {
	s.Id = &v
	return s
}

func (s *UpdateFileProtectRuleRequest) SetProcPaths(v []*string) *UpdateFileProtectRuleRequest {
	s.ProcPaths = v
	return s
}

func (s *UpdateFileProtectRuleRequest) SetResourceDirectoryAccountId(v int64) *UpdateFileProtectRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateFileProtectRuleRequest) SetRuleAction(v string) *UpdateFileProtectRuleRequest {
	s.RuleAction = &v
	return s
}

func (s *UpdateFileProtectRuleRequest) SetRuleName(v string) *UpdateFileProtectRuleRequest {
	s.RuleName = &v
	return s
}

func (s *UpdateFileProtectRuleRequest) SetStatus(v int32) *UpdateFileProtectRuleRequest {
	s.Status = &v
	return s
}

func (s *UpdateFileProtectRuleRequest) Validate() error {
	return dara.Validate(s)
}
