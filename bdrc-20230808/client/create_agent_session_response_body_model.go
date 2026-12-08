// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CreateAgentSessionResponseBodyData) *CreateAgentSessionResponseBody
	GetData() *CreateAgentSessionResponseBodyData
	SetRequestId(v string) *CreateAgentSessionResponseBody
	GetRequestId() *string
}

type CreateAgentSessionResponseBody struct {
	// The response data.
	Data *CreateAgentSessionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateAgentSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentSessionResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAgentSessionResponseBody) GetData() *CreateAgentSessionResponseBodyData {
	return s.Data
}

func (s *CreateAgentSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAgentSessionResponseBody) SetData(v *CreateAgentSessionResponseBodyData) *CreateAgentSessionResponseBody {
	s.Data = v
	return s
}

func (s *CreateAgentSessionResponseBody) SetRequestId(v string) *CreateAgentSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAgentSessionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAgentSessionResponseBodyData struct {
	// The ID of the session.
	//
	// example:
	//
	// sess_00***i62s
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
}

func (s CreateAgentSessionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentSessionResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateAgentSessionResponseBodyData) GetSessionId() *string {
	return s.SessionId
}

func (s *CreateAgentSessionResponseBodyData) SetSessionId(v string) *CreateAgentSessionResponseBodyData {
	s.SessionId = &v
	return s
}

func (s *CreateAgentSessionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
