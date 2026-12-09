// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLSampleEvent interface {
	dara.Model
	String() string
	GoString() string
	SetDetail(v string) *RLSampleEvent
	GetDetail() *string
	SetFrom(v string) *RLSampleEvent
	GetFrom() *string
	SetGlobalStep(v string) *RLSampleEvent
	GetGlobalStep() *string
	SetStage(v string) *RLSampleEvent
	GetStage() *string
	SetTimestampMs(v int64) *RLSampleEvent
	GetTimestampMs() *int64
	SetTo(v string) *RLSampleEvent
	GetTo() *string
}

type RLSampleEvent struct {
	// The supplementary information for the event. The specific content depends on the event type.
	//
	// example:
	//
	// uid_generated
	Detail *string `json:"Detail,omitempty" xml:"Detail,omitempty"`
	// The source component or execution stage of the event.
	//
	// example:
	//
	// DataLoader
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// The decimal string of the training step. An empty string is used when the corresponding information is not collected.
	//
	// example:
	//
	// 12
	GlobalStep *string `json:"GlobalStep,omitempty" xml:"GlobalStep,omitempty"`
	// The training or sampling stage to which the event belongs.
	//
	// example:
	//
	// DATA_PREPROCESS
	Stage *string `json:"Stage,omitempty" xml:"Stage,omitempty"`
	// The millisecond timestamp.
	//
	// example:
	//
	// 1787293208012
	TimestampMs *int64 `json:"TimestampMs,omitempty" xml:"TimestampMs,omitempty"`
	// The destination component or execution action of the event.
	//
	// example:
	//
	// Trainer
	To *string `json:"To,omitempty" xml:"To,omitempty"`
}

func (s RLSampleEvent) String() string {
	return dara.Prettify(s)
}

func (s RLSampleEvent) GoString() string {
	return s.String()
}

func (s *RLSampleEvent) GetDetail() *string {
	return s.Detail
}

func (s *RLSampleEvent) GetFrom() *string {
	return s.From
}

func (s *RLSampleEvent) GetGlobalStep() *string {
	return s.GlobalStep
}

func (s *RLSampleEvent) GetStage() *string {
	return s.Stage
}

func (s *RLSampleEvent) GetTimestampMs() *int64 {
	return s.TimestampMs
}

func (s *RLSampleEvent) GetTo() *string {
	return s.To
}

func (s *RLSampleEvent) SetDetail(v string) *RLSampleEvent {
	s.Detail = &v
	return s
}

func (s *RLSampleEvent) SetFrom(v string) *RLSampleEvent {
	s.From = &v
	return s
}

func (s *RLSampleEvent) SetGlobalStep(v string) *RLSampleEvent {
	s.GlobalStep = &v
	return s
}

func (s *RLSampleEvent) SetStage(v string) *RLSampleEvent {
	s.Stage = &v
	return s
}

func (s *RLSampleEvent) SetTimestampMs(v int64) *RLSampleEvent {
	s.TimestampMs = &v
	return s
}

func (s *RLSampleEvent) SetTo(v string) *RLSampleEvent {
	s.To = &v
	return s
}

func (s *RLSampleEvent) Validate() error {
	return dara.Validate(s)
}
