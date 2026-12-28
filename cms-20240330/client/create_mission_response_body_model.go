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
	// The name of the successfully created long-term task, which is consistent with the name in the request body.
	//
	// example:
	//
	// daily-check
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The unique identifier of the API request, which can be used to locate the call.
	//
	// example:
	//
	// 6F93A7B2-51C8-4D6E-9F12-4A76CC92E30B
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
