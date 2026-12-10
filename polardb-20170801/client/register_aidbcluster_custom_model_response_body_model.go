// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRegisterAIDBClusterCustomModelResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCreated(v bool) *RegisterAIDBClusterCustomModelResponseBody
	GetCreated() *bool
	SetDisplayModelName(v string) *RegisterAIDBClusterCustomModelResponseBody
	GetDisplayModelName() *string
	SetImageImportStatus(v string) *RegisterAIDBClusterCustomModelResponseBody
	GetImageImportStatus() *string
	SetModelId(v int64) *RegisterAIDBClusterCustomModelResponseBody
	GetModelId() *int64
	SetModelName(v string) *RegisterAIDBClusterCustomModelResponseBody
	GetModelName() *string
	SetModelType(v string) *RegisterAIDBClusterCustomModelResponseBody
	GetModelType() *string
	SetOssPath(v string) *RegisterAIDBClusterCustomModelResponseBody
	GetOssPath() *string
	SetPfsInstanceId(v string) *RegisterAIDBClusterCustomModelResponseBody
	GetPfsInstanceId() *string
	SetPfsPath(v string) *RegisterAIDBClusterCustomModelResponseBody
	GetPfsPath() *string
	SetPublicWeightId(v string) *RegisterAIDBClusterCustomModelResponseBody
	GetPublicWeightId() *string
	SetRequestId(v string) *RegisterAIDBClusterCustomModelResponseBody
	GetRequestId() *string
	SetSource(v string) *RegisterAIDBClusterCustomModelResponseBody
	GetSource() *string
}

type RegisterAIDBClusterCustomModelResponseBody struct {
	// Indicates whether a new registration is created. A value of false indicates that an existing registration is updated.
	//
	// example:
	//
	// true
	Created *bool `json:"Created,omitempty" xml:"Created,omitempty"`
	// The display name and the initial name for client invocation.
	//
	// example:
	//
	// my-qwen3
	DisplayModelName *string `json:"DisplayModelName,omitempty" xml:"DisplayModelName,omitempty"`
	// The image import status. The initial value is Importing after registration with an image.
	//
	// example:
	//
	// Importing
	ImageImportStatus *string `json:"ImageImportStatus,omitempty" xml:"ImageImportStatus,omitempty"`
	// The model registration ID.
	//
	// example:
	//
	// 123456
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The custom model registration key.
	//
	// example:
	//
	// Qwen3-32B
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The model type.
	//
	// example:
	//
	// custom
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The normalized OSS path.
	//
	// example:
	//
	// /my-model-bucket/models/qwen3
	OssPath *string `json:"OssPath,omitempty" xml:"OssPath,omitempty"`
	// The ID of the AI cache instance for the PFS source.
	//
	// example:
	//
	// pfs-example
	PfsInstanceId *string `json:"PfsInstanceId,omitempty" xml:"PfsInstanceId,omitempty"`
	// The absolute weight directory for the PFS source.
	//
	// example:
	//
	// /weights/my-qwen
	PfsPath *string `json:"PfsPath,omitempty" xml:"PfsPath,omitempty"`
	// The model name in the public weight directory.
	//
	// example:
	//
	// qwen3.6-plus
	PublicWeightId *string `json:"PublicWeightId,omitempty" xml:"PublicWeightId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 3AA6E0E4-1234-5678-90AB-1234567890AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The effective weight source.
	//
	// example:
	//
	// pfs
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
}

func (s RegisterAIDBClusterCustomModelResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RegisterAIDBClusterCustomModelResponseBody) GoString() string {
	return s.String()
}

func (s *RegisterAIDBClusterCustomModelResponseBody) GetCreated() *bool {
	return s.Created
}

func (s *RegisterAIDBClusterCustomModelResponseBody) GetDisplayModelName() *string {
	return s.DisplayModelName
}

func (s *RegisterAIDBClusterCustomModelResponseBody) GetImageImportStatus() *string {
	return s.ImageImportStatus
}

func (s *RegisterAIDBClusterCustomModelResponseBody) GetModelId() *int64 {
	return s.ModelId
}

func (s *RegisterAIDBClusterCustomModelResponseBody) GetModelName() *string {
	return s.ModelName
}

func (s *RegisterAIDBClusterCustomModelResponseBody) GetModelType() *string {
	return s.ModelType
}

func (s *RegisterAIDBClusterCustomModelResponseBody) GetOssPath() *string {
	return s.OssPath
}

func (s *RegisterAIDBClusterCustomModelResponseBody) GetPfsInstanceId() *string {
	return s.PfsInstanceId
}

func (s *RegisterAIDBClusterCustomModelResponseBody) GetPfsPath() *string {
	return s.PfsPath
}

func (s *RegisterAIDBClusterCustomModelResponseBody) GetPublicWeightId() *string {
	return s.PublicWeightId
}

func (s *RegisterAIDBClusterCustomModelResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RegisterAIDBClusterCustomModelResponseBody) GetSource() *string {
	return s.Source
}

func (s *RegisterAIDBClusterCustomModelResponseBody) SetCreated(v bool) *RegisterAIDBClusterCustomModelResponseBody {
	s.Created = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelResponseBody) SetDisplayModelName(v string) *RegisterAIDBClusterCustomModelResponseBody {
	s.DisplayModelName = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelResponseBody) SetImageImportStatus(v string) *RegisterAIDBClusterCustomModelResponseBody {
	s.ImageImportStatus = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelResponseBody) SetModelId(v int64) *RegisterAIDBClusterCustomModelResponseBody {
	s.ModelId = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelResponseBody) SetModelName(v string) *RegisterAIDBClusterCustomModelResponseBody {
	s.ModelName = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelResponseBody) SetModelType(v string) *RegisterAIDBClusterCustomModelResponseBody {
	s.ModelType = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelResponseBody) SetOssPath(v string) *RegisterAIDBClusterCustomModelResponseBody {
	s.OssPath = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelResponseBody) SetPfsInstanceId(v string) *RegisterAIDBClusterCustomModelResponseBody {
	s.PfsInstanceId = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelResponseBody) SetPfsPath(v string) *RegisterAIDBClusterCustomModelResponseBody {
	s.PfsPath = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelResponseBody) SetPublicWeightId(v string) *RegisterAIDBClusterCustomModelResponseBody {
	s.PublicWeightId = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelResponseBody) SetRequestId(v string) *RegisterAIDBClusterCustomModelResponseBody {
	s.RequestId = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelResponseBody) SetSource(v string) *RegisterAIDBClusterCustomModelResponseBody {
	s.Source = &v
	return s
}

func (s *RegisterAIDBClusterCustomModelResponseBody) Validate() error {
	return dara.Validate(s)
}
