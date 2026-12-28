// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyWebLockStartRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefenceMode(v string) *ModifyWebLockStartRequest
	GetDefenceMode() *string
	SetDir(v string) *ModifyWebLockStartRequest
	GetDir() *string
	SetExclusiveDir(v string) *ModifyWebLockStartRequest
	GetExclusiveDir() *string
	SetExclusiveFile(v string) *ModifyWebLockStartRequest
	GetExclusiveFile() *string
	SetExclusiveFileType(v string) *ModifyWebLockStartRequest
	GetExclusiveFileType() *string
	SetInclusiveFileType(v string) *ModifyWebLockStartRequest
	GetInclusiveFileType() *string
	SetLocalBackupDir(v string) *ModifyWebLockStartRequest
	GetLocalBackupDir() *string
	SetMode(v string) *ModifyWebLockStartRequest
	GetMode() *string
	SetResourceDirectoryAccountId(v int64) *ModifyWebLockStartRequest
	GetResourceDirectoryAccountId() *int64
	SetUuid(v string) *ModifyWebLockStartRequest
	GetUuid() *string
}

type ModifyWebLockStartRequest struct {
	// Specifies the Defense mode (pattern). Valid values:
	//
	// - **block**: block
	//
	// - **audit**: alerting
	//
	// This parameter is required.
	//
	// example:
	//
	// block
	DefenceMode *string `json:"DefenceMode,omitempty" xml:"DefenceMode,omitempty"`
	// Specifies the protected directories. Separate multiple directories with commas (,).
	//
	// When stored on the server, a forward slash (/) is automatically appended to the end of the directory path. We recommend that you use a unified path format with a trailing slash to avoid matching inconsistencies.
	//
	// This parameter is required.
	//
	// example:
	//
	// /home/admin/tomcat
	Dir *string `json:"Dir,omitempty" xml:"Dir,omitempty"`
	// Specifies the folder paths for which web tamper-proofing is not required (excluded folders).
	//
	// > You must configure this parameter when the Defense mode (pattern) **Mode*	- is set to **blacklist**.
	//
	// example:
	//
	// /home/admin/java
	ExclusiveDir *string `json:"ExclusiveDir,omitempty" xml:"ExclusiveDir,omitempty"`
	// Specifies the files for which web tamper-proofing is not enabled (excluded files).
	//
	// > You must configure this parameter when the Defense mode (pattern) **Mode*	- is set to **blacklist**.
	//
	// example:
	//
	// /home/admin/tomcat/localhost.log
	ExclusiveFile *string `json:"ExclusiveFile,omitempty" xml:"ExclusiveFile,omitempty"`
	// Specifies the file types for which web tamper-proofing is not required (excluded file types). Separate multiple file types with semicolons. Valid values:
	//
	// - php
	//
	// - jsp
	//
	// - asp
	//
	// - aspx
	//
	// - js
	//
	// - cgi
	//
	// - html
	//
	// - htm
	//
	// - xml
	//
	// - shtml
	//
	// - shtm
	//
	// - jpg
	//
	// - gif
	//
	// - png
	//
	// > You must configure this parameter when the Defense mode (pattern) **Mode*	- is set to **blacklist**.
	//
	// example:
	//
	// jpg
	ExclusiveFileType *string `json:"ExclusiveFileType,omitempty" xml:"ExclusiveFileType,omitempty"`
	// Specifies the file types that require web tamper-proofing. Separate multiple file types with semicolons. Valid values:
	//
	// - php
	//
	// - jsp
	//
	// - asp
	//
	// - aspx
	//
	// - js
	//
	// - cgi
	//
	// - html
	//
	// - htm
	//
	// - xml
	//
	// - shtml
	//
	// - shtm
	//
	// - jpg
	//
	// - gif
	//
	// - png
	//
	// > You must configure this parameter when the Defense mode (pattern) **Mode*	- is set to **whitelist**.
	//
	// example:
	//
	// php
	InclusiveFileType *string `json:"InclusiveFileType,omitempty" xml:"InclusiveFileType,omitempty"`
	// Configures the local backup path to securely back up the protected directories.
	//
	// The format of the protected directory path may differ between Linux and Windows servers. Make sure that you enter the correct format. You can refer to the following directory formats:
	//
	//  - Linux server: /usr/local/aegis/bak
	//
	//  - Windows server: C:\Program Files (x86)\Alibaba\Aegis\bak
	//
	// This parameter is required.
	//
	// example:
	//
	// /usr/local/backup
	LocalBackupDir *string `json:"LocalBackupDir,omitempty" xml:"LocalBackupDir,omitempty"`
	// Specifies the protection mode. Valid values:
	//
	// - **whitelist**: whitelist mode, which protects the added protected directories and file types
	//
	// - **blacklist**: blacklist mode, which protects all subdirectories, file types, and specified files that are not excluded under the added protected directories
	//
	// This parameter is required.
	//
	// example:
	//
	// whitelist
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The ID of the Resource Directory (folder) member accounts (Alibaba Cloud accounts).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies the UUID of the server to be protected.
	//
	// This parameter is required.
	//
	// example:
	//
	// 80d2f7d6-31a9-4d7f-8ff4-7ecc42f89ca****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s ModifyWebLockStartRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyWebLockStartRequest) GoString() string {
	return s.String()
}

func (s *ModifyWebLockStartRequest) GetDefenceMode() *string {
	return s.DefenceMode
}

func (s *ModifyWebLockStartRequest) GetDir() *string {
	return s.Dir
}

func (s *ModifyWebLockStartRequest) GetExclusiveDir() *string {
	return s.ExclusiveDir
}

func (s *ModifyWebLockStartRequest) GetExclusiveFile() *string {
	return s.ExclusiveFile
}

func (s *ModifyWebLockStartRequest) GetExclusiveFileType() *string {
	return s.ExclusiveFileType
}

func (s *ModifyWebLockStartRequest) GetInclusiveFileType() *string {
	return s.InclusiveFileType
}

func (s *ModifyWebLockStartRequest) GetLocalBackupDir() *string {
	return s.LocalBackupDir
}

func (s *ModifyWebLockStartRequest) GetMode() *string {
	return s.Mode
}

func (s *ModifyWebLockStartRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyWebLockStartRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ModifyWebLockStartRequest) SetDefenceMode(v string) *ModifyWebLockStartRequest {
	s.DefenceMode = &v
	return s
}

func (s *ModifyWebLockStartRequest) SetDir(v string) *ModifyWebLockStartRequest {
	s.Dir = &v
	return s
}

func (s *ModifyWebLockStartRequest) SetExclusiveDir(v string) *ModifyWebLockStartRequest {
	s.ExclusiveDir = &v
	return s
}

func (s *ModifyWebLockStartRequest) SetExclusiveFile(v string) *ModifyWebLockStartRequest {
	s.ExclusiveFile = &v
	return s
}

func (s *ModifyWebLockStartRequest) SetExclusiveFileType(v string) *ModifyWebLockStartRequest {
	s.ExclusiveFileType = &v
	return s
}

func (s *ModifyWebLockStartRequest) SetInclusiveFileType(v string) *ModifyWebLockStartRequest {
	s.InclusiveFileType = &v
	return s
}

func (s *ModifyWebLockStartRequest) SetLocalBackupDir(v string) *ModifyWebLockStartRequest {
	s.LocalBackupDir = &v
	return s
}

func (s *ModifyWebLockStartRequest) SetMode(v string) *ModifyWebLockStartRequest {
	s.Mode = &v
	return s
}

func (s *ModifyWebLockStartRequest) SetResourceDirectoryAccountId(v int64) *ModifyWebLockStartRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyWebLockStartRequest) SetUuid(v string) *ModifyWebLockStartRequest {
	s.Uuid = &v
	return s
}

func (s *ModifyWebLockStartRequest) Validate() error {
	return dara.Validate(s)
}
