// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFileDetectCustomEventNameRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEventName(v string) *CreateFileDetectCustomEventNameRequest
	GetEventName() *string
}

type CreateFileDetectCustomEventNameRequest struct {
	// The alert name.
	//
	// example:
	//
	// WebShell
	EventName *string `json:"EventName,omitempty" xml:"EventName,omitempty"`
}

func (s CreateFileDetectCustomEventNameRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateFileDetectCustomEventNameRequest) GoString() string {
	return s.String()
}

func (s *CreateFileDetectCustomEventNameRequest) GetEventName() *string {
	return s.EventName
}

func (s *CreateFileDetectCustomEventNameRequest) SetEventName(v string) *CreateFileDetectCustomEventNameRequest {
	s.EventName = &v
	return s
}

func (s *CreateFileDetectCustomEventNameRequest) Validate() error {
	return dara.Validate(s)
}
