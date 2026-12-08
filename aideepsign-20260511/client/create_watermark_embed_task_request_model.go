// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWatermarkEmbedTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateWatermarkEmbedTaskRequest
	GetClientToken() *string
	SetFileType(v string) *CreateWatermarkEmbedTaskRequest
	GetFileType() *string
	SetFileUrl(v string) *CreateWatermarkEmbedTaskRequest
	GetFileUrl() *string
	SetLevel(v string) *CreateWatermarkEmbedTaskRequest
	GetLevel() *string
	SetReserved(v string) *CreateWatermarkEmbedTaskRequest
	GetReserved() *string
	SetWatermarkContent(v string) *CreateWatermarkEmbedTaskRequest
	GetWatermarkContent() *string
}

type CreateWatermarkEmbedTaskRequest struct {
	// The reserved idempotency field, which is currently not supported. Passing this field does not cause an error, but it does not take effect for idempotency.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B3FF3898
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The file type. Valid values: image, video, and audio. The value must match the actual file type. When the input is an audio file, the output is always in WAV format.
	//
	// This parameter is required.
	//
	// example:
	//
	// video
	FileType *string `json:"FileType,omitempty" xml:"FileType,omitempty"`
	// The URL of the file to be processed. The URL must be publicly accessible. Provide a presigned URL of an Alibaba Cloud OSS object in the same region as the called site (Hangzhou site -> regions in the Chinese mainland, Singapore site -> ap-southeast-1). For more information, see the request description.
	//
	// example:
	//
	// https://example.com/demo.mp4
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// The embedding strength. Valid values: integers from 0 to 3. A higher strength indicates better robustness but lower visual quality.
	//
	// This parameter is required.
	//
	// example:
	//
	// "1"
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
	// Deprecated
	//
	// The reserved field, which currently has no valid values. Do not pass this field when calling the operation.
	//
	// example:
	//
	// ""
	Reserved *string `json:"Reserved,omitempty" xml:"Reserved,omitempty"`
	// The content of the watermark. This text can be restored from the embedded output by calling the extraction operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// wm-e2e-85970647
	WatermarkContent *string `json:"WatermarkContent,omitempty" xml:"WatermarkContent,omitempty"`
}

func (s CreateWatermarkEmbedTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWatermarkEmbedTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateWatermarkEmbedTaskRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateWatermarkEmbedTaskRequest) GetFileType() *string {
	return s.FileType
}

func (s *CreateWatermarkEmbedTaskRequest) GetFileUrl() *string {
	return s.FileUrl
}

func (s *CreateWatermarkEmbedTaskRequest) GetLevel() *string {
	return s.Level
}

func (s *CreateWatermarkEmbedTaskRequest) GetReserved() *string {
	return s.Reserved
}

func (s *CreateWatermarkEmbedTaskRequest) GetWatermarkContent() *string {
	return s.WatermarkContent
}

func (s *CreateWatermarkEmbedTaskRequest) SetClientToken(v string) *CreateWatermarkEmbedTaskRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateWatermarkEmbedTaskRequest) SetFileType(v string) *CreateWatermarkEmbedTaskRequest {
	s.FileType = &v
	return s
}

func (s *CreateWatermarkEmbedTaskRequest) SetFileUrl(v string) *CreateWatermarkEmbedTaskRequest {
	s.FileUrl = &v
	return s
}

func (s *CreateWatermarkEmbedTaskRequest) SetLevel(v string) *CreateWatermarkEmbedTaskRequest {
	s.Level = &v
	return s
}

func (s *CreateWatermarkEmbedTaskRequest) SetReserved(v string) *CreateWatermarkEmbedTaskRequest {
	s.Reserved = &v
	return s
}

func (s *CreateWatermarkEmbedTaskRequest) SetWatermarkContent(v string) *CreateWatermarkEmbedTaskRequest {
	s.WatermarkContent = &v
	return s
}

func (s *CreateWatermarkEmbedTaskRequest) Validate() error {
	return dara.Validate(s)
}
