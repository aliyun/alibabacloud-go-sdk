// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitCopyrightJobShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *SubmitCopyrightJobShrinkRequest
	GetDescription() *string
	SetInputShrink(v string) *SubmitCopyrightJobShrinkRequest
	GetInputShrink() *string
	SetLevel(v int64) *SubmitCopyrightJobShrinkRequest
	GetLevel() *int64
	SetMessage(v string) *SubmitCopyrightJobShrinkRequest
	GetMessage() *string
	SetOutputShrink(v string) *SubmitCopyrightJobShrinkRequest
	GetOutputShrink() *string
	SetParams(v string) *SubmitCopyrightJobShrinkRequest
	GetParams() *string
	SetStartTime(v int64) *SubmitCopyrightJobShrinkRequest
	GetStartTime() *int64
	SetTotalTime(v int64) *SubmitCopyrightJobShrinkRequest
	GetTotalTime() *int64
	SetUserData(v string) *SubmitCopyrightJobShrinkRequest
	GetUserData() *string
}

type SubmitCopyrightJobShrinkRequest struct {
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
	InputShrink *string `json:"Input,omitempty" xml:"Input,omitempty"`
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
	OutputShrink *string `json:"Output,omitempty" xml:"Output,omitempty"`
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

func (s SubmitCopyrightJobShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitCopyrightJobShrinkRequest) GoString() string {
	return s.String()
}

func (s *SubmitCopyrightJobShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *SubmitCopyrightJobShrinkRequest) GetInputShrink() *string {
	return s.InputShrink
}

func (s *SubmitCopyrightJobShrinkRequest) GetLevel() *int64 {
	return s.Level
}

func (s *SubmitCopyrightJobShrinkRequest) GetMessage() *string {
	return s.Message
}

func (s *SubmitCopyrightJobShrinkRequest) GetOutputShrink() *string {
	return s.OutputShrink
}

func (s *SubmitCopyrightJobShrinkRequest) GetParams() *string {
	return s.Params
}

func (s *SubmitCopyrightJobShrinkRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *SubmitCopyrightJobShrinkRequest) GetTotalTime() *int64 {
	return s.TotalTime
}

func (s *SubmitCopyrightJobShrinkRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitCopyrightJobShrinkRequest) SetDescription(v string) *SubmitCopyrightJobShrinkRequest {
	s.Description = &v
	return s
}

func (s *SubmitCopyrightJobShrinkRequest) SetInputShrink(v string) *SubmitCopyrightJobShrinkRequest {
	s.InputShrink = &v
	return s
}

func (s *SubmitCopyrightJobShrinkRequest) SetLevel(v int64) *SubmitCopyrightJobShrinkRequest {
	s.Level = &v
	return s
}

func (s *SubmitCopyrightJobShrinkRequest) SetMessage(v string) *SubmitCopyrightJobShrinkRequest {
	s.Message = &v
	return s
}

func (s *SubmitCopyrightJobShrinkRequest) SetOutputShrink(v string) *SubmitCopyrightJobShrinkRequest {
	s.OutputShrink = &v
	return s
}

func (s *SubmitCopyrightJobShrinkRequest) SetParams(v string) *SubmitCopyrightJobShrinkRequest {
	s.Params = &v
	return s
}

func (s *SubmitCopyrightJobShrinkRequest) SetStartTime(v int64) *SubmitCopyrightJobShrinkRequest {
	s.StartTime = &v
	return s
}

func (s *SubmitCopyrightJobShrinkRequest) SetTotalTime(v int64) *SubmitCopyrightJobShrinkRequest {
	s.TotalTime = &v
	return s
}

func (s *SubmitCopyrightJobShrinkRequest) SetUserData(v string) *SubmitCopyrightJobShrinkRequest {
	s.UserData = &v
	return s
}

func (s *SubmitCopyrightJobShrinkRequest) Validate() error {
	return dara.Validate(s)
}
