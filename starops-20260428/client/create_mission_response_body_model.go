// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMissionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *CreateMissionResponseBody
	GetName() *string
	SetRequestId(v string) *CreateMissionResponseBody
	GetRequestId() *string
}

type CreateMissionResponseBody struct {
	// The name of the created mission.
	//
	// example:
	//
	// daily-ops-mission
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateMissionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateMissionResponseBody) GoString() string {
	return s.String()
}

func (s *CreateMissionResponseBody) GetName() *string {
	return s.Name
}

func (s *CreateMissionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateMissionResponseBody) SetName(v string) *CreateMissionResponseBody {
	s.Name = &v
	return s
}

func (s *CreateMissionResponseBody) SetRequestId(v string) *CreateMissionResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateMissionResponseBody) Validate() error {
	return dara.Validate(s)
}
