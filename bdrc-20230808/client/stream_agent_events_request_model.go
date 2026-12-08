// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStreamAgentEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLastEventId(v string) *StreamAgentEventsRequest
	GetLastEventId() *string
}

type StreamAgentEventsRequest struct {
	// Specifies the event ID after which to start receiving events for breakpoint resumption. If this parameter is not specified, the reception starts from the beginning.
	//
	// example:
	//
	// evt_00***2gh8
	LastEventId *string `json:"LastEventId,omitempty" xml:"LastEventId,omitempty"`
}

func (s StreamAgentEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s StreamAgentEventsRequest) GoString() string {
	return s.String()
}

func (s *StreamAgentEventsRequest) GetLastEventId() *string {
	return s.LastEventId
}

func (s *StreamAgentEventsRequest) SetLastEventId(v string) *StreamAgentEventsRequest {
	s.LastEventId = &v
	return s
}

func (s *StreamAgentEventsRequest) Validate() error {
	return dara.Validate(s)
}
