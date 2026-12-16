// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoEnhanceJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetHeight(v int32) *SubmitVideoEnhanceJobRequest
	GetHeight() *int32
	SetInput(v string) *SubmitVideoEnhanceJobRequest
	GetInput() *string
	SetJobParams(v string) *SubmitVideoEnhanceJobRequest
	GetJobParams() *string
	SetModel(v string) *SubmitVideoEnhanceJobRequest
	GetModel() *string
	SetName(v string) *SubmitVideoEnhanceJobRequest
	GetName() *string
	SetOutput(v string) *SubmitVideoEnhanceJobRequest
	GetOutput() *string
	SetTargetShortEdge(v int32) *SubmitVideoEnhanceJobRequest
	GetTargetShortEdge() *int32
	SetUserData(v string) *SubmitVideoEnhanceJobRequest
	GetUserData() *string
	SetWidth(v int32) *SubmitVideoEnhanceJobRequest
	GetWidth() *int32
}

type SubmitVideoEnhanceJobRequest struct {
	// The height of the output resolution in pixels. Valid values: 240 to 1920. This parameter must be used together with Width and cannot be specified together with TargetShortEdge.
	//
	// example:
	//
	// 1080
	Height *int32 `json:"Height,omitempty" xml:"Height,omitempty"`
	// The input video configuration. The value is a JSON string that contains the following fields:
	//
	// - Type: the input type. Valid values: `OSS` (an OSS storage path) and `Media` (a media asset ID).
	//
	// - Media: the OSS path or media asset ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Type":"OSS","Media":"oss://bucket/path.mp4"}
	//
	// {"Type":"Media","Media":"<Media asset ID>"}
	Input *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// The job parameters. The value is a JSON string that contains the following fields:
	//
	// - OutputFormat: the output format. Valid values: `mp4` and `mov`.
	//
	// - EncodeParams: the encoding parameters. This is an object that contains the following fields: Codec (the codec, valid values: `H264` and `H265`) and Bitrate (the target bitrate in Mbit/s, valid values: 1 to 100).
	//
	// example:
	//
	// { "EncodeParams": {"Codec": "H265","Bitrate": 5 },"OutputFormat":"mov“}
	JobParams *string `json:"JobParams,omitempty" xml:"JobParams,omitempty"`
	// The enhancement model. Set the value to `WonderVSR-Pro`, which is the proprietary generative enhancement model of Wanjing Yike.
	//
	// example:
	//
	// WonderVSR-Pro
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The name of the task.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The output configuration. The value is a JSON string that contains the following fields:
	//
	// - Type: the output type, which specifies the storage destination for the generated result. Valid values: `Auto` (automatically registers the result as a media asset in Wanjing Yike) and `OSS` (a custom Alibaba Cloud OSS path).
	//
	// - Media: the OSS path. This field is required when Type is set to `OSS`.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Type":"Auto"}
	//
	// {"Type":"OSS","Media":"oss://bucket/path.mp4"}
	Output *string `json:"Output,omitempty" xml:"Output,omitempty"`
	// The target short edge of the resolution. Valid values: `720` and `1080`.
	//
	// > This parameter is required if Width and Height are not specified. In this case, the system automatically calculates the output Width and Height based on the aspect ratio of the input video.
	//
	// example:
	//
	// 720
	TargetShortEdge *int32 `json:"TargetShortEdge,omitempty" xml:"TargetShortEdge,omitempty"`
	// The custom user data. The value is a JSON string that is returned as-is in the callback result.
	//
	// The system reserves the NotifyAddress field, which specifies the callback URL. The system sends a callback request to this URL after the task is completed.
	//
	// example:
	//
	// {"NotifyAddress": "http://xxx.callback.url"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
	// The width of the output resolution in pixels. Valid values: 240 to 1920. This parameter must be used together with Height and cannot be specified together with TargetShortEdge.
	//
	// example:
	//
	// 1920
	Width *int32 `json:"Width,omitempty" xml:"Width,omitempty"`
}

func (s SubmitVideoEnhanceJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoEnhanceJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitVideoEnhanceJobRequest) GetHeight() *int32 {
	return s.Height
}

func (s *SubmitVideoEnhanceJobRequest) GetInput() *string {
	return s.Input
}

func (s *SubmitVideoEnhanceJobRequest) GetJobParams() *string {
	return s.JobParams
}

func (s *SubmitVideoEnhanceJobRequest) GetModel() *string {
	return s.Model
}

func (s *SubmitVideoEnhanceJobRequest) GetName() *string {
	return s.Name
}

func (s *SubmitVideoEnhanceJobRequest) GetOutput() *string {
	return s.Output
}

func (s *SubmitVideoEnhanceJobRequest) GetTargetShortEdge() *int32 {
	return s.TargetShortEdge
}

func (s *SubmitVideoEnhanceJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitVideoEnhanceJobRequest) GetWidth() *int32 {
	return s.Width
}

func (s *SubmitVideoEnhanceJobRequest) SetHeight(v int32) *SubmitVideoEnhanceJobRequest {
	s.Height = &v
	return s
}

func (s *SubmitVideoEnhanceJobRequest) SetInput(v string) *SubmitVideoEnhanceJobRequest {
	s.Input = &v
	return s
}

func (s *SubmitVideoEnhanceJobRequest) SetJobParams(v string) *SubmitVideoEnhanceJobRequest {
	s.JobParams = &v
	return s
}

func (s *SubmitVideoEnhanceJobRequest) SetModel(v string) *SubmitVideoEnhanceJobRequest {
	s.Model = &v
	return s
}

func (s *SubmitVideoEnhanceJobRequest) SetName(v string) *SubmitVideoEnhanceJobRequest {
	s.Name = &v
	return s
}

func (s *SubmitVideoEnhanceJobRequest) SetOutput(v string) *SubmitVideoEnhanceJobRequest {
	s.Output = &v
	return s
}

func (s *SubmitVideoEnhanceJobRequest) SetTargetShortEdge(v int32) *SubmitVideoEnhanceJobRequest {
	s.TargetShortEdge = &v
	return s
}

func (s *SubmitVideoEnhanceJobRequest) SetUserData(v string) *SubmitVideoEnhanceJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitVideoEnhanceJobRequest) SetWidth(v int32) *SubmitVideoEnhanceJobRequest {
	s.Width = &v
	return s
}

func (s *SubmitVideoEnhanceJobRequest) Validate() error {
	return dara.Validate(s)
}
