// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInvokeGymActionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *InvokeGymActionResponseBody
	GetAction() *string
	SetGym(v *Gym) *InvokeGymActionResponseBody
	GetGym() *Gym
	SetRequestId(v string) *InvokeGymActionResponseBody
	GetRequestId() *string
	SetTriggerId(v string) *InvokeGymActionResponseBody
	GetTriggerId() *string
}

type InvokeGymActionResponseBody struct {
	// The name of the accepted gym action.
	//
	// example:
	//
	// smoke
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// The snapshot of the gym resource after the action is accepted. The assets are omitted.
	Gym *Gym `json:"gym,omitempty" xml:"gym,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9ACFB10A-1B2C-4D4E-8F6A-7B8C9D0E1F2A
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The trigger ID of the current action. You can use this ID to query the execution result in the gym.actions list of the GetGym response.
	//
	// example:
	//
	// smoke-001
	TriggerId *string `json:"triggerId,omitempty" xml:"triggerId,omitempty"`
}

func (s InvokeGymActionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s InvokeGymActionResponseBody) GoString() string {
	return s.String()
}

func (s *InvokeGymActionResponseBody) GetAction() *string {
	return s.Action
}

func (s *InvokeGymActionResponseBody) GetGym() *Gym {
	return s.Gym
}

func (s *InvokeGymActionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *InvokeGymActionResponseBody) GetTriggerId() *string {
	return s.TriggerId
}

func (s *InvokeGymActionResponseBody) SetAction(v string) *InvokeGymActionResponseBody {
	s.Action = &v
	return s
}

func (s *InvokeGymActionResponseBody) SetGym(v *Gym) *InvokeGymActionResponseBody {
	s.Gym = v
	return s
}

func (s *InvokeGymActionResponseBody) SetRequestId(v string) *InvokeGymActionResponseBody {
	s.RequestId = &v
	return s
}

func (s *InvokeGymActionResponseBody) SetTriggerId(v string) *InvokeGymActionResponseBody {
	s.TriggerId = &v
	return s
}

func (s *InvokeGymActionResponseBody) Validate() error {
	if s.Gym != nil {
		if err := s.Gym.Validate(); err != nil {
			return err
		}
	}
	return nil
}
