// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLoopieThreadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateLoopieThreadResponseBody
	GetRequestId() *string
	SetThreadId(v string) *CreateLoopieThreadResponseBody
	GetThreadId() *string
}

type CreateLoopieThreadResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// A1B2C3D4-1234-5678-90AB-CDEF12345678
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the new session. Pass this value when you call CreateChat to send a message.
	//
	// example:
	//
	// thread-abc123
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
}

func (s CreateLoopieThreadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateLoopieThreadResponseBody) GoString() string {
	return s.String()
}

func (s *CreateLoopieThreadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateLoopieThreadResponseBody) GetThreadId() *string {
	return s.ThreadId
}

func (s *CreateLoopieThreadResponseBody) SetRequestId(v string) *CreateLoopieThreadResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateLoopieThreadResponseBody) SetThreadId(v string) *CreateLoopieThreadResponseBody {
	s.ThreadId = &v
	return s
}

func (s *CreateLoopieThreadResponseBody) Validate() error {
	return dara.Validate(s)
}
