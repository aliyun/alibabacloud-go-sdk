// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoSuperResolutionJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlgoType(v string) *SubmitVideoSuperResolutionJobRequest
	GetAlgoType() *string
	SetClientToken(v string) *SubmitVideoSuperResolutionJobRequest
	GetClientToken() *string
	SetMediaId(v string) *SubmitVideoSuperResolutionJobRequest
	GetMediaId() *string
	SetStrength(v string) *SubmitVideoSuperResolutionJobRequest
	GetStrength() *string
	SetTargetResolution(v int32) *SubmitVideoSuperResolutionJobRequest
	GetTargetResolution() *int32
	SetUserData(v string) *SubmitVideoSuperResolutionJobRequest
	GetUserData() *string
}

type SubmitVideoSuperResolutionJobRequest struct {
	// The algorithm tier. This parameter is case-sensitive. If this parameter is not specified or is set to null, the default value is standard. Valid values: standard and pro.
	//
	// example:
	//
	// pro
	AlgoType *string `json:"AlgoType,omitempty" xml:"AlgoType,omitempty"`
	// The idempotence token. The token can be up to 128 characters in length and cannot contain control characters. Reuse the original value for retries. Even if other parameters change, the same token returns the task ID of the first submission. Use a new value when creating a new task.
	//
	// example:
	//
	// 0ea79ae9-c1fd-4a98-b051-e254e7a3b427
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The media asset ID of the source video. The video must be accessible to the current caller and in the Normal state. The file size must be greater than 0 and not exceed the current media asset size limit of 5 GiB. URLs are not accepted. The value cannot be empty or contain control characters. The length must be 1 to 128 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// 29fe30a0efa971f1ae2a7937aca6df02
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The enhancement strength. This parameter applies only when AlgoType is set to pro. If this parameter is omitted or set to null, the default value is mid. If AlgoType is set to standard, you must omit this parameter or set it to null. Valid values: low, mid, and high.
	//
	// example:
	//
	// mid
	Strength *string `json:"Strength,omitempty" xml:"Strength,omitempty"`
	// The pixel count for the short side of the output video. The long side is scaled proportionally. If this parameter is not specified or is set to null, the default value is 1080. Valid values: 720, 1080, and 1440.
	//
	// example:
	//
	// 1080
	TargetResolution *int32 `json:"TargetResolution,omitempty" xml:"TargetResolution,omitempty"`
	// The custom data. Serialize a JSON object into a string with a maximum length of 8,192 characters. You can retrieve this value when querying the task. This operation does not support callbacks. Omit NotifyAddress.
	//
	// example:
	//
	// {"campaign":"spring-demo"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitVideoSuperResolutionJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoSuperResolutionJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitVideoSuperResolutionJobRequest) GetAlgoType() *string {
	return s.AlgoType
}

func (s *SubmitVideoSuperResolutionJobRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SubmitVideoSuperResolutionJobRequest) GetMediaId() *string {
	return s.MediaId
}

func (s *SubmitVideoSuperResolutionJobRequest) GetStrength() *string {
	return s.Strength
}

func (s *SubmitVideoSuperResolutionJobRequest) GetTargetResolution() *int32 {
	return s.TargetResolution
}

func (s *SubmitVideoSuperResolutionJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitVideoSuperResolutionJobRequest) SetAlgoType(v string) *SubmitVideoSuperResolutionJobRequest {
	s.AlgoType = &v
	return s
}

func (s *SubmitVideoSuperResolutionJobRequest) SetClientToken(v string) *SubmitVideoSuperResolutionJobRequest {
	s.ClientToken = &v
	return s
}

func (s *SubmitVideoSuperResolutionJobRequest) SetMediaId(v string) *SubmitVideoSuperResolutionJobRequest {
	s.MediaId = &v
	return s
}

func (s *SubmitVideoSuperResolutionJobRequest) SetStrength(v string) *SubmitVideoSuperResolutionJobRequest {
	s.Strength = &v
	return s
}

func (s *SubmitVideoSuperResolutionJobRequest) SetTargetResolution(v int32) *SubmitVideoSuperResolutionJobRequest {
	s.TargetResolution = &v
	return s
}

func (s *SubmitVideoSuperResolutionJobRequest) SetUserData(v string) *SubmitVideoSuperResolutionJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitVideoSuperResolutionJobRequest) Validate() error {
	return dara.Validate(s)
}
