// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFileProtectClientRuleStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertLevel(v int32) *UpdateFileProtectClientRuleStatusRequest
	GetAlertLevel() *int32
	SetExcludeIdList(v []*int64) *UpdateFileProtectClientRuleStatusRequest
	GetExcludeIdList() []*int64
	SetFileName(v string) *UpdateFileProtectClientRuleStatusRequest
	GetFileName() *string
	SetIdList(v []*int64) *UpdateFileProtectClientRuleStatusRequest
	GetIdList() []*int64
	SetPlatform(v string) *UpdateFileProtectClientRuleStatusRequest
	GetPlatform() *string
	SetResourceDirectoryAccountId(v int64) *UpdateFileProtectClientRuleStatusRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleAction(v string) *UpdateFileProtectClientRuleStatusRequest
	GetRuleAction() *string
	SetRuleName(v string) *UpdateFileProtectClientRuleStatusRequest
	GetRuleName() *string
	SetSelectAll(v bool) *UpdateFileProtectClientRuleStatusRequest
	GetSelectAll() *bool
	SetStatus(v int32) *UpdateFileProtectClientRuleStatusRequest
	GetStatus() *int32
}

type UpdateFileProtectClientRuleStatusRequest struct {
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
	// The list of excluded rule IDs.
	ExcludeIdList []*int64 `json:"ExcludeIdList,omitempty" xml:"ExcludeIdList,omitempty" type:"Repeated"`
	// The file name.
	//
	// example:
	//
	// test
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The list of rule IDs.
	IdList []*int64 `json:"IdList,omitempty" xml:"IdList,omitempty" type:"Repeated"`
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
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The action of the rule. Valid values:
	//
	// - **block**: Block.
	//
	// - **monitor**: Monitor.
	//
	// - **pass**: Allow.
	//
	// example:
	//
	// pass
	RuleAction *string `json:"RuleAction,omitempty" xml:"RuleAction,omitempty"`
	// The name of the rule.
	//
	// example:
	//
	// test
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// Specifies whether to select all.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	SelectAll *bool `json:"SelectAll,omitempty" xml:"SelectAll,omitempty"`
	// The policy status. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s UpdateFileProtectClientRuleStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateFileProtectClientRuleStatusRequest) GoString() string {
	return s.String()
}

func (s *UpdateFileProtectClientRuleStatusRequest) GetAlertLevel() *int32 {
	return s.AlertLevel
}

func (s *UpdateFileProtectClientRuleStatusRequest) GetExcludeIdList() []*int64 {
	return s.ExcludeIdList
}

func (s *UpdateFileProtectClientRuleStatusRequest) GetFileName() *string {
	return s.FileName
}

func (s *UpdateFileProtectClientRuleStatusRequest) GetIdList() []*int64 {
	return s.IdList
}

func (s *UpdateFileProtectClientRuleStatusRequest) GetPlatform() *string {
	return s.Platform
}

func (s *UpdateFileProtectClientRuleStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateFileProtectClientRuleStatusRequest) GetRuleAction() *string {
	return s.RuleAction
}

func (s *UpdateFileProtectClientRuleStatusRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *UpdateFileProtectClientRuleStatusRequest) GetSelectAll() *bool {
	return s.SelectAll
}

func (s *UpdateFileProtectClientRuleStatusRequest) GetStatus() *int32 {
	return s.Status
}

func (s *UpdateFileProtectClientRuleStatusRequest) SetAlertLevel(v int32) *UpdateFileProtectClientRuleStatusRequest {
	s.AlertLevel = &v
	return s
}

func (s *UpdateFileProtectClientRuleStatusRequest) SetExcludeIdList(v []*int64) *UpdateFileProtectClientRuleStatusRequest {
	s.ExcludeIdList = v
	return s
}

func (s *UpdateFileProtectClientRuleStatusRequest) SetFileName(v string) *UpdateFileProtectClientRuleStatusRequest {
	s.FileName = &v
	return s
}

func (s *UpdateFileProtectClientRuleStatusRequest) SetIdList(v []*int64) *UpdateFileProtectClientRuleStatusRequest {
	s.IdList = v
	return s
}

func (s *UpdateFileProtectClientRuleStatusRequest) SetPlatform(v string) *UpdateFileProtectClientRuleStatusRequest {
	s.Platform = &v
	return s
}

func (s *UpdateFileProtectClientRuleStatusRequest) SetResourceDirectoryAccountId(v int64) *UpdateFileProtectClientRuleStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateFileProtectClientRuleStatusRequest) SetRuleAction(v string) *UpdateFileProtectClientRuleStatusRequest {
	s.RuleAction = &v
	return s
}

func (s *UpdateFileProtectClientRuleStatusRequest) SetRuleName(v string) *UpdateFileProtectClientRuleStatusRequest {
	s.RuleName = &v
	return s
}

func (s *UpdateFileProtectClientRuleStatusRequest) SetSelectAll(v bool) *UpdateFileProtectClientRuleStatusRequest {
	s.SelectAll = &v
	return s
}

func (s *UpdateFileProtectClientRuleStatusRequest) SetStatus(v int32) *UpdateFileProtectClientRuleStatusRequest {
	s.Status = &v
	return s
}

func (s *UpdateFileProtectClientRuleStatusRequest) Validate() error {
	return dara.Validate(s)
}
