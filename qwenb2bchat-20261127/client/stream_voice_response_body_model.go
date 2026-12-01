// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStreamVoiceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *StreamVoiceResponseBody
	GetRequestId() *string
}

type StreamVoiceResponseBody struct {
	// Describes only the request identifier for the WebSocket access or handshake, and does not represent subsequent voice turns or audio results. After a successful connection, use the VoiceEvent text events and VoiceOutputAudio binary frames described below. The entire WSS connection cannot be processed as a single JSON response.
	//
	// example:
	//
	// example-platform-request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s StreamVoiceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StreamVoiceResponseBody) GoString() string {
	return s.String()
}

func (s *StreamVoiceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StreamVoiceResponseBody) SetRequestId(v string) *StreamVoiceResponseBody {
	s.RequestId = &v
	return s
}

func (s *StreamVoiceResponseBody) Validate() error {
	return dara.Validate(s)
}
