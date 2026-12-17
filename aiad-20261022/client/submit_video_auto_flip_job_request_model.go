// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoAutoFlipJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *SubmitVideoAutoFlipJobRequest
	GetClientToken() *string
	SetMediaId(v string) *SubmitVideoAutoFlipJobRequest
	GetMediaId() *string
	SetOutputHeight(v int32) *SubmitVideoAutoFlipJobRequest
	GetOutputHeight() *int32
	SetOutputWidth(v int32) *SubmitVideoAutoFlipJobRequest
	GetOutputWidth() *int32
	SetUserData(v string) *SubmitVideoAutoFlipJobRequest
	GetUserData() *string
}

type SubmitVideoAutoFlipJobRequest struct {
	// The client token for idempotent submission. Keep the same value for retries of the same logical request, and use a new value for a new request. Maximum of 128 characters.
	//
	// example:
	//
	// be732f4a-e217-4d88-a8b2-7c235e56168c
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The media asset ID of the source video. The video must be accessible to the current caller and in the Normal state. The file size must be greater than 0 and not exceed the current media asset size limit of 5 GiB. URLs are not accepted. The value cannot be blank or contain control characters. The length is 1 to 128 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// 29fe30a0efa971f1ae2a7937aca6df02
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The height of the output video in pixels. This parameter is required and must be a positive integer. No default value. This parameter is not limited to portrait orientation or a 9:16 aspect ratio. Minimum value: 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1920
	OutputHeight *int32 `json:"OutputHeight,omitempty" xml:"OutputHeight,omitempty"`
	// The width of the output video in pixels. This parameter is required and must be a positive integer. No default value. Minimum value: 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1080
	OutputWidth *int32 `json:"OutputWidth,omitempty" xml:"OutputWidth,omitempty"`
	// The custom data in the JSON object string format, which can be retrieved when you query the job. Omit NotifyAddress or leave it empty. Maximum of 8,192 characters.
	//
	// example:
	//
	// {"campaign":"spring-demo"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitVideoAutoFlipJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoAutoFlipJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitVideoAutoFlipJobRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SubmitVideoAutoFlipJobRequest) GetMediaId() *string {
	return s.MediaId
}

func (s *SubmitVideoAutoFlipJobRequest) GetOutputHeight() *int32 {
	return s.OutputHeight
}

func (s *SubmitVideoAutoFlipJobRequest) GetOutputWidth() *int32 {
	return s.OutputWidth
}

func (s *SubmitVideoAutoFlipJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitVideoAutoFlipJobRequest) SetClientToken(v string) *SubmitVideoAutoFlipJobRequest {
	s.ClientToken = &v
	return s
}

func (s *SubmitVideoAutoFlipJobRequest) SetMediaId(v string) *SubmitVideoAutoFlipJobRequest {
	s.MediaId = &v
	return s
}

func (s *SubmitVideoAutoFlipJobRequest) SetOutputHeight(v int32) *SubmitVideoAutoFlipJobRequest {
	s.OutputHeight = &v
	return s
}

func (s *SubmitVideoAutoFlipJobRequest) SetOutputWidth(v int32) *SubmitVideoAutoFlipJobRequest {
	s.OutputWidth = &v
	return s
}

func (s *SubmitVideoAutoFlipJobRequest) SetUserData(v string) *SubmitVideoAutoFlipJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitVideoAutoFlipJobRequest) Validate() error {
	return dara.Validate(s)
}
