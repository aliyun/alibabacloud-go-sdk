// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBackupFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAndroidInstanceIdList(v []*string) *BackupFileRequest
	GetAndroidInstanceIdList() []*string
	SetBackupAll(v bool) *BackupFileRequest
	GetBackupAll() *bool
	SetBackupFileName(v string) *BackupFileRequest
	GetBackupFileName() *string
	SetBackupFilePath(v string) *BackupFileRequest
	GetBackupFilePath() *string
	SetBackupType(v string) *BackupFileRequest
	GetBackupType() *string
	SetCustomScripts(v []*BackupFileRequestCustomScripts) *BackupFileRequest
	GetCustomScripts() []*BackupFileRequestCustomScripts
	SetDescription(v string) *BackupFileRequest
	GetDescription() *string
	SetExcludeAppList(v []*string) *BackupFileRequest
	GetExcludeAppList() []*string
	SetExcludeSourceFilePathList(v []*string) *BackupFileRequest
	GetExcludeSourceFilePathList() []*string
	SetSourceAppList(v []*string) *BackupFileRequest
	GetSourceAppList() []*string
	SetSourceFilePathList(v []*string) *BackupFileRequest
	GetSourceFilePathList() []*string
	SetUploadEndpoint(v string) *BackupFileRequest
	GetUploadEndpoint() *string
	SetUploadType(v string) *BackupFileRequest
	GetUploadType() *string
}

type BackupFileRequest struct {
	// The list of instance IDs.
	//
	// This parameter is required.
	AndroidInstanceIdList []*string `json:"AndroidInstanceIdList,omitempty" xml:"AndroidInstanceIdList,omitempty" type:"Repeated"`
	// Specifies whether to perform a full-device backup.
	//
	// example:
	//
	// false
	BackupAll *bool `json:"BackupAll,omitempty" xml:"BackupAll,omitempty"`
	// The name of the backup file.
	//
	// example:
	//
	// MyBackup
	BackupFileName *string `json:"BackupFileName,omitempty" xml:"BackupFileName,omitempty"`
	// The upload address of the backup file.
	//
	// > If you upload the file to an OSS bucket, call the describeBuckets operation to obtain the bucketName, and select ossObjectList to obtain the key. The key is the folder path in the OSS bucket. Concatenate them into `oss://${bucketName}/${key}`.
	//
	// This parameter is required.
	BackupFilePath *string `json:"BackupFilePath,omitempty" xml:"BackupFilePath,omitempty"`
	// The full-device backup link mode (optional). Specifies the backup method used for full-device backup. Different methods have different instance version requirements. PARTIAL_FILE (default): if not specified, the system selects based on the existing policy. FULL_FILE: full-device backup, which requires image version > 26.04 and Android system version 12, 14, or 17. FILE_SYSTEM: block-level file system image backup (fully retains file system data to resolve some app compatibility issues), which requires image version >= 26.09 and Android system version 12 or 14. If the corresponding version requirements are not met, the default method is used. This parameter takes effect only for full-device backup of VM instances.
	//
	// example:
	//
	// PARTIAL_FILE
	BackupType *string `json:"BackupType,omitempty" xml:"BackupType,omitempty"`
	// The user-defined backup scripts (optional). If this parameter is not specified, all instances use the built-in scripts of the platform, and the behavior remains exactly the same as before. Each item represents a script: if TestInstanceIds is specified, only the instances in the list use this script (which must be a subset of AndroidInstanceIdList); if not specified, the script serves as the full fallback script for this task (a task can have at most one item without TestInstanceIds). The array limit is 11. Contact Wuying technical support to use this field.
	//
	// example:
	//
	// [{"OssBucket":"my-bucket","OssObjectKey":"script/backup.sh","OssEndpoint":"oss-cn-hangzhou-internal.aliyuncs.com","OssRegion":"cn-hangzhou"}]
	CustomScripts []*BackupFileRequestCustomScripts `json:"CustomScripts,omitempty" xml:"CustomScripts,omitempty" type:"Repeated"`
	// The description of the backup file.
	//
	// example:
	//
	// This is a request to back up /data
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The list of application package names excluded from full-device backup. For matched applications, only APK collection is skipped, and user data is backed up as usual. If this parameter is not specified, no applications are excluded.
	ExcludeAppList []*string `json:"ExcludeAppList,omitempty" xml:"ExcludeAppList,omitempty" type:"Repeated"`
	// The list of file paths in the Android container to exclude during backup.
	ExcludeSourceFilePathList []*string `json:"ExcludeSourceFilePathList,omitempty" xml:"ExcludeSourceFilePathList,omitempty" type:"Repeated"`
	// The list of application package names to back up.
	SourceAppList []*string `json:"SourceAppList,omitempty" xml:"SourceAppList,omitempty" type:"Repeated"`
	// The list of file paths to back up.
	SourceFilePathList []*string `json:"SourceFilePathList,omitempty" xml:"SourceFilePathList,omitempty" type:"Repeated"`
	// The domain name of the backup address.
	//
	// > If you upload the file to an OSS bucket, call the describeBuckets operation to obtain the bucket. If the cloud phone and the bucket are in the same region, obtain the intranetEndpoint field. If they are in different regions, obtain the extranetEndpoint field.
	//
	// example:
	//
	// oss-cn-shanghai-internal.aliyuncs.com
	UploadEndpoint *string `json:"UploadEndpoint,omitempty" xml:"UploadEndpoint,omitempty"`
	// The backup type.
	//
	// example:
	//
	// OSS
	UploadType *string `json:"UploadType,omitempty" xml:"UploadType,omitempty"`
}

func (s BackupFileRequest) String() string {
	return dara.Prettify(s)
}

func (s BackupFileRequest) GoString() string {
	return s.String()
}

func (s *BackupFileRequest) GetAndroidInstanceIdList() []*string {
	return s.AndroidInstanceIdList
}

func (s *BackupFileRequest) GetBackupAll() *bool {
	return s.BackupAll
}

func (s *BackupFileRequest) GetBackupFileName() *string {
	return s.BackupFileName
}

func (s *BackupFileRequest) GetBackupFilePath() *string {
	return s.BackupFilePath
}

func (s *BackupFileRequest) GetBackupType() *string {
	return s.BackupType
}

func (s *BackupFileRequest) GetCustomScripts() []*BackupFileRequestCustomScripts {
	return s.CustomScripts
}

func (s *BackupFileRequest) GetDescription() *string {
	return s.Description
}

func (s *BackupFileRequest) GetExcludeAppList() []*string {
	return s.ExcludeAppList
}

func (s *BackupFileRequest) GetExcludeSourceFilePathList() []*string {
	return s.ExcludeSourceFilePathList
}

func (s *BackupFileRequest) GetSourceAppList() []*string {
	return s.SourceAppList
}

func (s *BackupFileRequest) GetSourceFilePathList() []*string {
	return s.SourceFilePathList
}

func (s *BackupFileRequest) GetUploadEndpoint() *string {
	return s.UploadEndpoint
}

func (s *BackupFileRequest) GetUploadType() *string {
	return s.UploadType
}

func (s *BackupFileRequest) SetAndroidInstanceIdList(v []*string) *BackupFileRequest {
	s.AndroidInstanceIdList = v
	return s
}

func (s *BackupFileRequest) SetBackupAll(v bool) *BackupFileRequest {
	s.BackupAll = &v
	return s
}

func (s *BackupFileRequest) SetBackupFileName(v string) *BackupFileRequest {
	s.BackupFileName = &v
	return s
}

func (s *BackupFileRequest) SetBackupFilePath(v string) *BackupFileRequest {
	s.BackupFilePath = &v
	return s
}

func (s *BackupFileRequest) SetBackupType(v string) *BackupFileRequest {
	s.BackupType = &v
	return s
}

func (s *BackupFileRequest) SetCustomScripts(v []*BackupFileRequestCustomScripts) *BackupFileRequest {
	s.CustomScripts = v
	return s
}

func (s *BackupFileRequest) SetDescription(v string) *BackupFileRequest {
	s.Description = &v
	return s
}

func (s *BackupFileRequest) SetExcludeAppList(v []*string) *BackupFileRequest {
	s.ExcludeAppList = v
	return s
}

func (s *BackupFileRequest) SetExcludeSourceFilePathList(v []*string) *BackupFileRequest {
	s.ExcludeSourceFilePathList = v
	return s
}

func (s *BackupFileRequest) SetSourceAppList(v []*string) *BackupFileRequest {
	s.SourceAppList = v
	return s
}

func (s *BackupFileRequest) SetSourceFilePathList(v []*string) *BackupFileRequest {
	s.SourceFilePathList = v
	return s
}

func (s *BackupFileRequest) SetUploadEndpoint(v string) *BackupFileRequest {
	s.UploadEndpoint = &v
	return s
}

func (s *BackupFileRequest) SetUploadType(v string) *BackupFileRequest {
	s.UploadType = &v
	return s
}

func (s *BackupFileRequest) Validate() error {
	if s.CustomScripts != nil {
		for _, item := range s.CustomScripts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BackupFileRequestCustomScripts struct {
	// The name of the user OSS bucket.
	//
	// example:
	//
	// my-bucket
	OssBucket *string `json:"OssBucket,omitempty" xml:"OssBucket,omitempty"`
	// The internal endpoint of the user OSS (must end with -internal.aliyuncs.com).
	//
	// example:
	//
	// oss-cn-hangzhou-internal.aliyuncs.com
	OssEndpoint *string `json:"OssEndpoint,omitempty" xml:"OssEndpoint,omitempty"`
	// The objectKey of the user OSS (the path of the script in the bucket).
	//
	// example:
	//
	// script/backup.sh
	OssObjectKey *string `json:"OssObjectKey,omitempty" xml:"OssObjectKey,omitempty"`
	// The region of the user OSS bucket (must be the same as the instance region).
	//
	// example:
	//
	// cn-hangzhou
	OssRegion *string `json:"OssRegion,omitempty" xml:"OssRegion,omitempty"`
	// Optional. The list of instance IDs bound to this script, which must be a subset of the current AndroidInstanceIdList. If this parameter is not specified, the script serves as the full fallback script for this task. Maximum 100.
	//
	// example:
	//
	// ["acp-0n4k52uiyon472rq0"]
	TestInstanceIds []*string `json:"TestInstanceIds,omitempty" xml:"TestInstanceIds,omitempty" type:"Repeated"`
}

func (s BackupFileRequestCustomScripts) String() string {
	return dara.Prettify(s)
}

func (s BackupFileRequestCustomScripts) GoString() string {
	return s.String()
}

func (s *BackupFileRequestCustomScripts) GetOssBucket() *string {
	return s.OssBucket
}

func (s *BackupFileRequestCustomScripts) GetOssEndpoint() *string {
	return s.OssEndpoint
}

func (s *BackupFileRequestCustomScripts) GetOssObjectKey() *string {
	return s.OssObjectKey
}

func (s *BackupFileRequestCustomScripts) GetOssRegion() *string {
	return s.OssRegion
}

func (s *BackupFileRequestCustomScripts) GetTestInstanceIds() []*string {
	return s.TestInstanceIds
}

func (s *BackupFileRequestCustomScripts) SetOssBucket(v string) *BackupFileRequestCustomScripts {
	s.OssBucket = &v
	return s
}

func (s *BackupFileRequestCustomScripts) SetOssEndpoint(v string) *BackupFileRequestCustomScripts {
	s.OssEndpoint = &v
	return s
}

func (s *BackupFileRequestCustomScripts) SetOssObjectKey(v string) *BackupFileRequestCustomScripts {
	s.OssObjectKey = &v
	return s
}

func (s *BackupFileRequestCustomScripts) SetOssRegion(v string) *BackupFileRequestCustomScripts {
	s.OssRegion = &v
	return s
}

func (s *BackupFileRequestCustomScripts) SetTestInstanceIds(v []*string) *BackupFileRequestCustomScripts {
	s.TestInstanceIds = v
	return s
}

func (s *BackupFileRequestCustomScripts) Validate() error {
	return dara.Validate(s)
}
