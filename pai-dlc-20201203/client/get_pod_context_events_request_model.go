// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPodContextEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackLines(v int32) *GetPodContextEventsRequest
	GetBackLines() *int32
	SetForwardLines(v int32) *GetPodContextEventsRequest
	GetForwardLines() *int32
	SetId(v string) *GetPodContextEventsRequest
	GetId() *string
	SetToken(v string) *GetPodContextEventsRequest
	GetToken() *string
}

type GetPodContextEventsRequest struct {
	// The number of context events to retrieve before the event.
	//
	// example:
	//
	// 25
	BackLines *int32 `json:"BackLines,omitempty" xml:"BackLines,omitempty"`
	// The number of context events to retrieve after the event.
	//
	// example:
	//
	// 25
	ForwardLines *int32 `json:"ForwardLines,omitempty" xml:"ForwardLines,omitempty"`
	// The ID of the event, which is used to retrieve the related context.
	//
	// example:
	//
	// event-example-001
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The temporary token used for authentication.
	//
	// example:
	//
	// eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9*****
	Token *string `json:"Token,omitempty" xml:"Token,omitempty"`
}

func (s GetPodContextEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetPodContextEventsRequest) GoString() string {
	return s.String()
}

func (s *GetPodContextEventsRequest) GetBackLines() *int32 {
	return s.BackLines
}

func (s *GetPodContextEventsRequest) GetForwardLines() *int32 {
	return s.ForwardLines
}

func (s *GetPodContextEventsRequest) GetId() *string {
	return s.Id
}

func (s *GetPodContextEventsRequest) GetToken() *string {
	return s.Token
}

func (s *GetPodContextEventsRequest) SetBackLines(v int32) *GetPodContextEventsRequest {
	s.BackLines = &v
	return s
}

func (s *GetPodContextEventsRequest) SetForwardLines(v int32) *GetPodContextEventsRequest {
	s.ForwardLines = &v
	return s
}

func (s *GetPodContextEventsRequest) SetId(v string) *GetPodContextEventsRequest {
	s.Id = &v
	return s
}

func (s *GetPodContextEventsRequest) SetToken(v string) *GetPodContextEventsRequest {
	s.Token = &v
	return s
}

func (s *GetPodContextEventsRequest) Validate() error {
	return dara.Validate(s)
}
