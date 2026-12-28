// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyWebLockCreateConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefenceMode(v string) *ModifyWebLockCreateConfigRequest
	GetDefenceMode() *string
	SetDir(v string) *ModifyWebLockCreateConfigRequest
	GetDir() *string
	SetExclusiveDir(v string) *ModifyWebLockCreateConfigRequest
	GetExclusiveDir() *string
	SetExclusiveFile(v string) *ModifyWebLockCreateConfigRequest
	GetExclusiveFile() *string
	SetExclusiveFileType(v string) *ModifyWebLockCreateConfigRequest
	GetExclusiveFileType() *string
	SetInclusiveFile(v string) *ModifyWebLockCreateConfigRequest
	GetInclusiveFile() *string
	SetInclusiveFileType(v string) *ModifyWebLockCreateConfigRequest
	GetInclusiveFileType() *string
	SetLang(v string) *ModifyWebLockCreateConfigRequest
	GetLang() *string
	SetLocalBackupDir(v string) *ModifyWebLockCreateConfigRequest
	GetLocalBackupDir() *string
	SetMode(v string) *ModifyWebLockCreateConfigRequest
	GetMode() *string
	SetResourceDirectoryAccountId(v int64) *ModifyWebLockCreateConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *ModifyWebLockCreateConfigRequest
	GetSourceIp() *string
	SetUuid(v string) *ModifyWebLockCreateConfigRequest
	GetUuid() *string
}

type ModifyWebLockCreateConfigRequest struct {
	// The defense mode. Valid values:
	//
	// - **block**: Block.
	//
	// - **audit**: Alert.
	//
	// This parameter is required.
	//
	// example:
	//
	// block
	DefenceMode *string `json:"DefenceMode,omitempty" xml:"DefenceMode,omitempty"`
	// The protected directory.
	//
	// This parameter is required.
	//
	// example:
	//
	// /home/admin/tomcat
	Dir *string `json:"Dir,omitempty" xml:"Dir,omitempty"`
	// The directory to exclude from web tamper-proofing.
	//
	// > You must configure this parameter when the defense pattern **Mode*	- is set to **blacklist**.
	//
	// example:
	//
	// /home/admin/test
	ExclusiveDir *string `json:"ExclusiveDir,omitempty" xml:"ExclusiveDir,omitempty"`
	// The files to exclude from web tamper-proofing.
	//
	// > You must configure this parameter when the defense pattern **Mode*	- is set to **blacklist**.
	//
	// example:
	//
	// /home/admin/apache.log
	ExclusiveFile *string `json:"ExclusiveFile,omitempty" xml:"ExclusiveFile,omitempty"`
	// The file types to exclude from web tamper-proofing. Separate multiple file types with semicolons. Valid values:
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
	// > You must configure this parameter when the defense pattern **Mode*	- is set to **blacklist**.
	//
	// example:
	//
	// jpg
	ExclusiveFileType *string `json:"ExclusiveFileType,omitempty" xml:"ExclusiveFileType,omitempty"`
	// The files to protect.
	//
	// > You must configure this parameter when the defense pattern **Mode*	- is set to **whitelist**.
	//
	// example:
	//
	// /home/admin/test.log
	InclusiveFile *string `json:"InclusiveFile,omitempty" xml:"InclusiveFile,omitempty"`
	// The file types that require web tamper-proofing. Separate multiple file types with semicolons. Valid values:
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
	// > You must configure this parameter when the defense pattern **Mode*	- is set to **whitelist**.
	//
	// example:
	//
	// jpg
	InclusiveFileType *string `json:"InclusiveFileType,omitempty" xml:"InclusiveFileType,omitempty"`
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The local backup path used for the secure backup of the protected directory.
	//
	// This parameter is required.
	//
	// example:
	//
	// /usr/local/backup
	LocalBackupDir *string `json:"LocalBackupDir,omitempty" xml:"LocalBackupDir,omitempty"`
	// The protection mode for the directory. Valid values:
	//
	// - **whitelist**: Whitelist mode. Protects the added protected directories and file types.
	//
	// - **blacklist**: Blacklist mode. Protects all non-excluded subdirectories, file types, and specified files under the added protected directory.
	//
	// example:
	//
	// whitelist
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The IP address of the access source.
	//
	// example:
	//
	// 39.170.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The UUID of the server for which you want to add a protected directory.
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain the UUID of the server.
	//
	// This parameter is required.
	//
	// example:
	//
	// inet-12345****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s ModifyWebLockCreateConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyWebLockCreateConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyWebLockCreateConfigRequest) GetDefenceMode() *string {
	return s.DefenceMode
}

func (s *ModifyWebLockCreateConfigRequest) GetDir() *string {
	return s.Dir
}

func (s *ModifyWebLockCreateConfigRequest) GetExclusiveDir() *string {
	return s.ExclusiveDir
}

func (s *ModifyWebLockCreateConfigRequest) GetExclusiveFile() *string {
	return s.ExclusiveFile
}

func (s *ModifyWebLockCreateConfigRequest) GetExclusiveFileType() *string {
	return s.ExclusiveFileType
}

func (s *ModifyWebLockCreateConfigRequest) GetInclusiveFile() *string {
	return s.InclusiveFile
}

func (s *ModifyWebLockCreateConfigRequest) GetInclusiveFileType() *string {
	return s.InclusiveFileType
}

func (s *ModifyWebLockCreateConfigRequest) GetLang() *string {
	return s.Lang
}

func (s *ModifyWebLockCreateConfigRequest) GetLocalBackupDir() *string {
	return s.LocalBackupDir
}

func (s *ModifyWebLockCreateConfigRequest) GetMode() *string {
	return s.Mode
}

func (s *ModifyWebLockCreateConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyWebLockCreateConfigRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *ModifyWebLockCreateConfigRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ModifyWebLockCreateConfigRequest) SetDefenceMode(v string) *ModifyWebLockCreateConfigRequest {
	s.DefenceMode = &v
	return s
}

func (s *ModifyWebLockCreateConfigRequest) SetDir(v string) *ModifyWebLockCreateConfigRequest {
	s.Dir = &v
	return s
}

func (s *ModifyWebLockCreateConfigRequest) SetExclusiveDir(v string) *ModifyWebLockCreateConfigRequest {
	s.ExclusiveDir = &v
	return s
}

func (s *ModifyWebLockCreateConfigRequest) SetExclusiveFile(v string) *ModifyWebLockCreateConfigRequest {
	s.ExclusiveFile = &v
	return s
}

func (s *ModifyWebLockCreateConfigRequest) SetExclusiveFileType(v string) *ModifyWebLockCreateConfigRequest {
	s.ExclusiveFileType = &v
	return s
}

func (s *ModifyWebLockCreateConfigRequest) SetInclusiveFile(v string) *ModifyWebLockCreateConfigRequest {
	s.InclusiveFile = &v
	return s
}

func (s *ModifyWebLockCreateConfigRequest) SetInclusiveFileType(v string) *ModifyWebLockCreateConfigRequest {
	s.InclusiveFileType = &v
	return s
}

func (s *ModifyWebLockCreateConfigRequest) SetLang(v string) *ModifyWebLockCreateConfigRequest {
	s.Lang = &v
	return s
}

func (s *ModifyWebLockCreateConfigRequest) SetLocalBackupDir(v string) *ModifyWebLockCreateConfigRequest {
	s.LocalBackupDir = &v
	return s
}

func (s *ModifyWebLockCreateConfigRequest) SetMode(v string) *ModifyWebLockCreateConfigRequest {
	s.Mode = &v
	return s
}

func (s *ModifyWebLockCreateConfigRequest) SetResourceDirectoryAccountId(v int64) *ModifyWebLockCreateConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyWebLockCreateConfigRequest) SetSourceIp(v string) *ModifyWebLockCreateConfigRequest {
	s.SourceIp = &v
	return s
}

func (s *ModifyWebLockCreateConfigRequest) SetUuid(v string) *ModifyWebLockCreateConfigRequest {
	s.Uuid = &v
	return s
}

func (s *ModifyWebLockCreateConfigRequest) Validate() error {
	return dara.Validate(s)
}
