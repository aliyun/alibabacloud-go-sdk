// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGymResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetGym(v *Gym) *CreateGymResponseBody
	GetGym() *Gym
	SetRequestId(v string) *CreateGymResponseBody
	GetRequestId() *string
}

type CreateGymResponseBody struct {
	// The pre-built gym resource.
	Gym *Gym `json:"gym,omitempty" xml:"gym,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9ACFB10A-1B2C-4D4E-8F6A-7B8C9D0E1F2A
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateGymResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateGymResponseBody) GoString() string {
	return s.String()
}

func (s *CreateGymResponseBody) GetGym() *Gym {
	return s.Gym
}

func (s *CreateGymResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateGymResponseBody) SetGym(v *Gym) *CreateGymResponseBody {
	s.Gym = v
	return s
}

func (s *CreateGymResponseBody) SetRequestId(v string) *CreateGymResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateGymResponseBody) Validate() error {
	if s.Gym != nil {
		if err := s.Gym.Validate(); err != nil {
			return err
		}
	}
	return nil
}
