// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddSasContainerWebDefenseRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPathConfDTOList(v []*AddSasContainerWebDefenseRuleRequestPathConfDTOList) *AddSasContainerWebDefenseRuleRequest
	GetPathConfDTOList() []*AddSasContainerWebDefenseRuleRequestPathConfDTOList
	SetResourceDirectoryAccountId(v int64) *AddSasContainerWebDefenseRuleRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleName(v string) *AddSasContainerWebDefenseRuleRequest
	GetRuleName() *string
}

type AddSasContainerWebDefenseRuleRequest struct {
	// The list of defense paths for the rule.
	PathConfDTOList []*AddSasContainerWebDefenseRuleRequestPathConfDTOList `json:"PathConfDTOList,omitempty" xml:"PathConfDTOList,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The name of the rule.
	//
	// example:
	//
	// test-2020
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
}

func (s AddSasContainerWebDefenseRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s AddSasContainerWebDefenseRuleRequest) GoString() string {
	return s.String()
}

func (s *AddSasContainerWebDefenseRuleRequest) GetPathConfDTOList() []*AddSasContainerWebDefenseRuleRequestPathConfDTOList {
	return s.PathConfDTOList
}

func (s *AddSasContainerWebDefenseRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *AddSasContainerWebDefenseRuleRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *AddSasContainerWebDefenseRuleRequest) SetPathConfDTOList(v []*AddSasContainerWebDefenseRuleRequestPathConfDTOList) *AddSasContainerWebDefenseRuleRequest {
	s.PathConfDTOList = v
	return s
}

func (s *AddSasContainerWebDefenseRuleRequest) SetResourceDirectoryAccountId(v int64) *AddSasContainerWebDefenseRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *AddSasContainerWebDefenseRuleRequest) SetRuleName(v string) *AddSasContainerWebDefenseRuleRequest {
	s.RuleName = &v
	return s
}

func (s *AddSasContainerWebDefenseRuleRequest) Validate() error {
	if s.PathConfDTOList != nil {
		for _, item := range s.PathConfDTOList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AddSasContainerWebDefenseRuleRequestPathConfDTOList struct {
	// The backup path.
	//
	// example:
	//
	// /tmp/test
	BackupPath *string `json:"BackupPath,omitempty" xml:"BackupPath,omitempty"`
	// The action to perform. Valid values:
	//
	// - **block**: Block.
	//
	// - **audit**: Alert.
	//
	// example:
	//
	// audit
	DefenseMode *string `json:"DefenseMode,omitempty" xml:"DefenseMode,omitempty"`
	// The defense path.
	//
	// This parameter is required.
	//
	// example:
	//
	// /usr/test/
	DefensePath *string `json:"DefensePath,omitempty" xml:"DefensePath,omitempty"`
	// The excluded file.
	//
	// example:
	//
	// /usr/test/aa
	ExcludeFile *string `json:"ExcludeFile,omitempty" xml:"ExcludeFile,omitempty"`
	// The excluded file path.
	//
	// example:
	//
	// /usr/test/tt
	ExcludeFilePath *string `json:"ExcludeFilePath,omitempty" xml:"ExcludeFilePath,omitempty"`
	// The excluded file type.
	//
	// example:
	//
	// jsp
	ExcludeFileType *string `json:"ExcludeFileType,omitempty" xml:"ExcludeFileType,omitempty"`
	// The Defense mode. Valid values:
	//
	// - **0**: Basic pattern (whitelist).
	//
	// - **1**: Complex pattern (blacklist).
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	GuardType *int32 `json:"GuardType,omitempty" xml:"GuardType,omitempty"`
	// The included file.
	//
	// example:
	//
	// /usr/test/t1
	IncludeFile *string `json:"IncludeFile,omitempty" xml:"IncludeFile,omitempty"`
	// The included file type.
	//
	// example:
	//
	// *.jsp
	IncludeFileType *string `json:"IncludeFileType,omitempty" xml:"IncludeFileType,omitempty"`
	// The list of whitelisted processes.
	//
	// This parameter is required.
	ProcessPathList []*string `json:"ProcessPathList,omitempty" xml:"ProcessPathList,omitempty" type:"Repeated"`
}

func (s AddSasContainerWebDefenseRuleRequestPathConfDTOList) String() string {
	return dara.Prettify(s)
}

func (s AddSasContainerWebDefenseRuleRequestPathConfDTOList) GoString() string {
	return s.String()
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) GetBackupPath() *string {
	return s.BackupPath
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) GetDefenseMode() *string {
	return s.DefenseMode
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) GetDefensePath() *string {
	return s.DefensePath
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) GetExcludeFile() *string {
	return s.ExcludeFile
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) GetExcludeFilePath() *string {
	return s.ExcludeFilePath
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) GetExcludeFileType() *string {
	return s.ExcludeFileType
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) GetGuardType() *int32 {
	return s.GuardType
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) GetIncludeFile() *string {
	return s.IncludeFile
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) GetIncludeFileType() *string {
	return s.IncludeFileType
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) GetProcessPathList() []*string {
	return s.ProcessPathList
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) SetBackupPath(v string) *AddSasContainerWebDefenseRuleRequestPathConfDTOList {
	s.BackupPath = &v
	return s
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) SetDefenseMode(v string) *AddSasContainerWebDefenseRuleRequestPathConfDTOList {
	s.DefenseMode = &v
	return s
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) SetDefensePath(v string) *AddSasContainerWebDefenseRuleRequestPathConfDTOList {
	s.DefensePath = &v
	return s
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) SetExcludeFile(v string) *AddSasContainerWebDefenseRuleRequestPathConfDTOList {
	s.ExcludeFile = &v
	return s
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) SetExcludeFilePath(v string) *AddSasContainerWebDefenseRuleRequestPathConfDTOList {
	s.ExcludeFilePath = &v
	return s
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) SetExcludeFileType(v string) *AddSasContainerWebDefenseRuleRequestPathConfDTOList {
	s.ExcludeFileType = &v
	return s
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) SetGuardType(v int32) *AddSasContainerWebDefenseRuleRequestPathConfDTOList {
	s.GuardType = &v
	return s
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) SetIncludeFile(v string) *AddSasContainerWebDefenseRuleRequestPathConfDTOList {
	s.IncludeFile = &v
	return s
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) SetIncludeFileType(v string) *AddSasContainerWebDefenseRuleRequestPathConfDTOList {
	s.IncludeFileType = &v
	return s
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) SetProcessPathList(v []*string) *AddSasContainerWebDefenseRuleRequestPathConfDTOList {
	s.ProcessPathList = v
	return s
}

func (s *AddSasContainerWebDefenseRuleRequestPathConfDTOList) Validate() error {
	return dara.Validate(s)
}
