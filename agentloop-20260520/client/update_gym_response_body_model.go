// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGymResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetGym(v *Gym) *UpdateGymResponseBody
	GetGym() *Gym
	SetRequestId(v string) *UpdateGymResponseBody
	GetRequestId() *string
}

type UpdateGymResponseBody struct {
	// The updated gym resource. The assets are omitted.
	Gym *Gym `json:"gym,omitempty" xml:"gym,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 9ACFB10A-1B2C-4D4E-8F6A-7B8C9D0E1F2A
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateGymResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateGymResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateGymResponseBody) GetGym() *Gym {
	return s.Gym
}

func (s *UpdateGymResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateGymResponseBody) SetGym(v *Gym) *UpdateGymResponseBody {
	s.Gym = v
	return s
}

func (s *UpdateGymResponseBody) SetRequestId(v string) *UpdateGymResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateGymResponseBody) Validate() error {
	if s.Gym != nil {
		if err := s.Gym.Validate(); err != nil {
			return err
		}
	}
	return nil
}
