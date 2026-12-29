// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUploadMediaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizConfig(v string) *CreateUploadMediaRequest
	GetBizConfig() *string
	SetCredentialType(v string) *CreateUploadMediaRequest
	GetCredentialType() *string
	SetEntityId(v string) *CreateUploadMediaRequest
	GetEntityId() *string
	SetFileInfo(v string) *CreateUploadMediaRequest
	GetFileInfo() *string
	SetMediaId(v string) *CreateUploadMediaRequest
	GetMediaId() *string
	SetMediaMetaData(v string) *CreateUploadMediaRequest
	GetMediaMetaData() *string
	SetOverwrite(v bool) *CreateUploadMediaRequest
	GetOverwrite() *bool
	SetProjectId(v string) *CreateUploadMediaRequest
	GetProjectId() *string
	SetStorageLocation(v string) *CreateUploadMediaRequest
	GetStorageLocation() *string
	SetUserData(v string) *CreateUploadMediaRequest
	GetUserData() *string
}

type CreateUploadMediaRequest struct {
	// The **business configuration JSON**, which includes ProductionId and FolderId.
	//
	// example:
	//
	// {"ProductionId": "pd_***", "FolderId": "fd_***"}
	BizConfig *string `json:"BizConfig,omitempty" xml:"BizConfig,omitempty"`
	// The upload credential type. Valid values:
	//
	// - STS_TOKEN: Default value. Used for direct upload by using the OSS SDK.
	//
	// - POST_POLICY: Used for form-based upload.
	//
	// - PRESIGNED_URL: Used for pre-signed PUT upload.
	//
	// - UPLOAD_TICKET: Ticket mode. The actual credential is issued only when the ticket is exchanged.
	//
	// example:
	//
	// STS_TOKEN
	CredentialType *string `json:"CredentialType,omitempty" xml:"CredentialType,omitempty"`
	// The entity ID. Default value: AiSaasMediaAsset. You can ignore this parameter for general calls.
	//
	// example:
	//
	// AiSaasMediaAsset
	EntityId *string `json:"EntityId,omitempty" xml:"EntityId,omitempty"`
	// The file information, formatted as a JSON string. This parameter is required when creating a new media asset. The Type field is required and valid values are video, audio, and image. Optional fields include Name (file name), Ext (file name extension without the dot), and Size (file size in bytes). This parameter can be omitted when overwriting an existing media asset (Overwrite=true). If omitted, the original media asset type and source file name extension are used.
	//
	// example:
	//
	// {"Type":"video","Name":"demo.mp4","Ext":"mp4","Size":10485760}
	FileInfo *string `json:"FileInfo,omitempty" xml:"FileInfo,omitempty"`
	// The ID of the existing media asset. This parameter is required when Overwrite is set to true for overwriting an existing media asset. When CredentialType is set to UPLOAD_TICKET, this parameter indicates a ticket exchange. Do not specify this parameter in other credential modes.
	//
	// example:
	//
	// b7e94fc0e*****6e7c5486601
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The media metadata, formatted as a JSON string. This parameter is required when creating a new media asset. It can include the following fields: Title (title, defaults to FileInfo.Name if not specified), Description, CateId (category ID), Tags (comma-separated), BusinessType (falls back to general for invalid values), CoverURL, DynamicMetaData (JSON string, such as ProductionId), ReferenceId (external reference ID), and RegisterConfig (object containing SearchLibName to specify the search library). This parameter can be omitted when overwriting an existing media asset.
	//
	// example:
	//
	// {"Title":"demo","Description":"test","Tags":"test,demo","BusinessType":"general","DynamicMetaData":"{\"ProductionId\":\"pd_123456\"}"}
	MediaMetaData *string `json:"MediaMetaData,omitempty" xml:"MediaMetaData,omitempty"`
	// Specifies whether to overwrite the existing media asset. Default value: false. If this parameter is set to true, MediaId is required. The original media asset is reset by clearing old files, snapshots, and analysis artifacts, and its status is set to uploading. Then, credentials are reissued as if it were the first upload.
	//
	// example:
	//
	// true
	Overwrite *bool `json:"Overwrite,omitempty" xml:"Overwrite,omitempty"`
	// The project ID. This parameter has the highest priority and is written to dynamicMetaData.ProductionId, overwriting the value with the same name in DynamicMetaData. It is automatically paired with the default folder fd__default. Only the default entity is supported. If a non-default entity is specified, an InvalidParameter error is returned. If this parameter is not specified, the system falls back to retrieving ProductionId from the existing data.
	//
	// example:
	//
	// pd_123456
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The specified storage location in the bucket.endpoint format. If this parameter is not specified, the default bucket selection policy is used.
	//
	// example:
	//
	// yike-shared-ap-southeast-1-1.oss-ap-southeast-1.aliyuncs.com
	StorageLocation *string `json:"StorageLocation,omitempty" xml:"StorageLocation,omitempty"`
	// The custom user data, formatted as a JSON string.
	//
	// example:
	//
	// {"bizId":"order-123"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s CreateUploadMediaRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateUploadMediaRequest) GoString() string {
	return s.String()
}

func (s *CreateUploadMediaRequest) GetBizConfig() *string {
	return s.BizConfig
}

func (s *CreateUploadMediaRequest) GetCredentialType() *string {
	return s.CredentialType
}

func (s *CreateUploadMediaRequest) GetEntityId() *string {
	return s.EntityId
}

func (s *CreateUploadMediaRequest) GetFileInfo() *string {
	return s.FileInfo
}

func (s *CreateUploadMediaRequest) GetMediaId() *string {
	return s.MediaId
}

func (s *CreateUploadMediaRequest) GetMediaMetaData() *string {
	return s.MediaMetaData
}

func (s *CreateUploadMediaRequest) GetOverwrite() *bool {
	return s.Overwrite
}

func (s *CreateUploadMediaRequest) GetProjectId() *string {
	return s.ProjectId
}

func (s *CreateUploadMediaRequest) GetStorageLocation() *string {
	return s.StorageLocation
}

func (s *CreateUploadMediaRequest) GetUserData() *string {
	return s.UserData
}

func (s *CreateUploadMediaRequest) SetBizConfig(v string) *CreateUploadMediaRequest {
	s.BizConfig = &v
	return s
}

func (s *CreateUploadMediaRequest) SetCredentialType(v string) *CreateUploadMediaRequest {
	s.CredentialType = &v
	return s
}

func (s *CreateUploadMediaRequest) SetEntityId(v string) *CreateUploadMediaRequest {
	s.EntityId = &v
	return s
}

func (s *CreateUploadMediaRequest) SetFileInfo(v string) *CreateUploadMediaRequest {
	s.FileInfo = &v
	return s
}

func (s *CreateUploadMediaRequest) SetMediaId(v string) *CreateUploadMediaRequest {
	s.MediaId = &v
	return s
}

func (s *CreateUploadMediaRequest) SetMediaMetaData(v string) *CreateUploadMediaRequest {
	s.MediaMetaData = &v
	return s
}

func (s *CreateUploadMediaRequest) SetOverwrite(v bool) *CreateUploadMediaRequest {
	s.Overwrite = &v
	return s
}

func (s *CreateUploadMediaRequest) SetProjectId(v string) *CreateUploadMediaRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateUploadMediaRequest) SetStorageLocation(v string) *CreateUploadMediaRequest {
	s.StorageLocation = &v
	return s
}

func (s *CreateUploadMediaRequest) SetUserData(v string) *CreateUploadMediaRequest {
	s.UserData = &v
	return s
}

func (s *CreateUploadMediaRequest) Validate() error {
	return dara.Validate(s)
}
