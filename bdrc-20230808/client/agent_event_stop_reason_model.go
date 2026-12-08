// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAgentEventStopReason interface {
	dara.Model
	String() string
	GoString() string
	SetEventIds(v []*string) *AgentEventStopReason
	GetEventIds() []*string
	SetType(v string) *AgentEventStopReason
	GetType() *string
}

type AgentEventStopReason struct {
	// The list of associated event IDs.
	EventIds []*string `json:"EventIds,omitempty" xml:"EventIds,omitempty" type:"Repeated"`
	// The type.
	//
	// example:
	//
	// requires_action
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s AgentEventStopReason) String() string {
	return dara.Prettify(s)
}

func (s AgentEventStopReason) GoString() string {
	return s.String()
}

func (s *AgentEventStopReason) GetEventIds() []*string {
	return s.EventIds
}

func (s *AgentEventStopReason) GetType() *string {
	return s.Type
}

func (s *AgentEventStopReason) SetEventIds(v []*string) *AgentEventStopReason {
	s.EventIds = v
	return s
}

func (s *AgentEventStopReason) SetType(v string) *AgentEventStopReason {
	s.Type = &v
	return s
}

func (s *AgentEventStopReason) Validate() error {
	return dara.Validate(s)
}
