// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBackupAndroidInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAndroidInstanceIdList(v []*string) *BackupAndroidInstanceRequest
	GetAndroidInstanceIdList() []*string
	SetBackupFileName(v string) *BackupAndroidInstanceRequest
	GetBackupFileName() *string
	SetBackupFilePath(v string) *BackupAndroidInstanceRequest
	GetBackupFilePath() *string
	SetBackupType(v string) *BackupAndroidInstanceRequest
	GetBackupType() *string
	SetDescription(v string) *BackupAndroidInstanceRequest
	GetDescription() *string
	SetExcludeAppList(v []*string) *BackupAndroidInstanceRequest
	GetExcludeAppList() []*string
	SetUploadEndpoint(v string) *BackupAndroidInstanceRequest
	GetUploadEndpoint() *string
}

type BackupAndroidInstanceRequest struct {
	// The list of instance IDs.
	//
	// This parameter is required.
	AndroidInstanceIdList []*string `json:"AndroidInstanceIdList,omitempty" xml:"AndroidInstanceIdList,omitempty" type:"Repeated"`
	// The name of the backup file.
	//
	// example:
	//
	// abc
	BackupFileName *string `json:"BackupFileName,omitempty" xml:"BackupFileName,omitempty"`
	// The upload URL of the backup file.
	//
	// This parameter is required.
	BackupFilePath *string `json:"BackupFilePath,omitempty" xml:"BackupFilePath,omitempty"`
	// The full instance backup mode. This parameter is optional and specifies the backup method used for the full instance backup. Different methods have different instance version requirements. PARTIAL_FILE (default): if not specified, the system selects the method based on existing policies. FULL_FILE: full instance backup, which requires an image version later than 26.04 and Android 12, 14, or 17. FILE_SYSTEM: block-level file system image backup, which fully retains file system data to resolve application compatibility issues and requires an image version of 26.09 or later and Android 12 or 14. If the corresponding version requirements are not met, the default method is used. This parameter takes effect only for full instance backups of VM instances.
	//
	// example:
	//
	// PARTIAL_FILE
	BackupType *string `json:"BackupType,omitempty" xml:"BackupType,omitempty"`
	// The description of the full instance backup.
	//
	// example:
	//
	// this is a backup android instance
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The list of excluded application package names for full instance backup. Matched applications skip APK collection while user data is backed up as usual. If this parameter is not specified, no applications are excluded.
	ExcludeAppList []*string `json:"ExcludeAppList,omitempty" xml:"ExcludeAppList,omitempty" type:"Repeated"`
	// The backup region.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss-cn-hangzhou-internal.aliyuncs.com
	UploadEndpoint *string `json:"UploadEndpoint,omitempty" xml:"UploadEndpoint,omitempty"`
}

func (s BackupAndroidInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s BackupAndroidInstanceRequest) GoString() string {
	return s.String()
}

func (s *BackupAndroidInstanceRequest) GetAndroidInstanceIdList() []*string {
	return s.AndroidInstanceIdList
}

func (s *BackupAndroidInstanceRequest) GetBackupFileName() *string {
	return s.BackupFileName
}

func (s *BackupAndroidInstanceRequest) GetBackupFilePath() *string {
	return s.BackupFilePath
}

func (s *BackupAndroidInstanceRequest) GetBackupType() *string {
	return s.BackupType
}

func (s *BackupAndroidInstanceRequest) GetDescription() *string {
	return s.Description
}

func (s *BackupAndroidInstanceRequest) GetExcludeAppList() []*string {
	return s.ExcludeAppList
}

func (s *BackupAndroidInstanceRequest) GetUploadEndpoint() *string {
	return s.UploadEndpoint
}

func (s *BackupAndroidInstanceRequest) SetAndroidInstanceIdList(v []*string) *BackupAndroidInstanceRequest {
	s.AndroidInstanceIdList = v
	return s
}

func (s *BackupAndroidInstanceRequest) SetBackupFileName(v string) *BackupAndroidInstanceRequest {
	s.BackupFileName = &v
	return s
}

func (s *BackupAndroidInstanceRequest) SetBackupFilePath(v string) *BackupAndroidInstanceRequest {
	s.BackupFilePath = &v
	return s
}

func (s *BackupAndroidInstanceRequest) SetBackupType(v string) *BackupAndroidInstanceRequest {
	s.BackupType = &v
	return s
}

func (s *BackupAndroidInstanceRequest) SetDescription(v string) *BackupAndroidInstanceRequest {
	s.Description = &v
	return s
}

func (s *BackupAndroidInstanceRequest) SetExcludeAppList(v []*string) *BackupAndroidInstanceRequest {
	s.ExcludeAppList = v
	return s
}

func (s *BackupAndroidInstanceRequest) SetUploadEndpoint(v string) *BackupAndroidInstanceRequest {
	s.UploadEndpoint = &v
	return s
}

func (s *BackupAndroidInstanceRequest) Validate() error {
	return dara.Validate(s)
}
