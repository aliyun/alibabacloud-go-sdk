// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGymResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDeleted(v bool) *DeleteGymResponseBody
	GetDeleted() *bool
	SetGymId(v string) *DeleteGymResponseBody
	GetGymId() *string
	SetRequestId(v string) *DeleteGymResponseBody
	GetRequestId() *string
}

type DeleteGymResponseBody struct {
	// Indicates whether the deletion was successful or the target no longer exists. A value of true is returned in both cases.
	//
	// example:
	//
	// true
	Deleted *bool `json:"deleted,omitempty" xml:"deleted,omitempty"`
	// The ID of the deleted gym.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440001
	GymId *string `json:"gymId,omitempty" xml:"gymId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9ACFB10A-1B2C-4D4E-8F6A-7B8C9D0E1F2A
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteGymResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteGymResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteGymResponseBody) GetDeleted() *bool {
	return s.Deleted
}

func (s *DeleteGymResponseBody) GetGymId() *string {
	return s.GymId
}

func (s *DeleteGymResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteGymResponseBody) SetDeleted(v bool) *DeleteGymResponseBody {
	s.Deleted = &v
	return s
}

func (s *DeleteGymResponseBody) SetGymId(v string) *DeleteGymResponseBody {
	s.GymId = &v
	return s
}

func (s *DeleteGymResponseBody) SetRequestId(v string) *DeleteGymResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteGymResponseBody) Validate() error {
	return dara.Validate(s)
}
