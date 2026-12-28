// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFileProtectClientRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertLevel(v int32) *UpdateFileProtectClientRuleRequest
	GetAlertLevel() *int32
	SetExcludeUsers(v []*string) *UpdateFileProtectClientRuleRequest
	GetExcludeUsers() []*string
	SetFileOps(v []*string) *UpdateFileProtectClientRuleRequest
	GetFileOps() []*string
	SetFilePaths(v []*string) *UpdateFileProtectClientRuleRequest
	GetFilePaths() []*string
	SetFileTypes(v []*string) *UpdateFileProtectClientRuleRequest
	GetFileTypes() []*string
	SetId(v int64) *UpdateFileProtectClientRuleRequest
	GetId() *int64
	SetProcPaths(v []*string) *UpdateFileProtectClientRuleRequest
	GetProcPaths() []*string
	SetResourceDirectoryAccountId(v int64) *UpdateFileProtectClientRuleRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleAction(v string) *UpdateFileProtectClientRuleRequest
	GetRuleAction() *string
	SetRuleName(v string) *UpdateFileProtectClientRuleRequest
	GetRuleName() *string
	SetStatus(v int32) *UpdateFileProtectClientRuleRequest
	GetStatus() *int32
}

type UpdateFileProtectClientRuleRequest struct {
	// The alert notification level. Valid values:
	//
	// - 0: no alert
	//
	// - 1: reminder
	//
	// - 2: suspicious
	//
	// - 3: high-risk
	//
	// example:
	//
	// 0
	AlertLevel *int32 `json:"AlertLevel,omitempty" xml:"AlertLevel,omitempty"`
	// The list of users excluded from file protection.
	ExcludeUsers []*string `json:"ExcludeUsers,omitempty" xml:"ExcludeUsers,omitempty" type:"Repeated"`
	// The list of operations performed on files.
	//
	// This parameter is required.
	FileOps []*string `json:"FileOps,omitempty" xml:"FileOps,omitempty" type:"Repeated"`
	// The list of monitored file paths. Wildcards are supported.
	//
	// This parameter is required.
	FilePaths []*string `json:"FilePaths,omitempty" xml:"FilePaths,omitempty" type:"Repeated"`
	// The list of protected file types.
	FileTypes []*string `json:"FileTypes,omitempty" xml:"FileTypes,omitempty" type:"Repeated"`
	// The unique identifier.
	//
	// This parameter is required.
	//
	// example:
	//
	// 245
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The list of paths monitored by the process. Wildcards are supported.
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
	// The rule action. Valid values:
	//
	// - **block**: Blocks the request.
	//
	// - **monitor**: Monitors the request.
	//
	// - **pass**: Allows the request.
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
	// text-001
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The status of the rule. Valid values:
	//
	// - **0**: disabled
	//
	// - **1**: enabled
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s UpdateFileProtectClientRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateFileProtectClientRuleRequest) GoString() string {
	return s.String()
}

func (s *UpdateFileProtectClientRuleRequest) GetAlertLevel() *int32 {
	return s.AlertLevel
}

func (s *UpdateFileProtectClientRuleRequest) GetExcludeUsers() []*string {
	return s.ExcludeUsers
}

func (s *UpdateFileProtectClientRuleRequest) GetFileOps() []*string {
	return s.FileOps
}

func (s *UpdateFileProtectClientRuleRequest) GetFilePaths() []*string {
	return s.FilePaths
}

func (s *UpdateFileProtectClientRuleRequest) GetFileTypes() []*string {
	return s.FileTypes
}

func (s *UpdateFileProtectClientRuleRequest) GetId() *int64 {
	return s.Id
}

func (s *UpdateFileProtectClientRuleRequest) GetProcPaths() []*string {
	return s.ProcPaths
}

func (s *UpdateFileProtectClientRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateFileProtectClientRuleRequest) GetRuleAction() *string {
	return s.RuleAction
}

func (s *UpdateFileProtectClientRuleRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *UpdateFileProtectClientRuleRequest) GetStatus() *int32 {
	return s.Status
}

func (s *UpdateFileProtectClientRuleRequest) SetAlertLevel(v int32) *UpdateFileProtectClientRuleRequest {
	s.AlertLevel = &v
	return s
}

func (s *UpdateFileProtectClientRuleRequest) SetExcludeUsers(v []*string) *UpdateFileProtectClientRuleRequest {
	s.ExcludeUsers = v
	return s
}

func (s *UpdateFileProtectClientRuleRequest) SetFileOps(v []*string) *UpdateFileProtectClientRuleRequest {
	s.FileOps = v
	return s
}

func (s *UpdateFileProtectClientRuleRequest) SetFilePaths(v []*string) *UpdateFileProtectClientRuleRequest {
	s.FilePaths = v
	return s
}

func (s *UpdateFileProtectClientRuleRequest) SetFileTypes(v []*string) *UpdateFileProtectClientRuleRequest {
	s.FileTypes = v
	return s
}

func (s *UpdateFileProtectClientRuleRequest) SetId(v int64) *UpdateFileProtectClientRuleRequest {
	s.Id = &v
	return s
}

func (s *UpdateFileProtectClientRuleRequest) SetProcPaths(v []*string) *UpdateFileProtectClientRuleRequest {
	s.ProcPaths = v
	return s
}

func (s *UpdateFileProtectClientRuleRequest) SetResourceDirectoryAccountId(v int64) *UpdateFileProtectClientRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateFileProtectClientRuleRequest) SetRuleAction(v string) *UpdateFileProtectClientRuleRequest {
	s.RuleAction = &v
	return s
}

func (s *UpdateFileProtectClientRuleRequest) SetRuleName(v string) *UpdateFileProtectClientRuleRequest {
	s.RuleName = &v
	return s
}

func (s *UpdateFileProtectClientRuleRequest) SetStatus(v int32) *UpdateFileProtectClientRuleRequest {
	s.Status = &v
	return s
}

func (s *UpdateFileProtectClientRuleRequest) Validate() error {
	return dara.Validate(s)
}
