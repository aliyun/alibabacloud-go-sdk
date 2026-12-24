// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFileProtectRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertLevel(v int32) *CreateFileProtectRuleRequest
	GetAlertLevel() *int32
	SetFileOps(v []*string) *CreateFileProtectRuleRequest
	GetFileOps() []*string
	SetFilePaths(v []*string) *CreateFileProtectRuleRequest
	GetFilePaths() []*string
	SetPlatform(v string) *CreateFileProtectRuleRequest
	GetPlatform() *string
	SetProcPaths(v []*string) *CreateFileProtectRuleRequest
	GetProcPaths() []*string
	SetResourceDirectoryAccountId(v int64) *CreateFileProtectRuleRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleAction(v string) *CreateFileProtectRuleRequest
	GetRuleAction() *string
	SetRuleName(v string) *CreateFileProtectRuleRequest
	GetRuleName() *string
	SetStatus(v int32) *CreateFileProtectRuleRequest
	GetStatus() *int32
	SetSwitchId(v string) *CreateFileProtectRuleRequest
	GetSwitchId() *string
}

type CreateFileProtectRuleRequest struct {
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
	// The list of monitored file paths. Wildcards are supported.
	//
	// This parameter is required.
	FilePaths []*string `json:"FilePaths,omitempty" xml:"FilePaths,omitempty" type:"Repeated"`
	// The operating system type. Valid values:
	//
	// - **windows**: Windows.
	//
	// - **linux**: Linux.
	//
	// example:
	//
	// linux
	Platform *string `json:"Platform,omitempty" xml:"Platform,omitempty"`
	// The list of paths monitored by processes. Wildcards are supported.
	//
	// This parameter is required.
	ProcPaths []*string `json:"ProcPaths,omitempty" xml:"ProcPaths,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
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
	// This parameter is required.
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
	// tetsRule
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The status of the rule.
	//
	// - **1**: Enabled.
	//
	// - **0**: Disabled.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the switch associated with the rule.
	//
	// example:
	//
	// FILE_PROTECT_RULE_SWITCH_TYPE_0000
	SwitchId *string `json:"SwitchId,omitempty" xml:"SwitchId,omitempty"`
}

func (s CreateFileProtectRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateFileProtectRuleRequest) GoString() string {
	return s.String()
}

func (s *CreateFileProtectRuleRequest) GetAlertLevel() *int32 {
	return s.AlertLevel
}

func (s *CreateFileProtectRuleRequest) GetFileOps() []*string {
	return s.FileOps
}

func (s *CreateFileProtectRuleRequest) GetFilePaths() []*string {
	return s.FilePaths
}

func (s *CreateFileProtectRuleRequest) GetPlatform() *string {
	return s.Platform
}

func (s *CreateFileProtectRuleRequest) GetProcPaths() []*string {
	return s.ProcPaths
}

func (s *CreateFileProtectRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateFileProtectRuleRequest) GetRuleAction() *string {
	return s.RuleAction
}

func (s *CreateFileProtectRuleRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *CreateFileProtectRuleRequest) GetStatus() *int32 {
	return s.Status
}

func (s *CreateFileProtectRuleRequest) GetSwitchId() *string {
	return s.SwitchId
}

func (s *CreateFileProtectRuleRequest) SetAlertLevel(v int32) *CreateFileProtectRuleRequest {
	s.AlertLevel = &v
	return s
}

func (s *CreateFileProtectRuleRequest) SetFileOps(v []*string) *CreateFileProtectRuleRequest {
	s.FileOps = v
	return s
}

func (s *CreateFileProtectRuleRequest) SetFilePaths(v []*string) *CreateFileProtectRuleRequest {
	s.FilePaths = v
	return s
}

func (s *CreateFileProtectRuleRequest) SetPlatform(v string) *CreateFileProtectRuleRequest {
	s.Platform = &v
	return s
}

func (s *CreateFileProtectRuleRequest) SetProcPaths(v []*string) *CreateFileProtectRuleRequest {
	s.ProcPaths = v
	return s
}

func (s *CreateFileProtectRuleRequest) SetResourceDirectoryAccountId(v int64) *CreateFileProtectRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateFileProtectRuleRequest) SetRuleAction(v string) *CreateFileProtectRuleRequest {
	s.RuleAction = &v
	return s
}

func (s *CreateFileProtectRuleRequest) SetRuleName(v string) *CreateFileProtectRuleRequest {
	s.RuleName = &v
	return s
}

func (s *CreateFileProtectRuleRequest) SetStatus(v int32) *CreateFileProtectRuleRequest {
	s.Status = &v
	return s
}

func (s *CreateFileProtectRuleRequest) SetSwitchId(v string) *CreateFileProtectRuleRequest {
	s.SwitchId = &v
	return s
}

func (s *CreateFileProtectRuleRequest) Validate() error {
	return dara.Validate(s)
}
