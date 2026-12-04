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
	//
	// example:
	//
	// acp-bhiqzl82zfebta****
	AndroidInstanceIdList []*string `json:"AndroidInstanceIdList,omitempty" xml:"AndroidInstanceIdList,omitempty" type:"Repeated"`
	// Specifies whether to back up the entire instance.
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
	// The upload path for the backup file.
	//
	// > If you upload the file to an OSS bucket, call the describeBuckets operation to obtain the bucketName, and select ossObjectList to obtain the key. The key is the folder path in the OSS bucket. Concatenate them into `oss://${bucketName}/${key}`.
	//
	// This parameter is required.
	BackupFilePath *string `json:"BackupFilePath,omitempty" xml:"BackupFilePath,omitempty"`
	// The user-defined backup scripts (optional). If this parameter is not specified, all instances use the built-in scripts of the platform, and the behavior remains exactly the same as before. Each item represents a script. If TestInstanceIds is specified, only the instances in the list use this script, and the list must be a subset of AndroidInstanceIdList. If TestInstanceIds is not specified, the script serves as the full fallback script for this task, and at most one item without TestInstanceIds is allowed per task. The array limit is 11. Contact Wuying technical support to use this field.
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
	// The list of application package names excluded from full-instance backup. For matched applications, only APK collection is skipped, and user data is backed up as usual. If this parameter is not specified, no applications are excluded.
	//
	// example:
	//
	// com.android.chrome
	ExcludeAppList []*string `json:"ExcludeAppList,omitempty" xml:"ExcludeAppList,omitempty" type:"Repeated"`
	// The list of file paths in the Android container to exclude from the backup.
	//
	// example:
	//
	// /data/exclude.txt
	ExcludeSourceFilePathList []*string `json:"ExcludeSourceFilePathList,omitempty" xml:"ExcludeSourceFilePathList,omitempty" type:"Repeated"`
	// The list of application package names to back up.
	//
	// example:
	//
	// com.example.xhs
	SourceAppList []*string `json:"SourceAppList,omitempty" xml:"SourceAppList,omitempty" type:"Repeated"`
	// The list of file paths to back up.
	//
	// example:
	//
	// /data
	SourceFilePathList []*string `json:"SourceFilePathList,omitempty" xml:"SourceFilePathList,omitempty" type:"Repeated"`
	// The domain name of the backup endpoint.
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
	// The internal endpoint of the user OSS, which must end with -internal.aliyuncs.com.
	//
	// example:
	//
	// oss-cn-hangzhou-internal.aliyuncs.com
	OssEndpoint *string `json:"OssEndpoint,omitempty" xml:"OssEndpoint,omitempty"`
	// The objectKey of the user OSS, which is the path of the script in the bucket.
	//
	// example:
	//
	// script/backup.sh
	OssObjectKey *string `json:"OssObjectKey,omitempty" xml:"OssObjectKey,omitempty"`
	// The region of the user OSS bucket, which must be the same as the instance region.
	//
	// example:
	//
	// cn-hangzhou
	OssRegion *string `json:"OssRegion,omitempty" xml:"OssRegion,omitempty"`
	// Optional. The list of instance IDs bound to this script, which must be a subset of the current AndroidInstanceIdList. If this parameter is not specified, the script serves as the full fallback script for the current task. The maximum number of instance IDs is 100.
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
