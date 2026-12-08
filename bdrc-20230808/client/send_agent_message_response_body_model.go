// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendAgentMessageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *SendAgentMessageResponseBodyData) *SendAgentMessageResponseBody
	GetData() *SendAgentMessageResponseBodyData
	SetRequestId(v string) *SendAgentMessageResponseBody
	GetRequestId() *string
}

type SendAgentMessageResponseBody struct {
	// The response data.
	Data *SendAgentMessageResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SendAgentMessageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SendAgentMessageResponseBody) GoString() string {
	return s.String()
}

func (s *SendAgentMessageResponseBody) GetData() *SendAgentMessageResponseBodyData {
	return s.Data
}

func (s *SendAgentMessageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SendAgentMessageResponseBody) SetData(v *SendAgentMessageResponseBodyData) *SendAgentMessageResponseBody {
	s.Data = v
	return s
}

func (s *SendAgentMessageResponseBody) SetRequestId(v string) *SendAgentMessageResponseBody {
	s.RequestId = &v
	return s
}

func (s *SendAgentMessageResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendAgentMessageResponseBodyData struct {
	// The event ID of the user message.
	//
	// example:
	//
	// evt_00***2gh8
	EventId *string `json:"EventId,omitempty" xml:"EventId,omitempty"`
}

func (s SendAgentMessageResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SendAgentMessageResponseBodyData) GoString() string {
	return s.String()
}

func (s *SendAgentMessageResponseBodyData) GetEventId() *string {
	return s.EventId
}

func (s *SendAgentMessageResponseBodyData) SetEventId(v string) *SendAgentMessageResponseBodyData {
	s.EventId = &v
	return s
}

func (s *SendAgentMessageResponseBodyData) Validate() error {
	return dara.Validate(s)
}
