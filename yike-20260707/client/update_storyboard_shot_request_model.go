// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateStoryboardShotRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDurationSeconds(v string) *UpdateStoryboardShotRequest
	GetDurationSeconds() *string
	SetShotDesc(v string) *UpdateStoryboardShotRequest
	GetShotDesc() *string
	SetShotId(v string) *UpdateStoryboardShotRequest
	GetShotId() *string
	SetStoryboardId(v string) *UpdateStoryboardShotRequest
	GetStoryboardId() *string
}

type UpdateStoryboardShotRequest struct {
	// The new planned duration of the shot in integer seconds. Valid values: 3 to 30. This parameter is optional. If you do not specify this parameter, the original duration is retained, because updating the description usually does not require changing the duration. **If the duration changes, you must specify this parameter.*	- Non-numeric or out-of-range values are rejected.
	//
	// example:
	//
	// 5
	DurationSeconds *string `json:"DurationSeconds,omitempty" xml:"DurationSeconds,omitempty"`
	// The new natural language description of the shot. The description must be 2,048 characters or fewer and cannot be empty. This parameter is required.
	//
	// example:
	//
	// Close-up: The product is squeezed onto the back of the hand, showcasing its refreshing texture
	ShotDesc *string `json:"ShotDesc,omitempty" xml:"ShotDesc,omitempty"`
	// The ID of the shot to update. The shot must already exist in the shots[] array of the storyboard. Otherwise, the request is rejected. You can obtain this ID from the shotId field in the shots[] array returned by GetStoryboard.
	//
	// example:
	//
	// shot_00x
	ShotId *string `json:"ShotId,omitempty" xml:"ShotId,omitempty"`
	// The storyboard ID.
	//
	// example:
	//
	// xxx134xxx
	StoryboardId *string `json:"StoryboardId,omitempty" xml:"StoryboardId,omitempty"`
}

func (s UpdateStoryboardShotRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateStoryboardShotRequest) GoString() string {
	return s.String()
}

func (s *UpdateStoryboardShotRequest) GetDurationSeconds() *string {
	return s.DurationSeconds
}

func (s *UpdateStoryboardShotRequest) GetShotDesc() *string {
	return s.ShotDesc
}

func (s *UpdateStoryboardShotRequest) GetShotId() *string {
	return s.ShotId
}

func (s *UpdateStoryboardShotRequest) GetStoryboardId() *string {
	return s.StoryboardId
}

func (s *UpdateStoryboardShotRequest) SetDurationSeconds(v string) *UpdateStoryboardShotRequest {
	s.DurationSeconds = &v
	return s
}

func (s *UpdateStoryboardShotRequest) SetShotDesc(v string) *UpdateStoryboardShotRequest {
	s.ShotDesc = &v
	return s
}

func (s *UpdateStoryboardShotRequest) SetShotId(v string) *UpdateStoryboardShotRequest {
	s.ShotId = &v
	return s
}

func (s *UpdateStoryboardShotRequest) SetStoryboardId(v string) *UpdateStoryboardShotRequest {
	s.StoryboardId = &v
	return s
}

func (s *UpdateStoryboardShotRequest) Validate() error {
	return dara.Validate(s)
}
