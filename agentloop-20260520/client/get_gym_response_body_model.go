// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGymResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetGym(v *Gym) *GetGymResponseBody
	GetGym() *Gym
	SetRequestId(v string) *GetGymResponseBody
	GetRequestId() *string
}

type GetGymResponseBody struct {
	// The gym details. The asset snapshot content is returned based on the value of the includeAssets parameter.
	Gym *Gym `json:"gym,omitempty" xml:"gym,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9ACFB10A-1B2C-4D4E-8F6A-7B8C9D0E1F2A
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetGymResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetGymResponseBody) GoString() string {
	return s.String()
}

func (s *GetGymResponseBody) GetGym() *Gym {
	return s.Gym
}

func (s *GetGymResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetGymResponseBody) SetGym(v *Gym) *GetGymResponseBody {
	s.Gym = v
	return s
}

func (s *GetGymResponseBody) SetRequestId(v string) *GetGymResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetGymResponseBody) Validate() error {
	if s.Gym != nil {
		if err := s.Gym.Validate(); err != nil {
			return err
		}
	}
	return nil
}
