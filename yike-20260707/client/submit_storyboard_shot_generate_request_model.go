// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitStoryboardShotGenerateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMode(v string) *SubmitStoryboardShotGenerateRequest
	GetMode() *string
	SetParams(v string) *SubmitStoryboardShotGenerateRequest
	GetParams() *string
	SetShotIds(v string) *SubmitStoryboardShotGenerateRequest
	GetShotIds() *string
	SetStoryboardId(v string) *SubmitStoryboardShotGenerateRequest
	GetStoryboardId() *string
}

type SubmitStoryboardShotGenerateRequest struct {
	// For short drama generation, an empty string or omission indicates parallel generation. The value serial indicates one-click continuous shot generation for all shots in the storyboard. This field can be omitted during fixing. If explicitly specified, it must match the mode of the source quality inspection task.
	//
	// example:
	//
	// serial
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The composite task parameters for short dramas, specified as a JSON object string. Set action=review to enable quality inspection, or action=fix to perform fixing. For fixing, the issues field is required. Each item must include a shotId and a non-empty array of problemId strings. You can use sourceJobId to specify the job ID of the source quality inspection. The requestToken can be used for deduplication of composite tasks.
	//
	// example:
	//
	// {"action":"review","requestToken":"review-001"}
	Params *string `json:"Params,omitempty" xml:"Params,omitempty"`
	// Required for parallel generation. Specify the IDs of the shots to be generated. All specified IDs must exist in the shots[] array of the storyboard. If any ID does not exist, the entire batch is rejected. Shots that are already being generated are directly included in the batch without duplicate submission. Omit this field for serial generation and fixing.
	//
	// example:
	//
	// "[\"shot_001\",\"shot_002\"]"
	ShotIds *string `json:"ShotIds,omitempty" xml:"ShotIds,omitempty"`
	// The storyboard ID.
	//
	// example:
	//
	// xxx134xxx
	StoryboardId *string `json:"StoryboardId,omitempty" xml:"StoryboardId,omitempty"`
}

func (s SubmitStoryboardShotGenerateRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardShotGenerateRequest) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardShotGenerateRequest) GetMode() *string {
	return s.Mode
}

func (s *SubmitStoryboardShotGenerateRequest) GetParams() *string {
	return s.Params
}

func (s *SubmitStoryboardShotGenerateRequest) GetShotIds() *string {
	return s.ShotIds
}

func (s *SubmitStoryboardShotGenerateRequest) GetStoryboardId() *string {
	return s.StoryboardId
}

func (s *SubmitStoryboardShotGenerateRequest) SetMode(v string) *SubmitStoryboardShotGenerateRequest {
	s.Mode = &v
	return s
}

func (s *SubmitStoryboardShotGenerateRequest) SetParams(v string) *SubmitStoryboardShotGenerateRequest {
	s.Params = &v
	return s
}

func (s *SubmitStoryboardShotGenerateRequest) SetShotIds(v string) *SubmitStoryboardShotGenerateRequest {
	s.ShotIds = &v
	return s
}

func (s *SubmitStoryboardShotGenerateRequest) SetStoryboardId(v string) *SubmitStoryboardShotGenerateRequest {
	s.StoryboardId = &v
	return s
}

func (s *SubmitStoryboardShotGenerateRequest) Validate() error {
	return dara.Validate(s)
}
