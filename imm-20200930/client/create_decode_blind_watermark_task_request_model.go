// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDecodeBlindWatermarkTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImageQuality(v int32) *CreateDecodeBlindWatermarkTaskRequest
	GetImageQuality() *int32
	SetModel(v string) *CreateDecodeBlindWatermarkTaskRequest
	GetModel() *string
	SetNotification(v *Notification) *CreateDecodeBlindWatermarkTaskRequest
	GetNotification() *Notification
	SetOriginalImageURI(v string) *CreateDecodeBlindWatermarkTaskRequest
	GetOriginalImageURI() *string
	SetProjectName(v string) *CreateDecodeBlindWatermarkTaskRequest
	GetProjectName() *string
	SetSourceURI(v string) *CreateDecodeBlindWatermarkTaskRequest
	GetSourceURI() *string
	SetStrengthLevel(v string) *CreateDecodeBlindWatermarkTaskRequest
	GetStrengthLevel() *string
	SetTargetURI(v string) *CreateDecodeBlindWatermarkTaskRequest
	GetTargetURI() *string
	SetUserData(v string) *CreateDecodeBlindWatermarkTaskRequest
	GetUserData() *string
	SetWatermarkType(v string) *CreateDecodeBlindWatermarkTaskRequest
	GetWatermarkType() *string
}

type CreateDecodeBlindWatermarkTaskRequest struct {
	// A parameter from the legacy DecodeBlindWatermark operation. The quality of the output image. Valid values: 70 to 100. Default value: 90.
	//
	// A higher quality value results in a larger image size and better watermark extraction quality.
	//
	// example:
	//
	// 90
	ImageQuality *int32 `json:"ImageQuality,omitempty" xml:"ImageQuality,omitempty"`
	// A parameter from the legacy DecodeBlindWatermark operation. The watermark algorithm model. Valid values: FFT, FFT_FULL, DWT, and DWT_IBG. Default value: FFT.
	//
	// If this parameter is left empty, the new version is used. Otherwise, the legacy version is used.
	//
	// example:
	//
	// FFT
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The message notification configuration. For more information, click Notification. For the format of asynchronous notification messages, see [Asynchronous notification message format](https://help.aliyun.com/document_detail/2743997.html).
	Notification *Notification `json:"Notification,omitempty" xml:"Notification,omitempty"`
	// A parameter from the legacy DecodeBlindWatermark operation. The OSS URI of the image before the blind watermark is added.
	//
	// You do not need to set this parameter when the Model parameter is set to DWT or DWT_IBG.
	//
	// The OSS URL format is `oss://<bucket>/<object>`, where `<bucket>` is the name of the OSS bucket that resides in the same region as the current project, and `<object>` is the full path of the file including the file name extension.
	//
	// example:
	//
	// oss://imm-test/testcases/watermarktestbefore.jpg
	OriginalImageURI *string `json:"OriginalImageURI,omitempty" xml:"OriginalImageURI,omitempty"`
	// The name of the project. For more information, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
	//
	// 	Notice: The project name must be the same as the one used when adding the blind watermark ([EncodeBlindWatermark](https://help.aliyun.com/document_detail/2743655.html)). Otherwise, the extraction fails.
	//
	// This parameter is required.
	//
	// example:
	//
	// immtest
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The OSS URL of the image.
	//
	// The OSS URL format is `oss://<bucket>/<object>`, where `<bucket>` is the name of the OSS bucket that resides in the same region as the current project, and `<object>` is the full path of the file including the file name extension.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://target/sampleobject.jpg
	SourceURI *string `json:"SourceURI,omitempty" xml:"SourceURI,omitempty"`
	// The extraction level of the watermark, which controls the extraction precision. A higher level increases the processing time but improves the extraction quality. Valid values:
	//
	// - low
	//
	// - medium
	//
	// - high
	//
	// example:
	//
	// low
	StrengthLevel *string `json:"StrengthLevel,omitempty" xml:"StrengthLevel,omitempty"`
	// A parameter from the legacy DecodeBlindWatermark operation. The OSS URI where the image is saved after the blind watermark is extracted.
	//
	// The OSS URL format is `oss://<bucket>/<object>`, where `<bucket>` is the name of the OSS bucket that resides in the same region as the current project, and `<object>` is the full path of the file including the file name extension.
	//
	// example:
	//
	// oss://target/targetobject.jpg
	TargetURI *string `json:"TargetURI,omitempty" xml:"TargetURI,omitempty"`
	// The user-defined data. This data is returned in asynchronous message notifications to help you associate and process the notifications in your system. The maximum length is 2,048 bytes.
	//
	// example:
	//
	// test-data
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
	// The type of the embedded watermark. Valid values:
	//
	// - text
	//
	// Image watermarks are not supported. Therefore, you can only set this parameter to text.
	//
	// example:
	//
	// text
	WatermarkType *string `json:"WatermarkType,omitempty" xml:"WatermarkType,omitempty"`
}

func (s CreateDecodeBlindWatermarkTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDecodeBlindWatermarkTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateDecodeBlindWatermarkTaskRequest) GetImageQuality() *int32 {
	return s.ImageQuality
}

func (s *CreateDecodeBlindWatermarkTaskRequest) GetModel() *string {
	return s.Model
}

func (s *CreateDecodeBlindWatermarkTaskRequest) GetNotification() *Notification {
	return s.Notification
}

func (s *CreateDecodeBlindWatermarkTaskRequest) GetOriginalImageURI() *string {
	return s.OriginalImageURI
}

func (s *CreateDecodeBlindWatermarkTaskRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateDecodeBlindWatermarkTaskRequest) GetSourceURI() *string {
	return s.SourceURI
}

func (s *CreateDecodeBlindWatermarkTaskRequest) GetStrengthLevel() *string {
	return s.StrengthLevel
}

func (s *CreateDecodeBlindWatermarkTaskRequest) GetTargetURI() *string {
	return s.TargetURI
}

func (s *CreateDecodeBlindWatermarkTaskRequest) GetUserData() *string {
	return s.UserData
}

func (s *CreateDecodeBlindWatermarkTaskRequest) GetWatermarkType() *string {
	return s.WatermarkType
}

func (s *CreateDecodeBlindWatermarkTaskRequest) SetImageQuality(v int32) *CreateDecodeBlindWatermarkTaskRequest {
	s.ImageQuality = &v
	return s
}

func (s *CreateDecodeBlindWatermarkTaskRequest) SetModel(v string) *CreateDecodeBlindWatermarkTaskRequest {
	s.Model = &v
	return s
}

func (s *CreateDecodeBlindWatermarkTaskRequest) SetNotification(v *Notification) *CreateDecodeBlindWatermarkTaskRequest {
	s.Notification = v
	return s
}

func (s *CreateDecodeBlindWatermarkTaskRequest) SetOriginalImageURI(v string) *CreateDecodeBlindWatermarkTaskRequest {
	s.OriginalImageURI = &v
	return s
}

func (s *CreateDecodeBlindWatermarkTaskRequest) SetProjectName(v string) *CreateDecodeBlindWatermarkTaskRequest {
	s.ProjectName = &v
	return s
}

func (s *CreateDecodeBlindWatermarkTaskRequest) SetSourceURI(v string) *CreateDecodeBlindWatermarkTaskRequest {
	s.SourceURI = &v
	return s
}

func (s *CreateDecodeBlindWatermarkTaskRequest) SetStrengthLevel(v string) *CreateDecodeBlindWatermarkTaskRequest {
	s.StrengthLevel = &v
	return s
}

func (s *CreateDecodeBlindWatermarkTaskRequest) SetTargetURI(v string) *CreateDecodeBlindWatermarkTaskRequest {
	s.TargetURI = &v
	return s
}

func (s *CreateDecodeBlindWatermarkTaskRequest) SetUserData(v string) *CreateDecodeBlindWatermarkTaskRequest {
	s.UserData = &v
	return s
}

func (s *CreateDecodeBlindWatermarkTaskRequest) SetWatermarkType(v string) *CreateDecodeBlindWatermarkTaskRequest {
	s.WatermarkType = &v
	return s
}

func (s *CreateDecodeBlindWatermarkTaskRequest) Validate() error {
	if s.Notification != nil {
		if err := s.Notification.Validate(); err != nil {
			return err
		}
	}
	return nil
}
