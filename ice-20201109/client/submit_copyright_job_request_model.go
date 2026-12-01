// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitCopyrightJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *SubmitCopyrightJobRequest
	GetDescription() *string
	SetInput(v *SubmitCopyrightJobRequestInput) *SubmitCopyrightJobRequest
	GetInput() *SubmitCopyrightJobRequestInput
	SetLevel(v int64) *SubmitCopyrightJobRequest
	GetLevel() *int64
	SetMessage(v string) *SubmitCopyrightJobRequest
	GetMessage() *string
	SetOutput(v *SubmitCopyrightJobRequestOutput) *SubmitCopyrightJobRequest
	GetOutput() *SubmitCopyrightJobRequestOutput
	SetParams(v string) *SubmitCopyrightJobRequest
	GetParams() *string
	SetStartTime(v int64) *SubmitCopyrightJobRequest
	GetStartTime() *int64
	SetTotalTime(v int64) *SubmitCopyrightJobRequest
	GetTotalTime() *int64
	SetUserData(v string) *SubmitCopyrightJobRequest
	GetUserData() *string
}

type SubmitCopyrightJobRequest struct {
	// The description of the watermark information.
	//
	// example:
	//
	// Task description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The video file to which the watermark is to be added.
	//
	// > - The region of the OSS file or media asset must be the same as the region of the current IMS.
	//
	// This parameter is required.
	Input *SubmitCopyrightJobRequestInput `json:"Input,omitempty" xml:"Input,omitempty" type:"Struct"`
	// The watermark level, which indicates the embedding channel. Valid values: 0 (0u), 1 (1uv), and 2 (2yuv).
	//
	// example:
	//
	// 0
	Level *int64 `json:"Level,omitempty" xml:"Level,omitempty"`
	// The watermark information to be added.
	//
	// This parameter is required.
	//
	// example:
	//
	// Copyright watermark test
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The URL of the output file.
	//
	// > - The region of OSS must be the same as the region of the current IMS.
	//
	// This parameter is required.
	Output *SubmitCopyrightJobRequestOutput `json:"Output,omitempty" xml:"Output,omitempty" type:"Struct"`
	// The parameters of the watermark job, in the JSON string format. The following parameters are supported:
	//
	// - algoType: the algorithm type. Default value: v1.
	//
	//   - v1: long video copyright watermark, which supports only videos longer than 3 minutes.
	//
	//   - v2: short video copyright watermark.
	//
	// example:
	//
	// {"algoType":"v2"}
	Params *string `json:"Params,omitempty" xml:"Params,omitempty"`
	// The start time of the watermark, in seconds. If you do not specify this parameter, the default value is 0.
	//
	// example:
	//
	// 0
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The end time of the watermark, in seconds. If you do not specify this parameter, the default value is the duration of the video.
	//
	// example:
	//
	// 10
	TotalTime *int64 `json:"TotalTime,omitempty" xml:"TotalTime,omitempty"`
	// The user-defined data, with a maximum length of 1,024 bytes.
	//
	// example:
	//
	// 123
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitCopyrightJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitCopyrightJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitCopyrightJobRequest) GetDescription() *string {
	return s.Description
}

func (s *SubmitCopyrightJobRequest) GetInput() *SubmitCopyrightJobRequestInput {
	return s.Input
}

func (s *SubmitCopyrightJobRequest) GetLevel() *int64 {
	return s.Level
}

func (s *SubmitCopyrightJobRequest) GetMessage() *string {
	return s.Message
}

func (s *SubmitCopyrightJobRequest) GetOutput() *SubmitCopyrightJobRequestOutput {
	return s.Output
}

func (s *SubmitCopyrightJobRequest) GetParams() *string {
	return s.Params
}

func (s *SubmitCopyrightJobRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *SubmitCopyrightJobRequest) GetTotalTime() *int64 {
	return s.TotalTime
}

func (s *SubmitCopyrightJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitCopyrightJobRequest) SetDescription(v string) *SubmitCopyrightJobRequest {
	s.Description = &v
	return s
}

func (s *SubmitCopyrightJobRequest) SetInput(v *SubmitCopyrightJobRequestInput) *SubmitCopyrightJobRequest {
	s.Input = v
	return s
}

func (s *SubmitCopyrightJobRequest) SetLevel(v int64) *SubmitCopyrightJobRequest {
	s.Level = &v
	return s
}

func (s *SubmitCopyrightJobRequest) SetMessage(v string) *SubmitCopyrightJobRequest {
	s.Message = &v
	return s
}

func (s *SubmitCopyrightJobRequest) SetOutput(v *SubmitCopyrightJobRequestOutput) *SubmitCopyrightJobRequest {
	s.Output = v
	return s
}

func (s *SubmitCopyrightJobRequest) SetParams(v string) *SubmitCopyrightJobRequest {
	s.Params = &v
	return s
}

func (s *SubmitCopyrightJobRequest) SetStartTime(v int64) *SubmitCopyrightJobRequest {
	s.StartTime = &v
	return s
}

func (s *SubmitCopyrightJobRequest) SetTotalTime(v int64) *SubmitCopyrightJobRequest {
	s.TotalTime = &v
	return s
}

func (s *SubmitCopyrightJobRequest) SetUserData(v string) *SubmitCopyrightJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitCopyrightJobRequest) Validate() error {
	if s.Input != nil {
		if err := s.Input.Validate(); err != nil {
			return err
		}
	}
	if s.Output != nil {
		if err := s.Output.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitCopyrightJobRequestInput struct {
	// The information about the input file. Both OSS URLs and media asset IDs are supported.
	//
	// The OSS URL rules are as follows:
	//
	// 1. oss://bucket/object
	//
	// 2. http(s)://bucket.oss-[regionId].aliyuncs.com/object
	//
	// In the URLs, bucket is the name of the OSS bucket that is in the same region as the current project, and object is the file path.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://bucket/object
	Media *string `json:"Media,omitempty" xml:"Media,omitempty"`
	// The type of the input file. Valid values:
	//
	// 1. OSS: the URL of the OSS file.
	//
	// 2. Media: the ID of the media asset.
	//
	// This parameter is required.
	//
	// example:
	//
	// OSS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitCopyrightJobRequestInput) String() string {
	return dara.Prettify(s)
}

func (s SubmitCopyrightJobRequestInput) GoString() string {
	return s.String()
}

func (s *SubmitCopyrightJobRequestInput) GetMedia() *string {
	return s.Media
}

func (s *SubmitCopyrightJobRequestInput) GetType() *string {
	return s.Type
}

func (s *SubmitCopyrightJobRequestInput) SetMedia(v string) *SubmitCopyrightJobRequestInput {
	s.Media = &v
	return s
}

func (s *SubmitCopyrightJobRequestInput) SetType(v string) *SubmitCopyrightJobRequestInput {
	s.Type = &v
	return s
}

func (s *SubmitCopyrightJobRequestInput) Validate() error {
	return dara.Validate(s)
}

type SubmitCopyrightJobRequestOutput struct {
	// The information about the output file. Only OSS URLs are supported. The OSS URL rules are as follows:
	//
	// 1. oss://bucket/object
	//
	// 2. http(s)://bucket.oss-[regionId].aliyuncs.com/object
	//
	// In the URLs, bucket is the name of the OSS bucket that is in the same region as the current project, and object is the file path.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://test-bucket/output.mp4
	Media *string `json:"Media,omitempty" xml:"Media,omitempty"`
	// The type of the output file. Valid values:
	//
	// 1. OSS: the URL of the OSS file.
	//
	// This parameter is required.
	//
	// example:
	//
	// OSS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitCopyrightJobRequestOutput) String() string {
	return dara.Prettify(s)
}

func (s SubmitCopyrightJobRequestOutput) GoString() string {
	return s.String()
}

func (s *SubmitCopyrightJobRequestOutput) GetMedia() *string {
	return s.Media
}

func (s *SubmitCopyrightJobRequestOutput) GetType() *string {
	return s.Type
}

func (s *SubmitCopyrightJobRequestOutput) SetMedia(v string) *SubmitCopyrightJobRequestOutput {
	s.Media = &v
	return s
}

func (s *SubmitCopyrightJobRequestOutput) SetType(v string) *SubmitCopyrightJobRequestOutput {
	s.Type = &v
	return s
}

func (s *SubmitCopyrightJobRequestOutput) Validate() error {
	return dara.Validate(s)
}
