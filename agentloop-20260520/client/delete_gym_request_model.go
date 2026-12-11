// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGymRequest interface {
	dara.Model
	String() string
	GoString() string
	SetForce(v bool) *DeleteGymRequest
	GetForce() *bool
}

type DeleteGymRequest struct {
	// Specifies whether to skip the occupancy check before deletion. Default value: false. If there are in-progress tasks or unrestored baselines, a 409 GymInUse error is returned.
	//
	// example:
	//
	// false
	Force *bool `json:"force,omitempty" xml:"force,omitempty"`
}

func (s DeleteGymRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteGymRequest) GoString() string {
	return s.String()
}

func (s *DeleteGymRequest) GetForce() *bool {
	return s.Force
}

func (s *DeleteGymRequest) SetForce(v bool) *DeleteGymRequest {
	s.Force = &v
	return s
}

func (s *DeleteGymRequest) Validate() error {
	return dara.Validate(s)
}
