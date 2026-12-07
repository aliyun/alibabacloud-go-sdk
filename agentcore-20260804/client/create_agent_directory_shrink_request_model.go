// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentDirectoryShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *CreateAgentDirectoryShrinkRequest
	GetBodyShrink() *string
	SetServiceEndpointId(v string) *CreateAgentDirectoryShrinkRequest
	GetServiceEndpointId() *string
}

type CreateAgentDirectoryShrinkRequest struct {
	// The request parameters for creating an agent file directory.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If specified, the file space of the endpoint is selected.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s CreateAgentDirectoryShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentDirectoryShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateAgentDirectoryShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *CreateAgentDirectoryShrinkRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *CreateAgentDirectoryShrinkRequest) SetBodyShrink(v string) *CreateAgentDirectoryShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *CreateAgentDirectoryShrinkRequest) SetServiceEndpointId(v string) *CreateAgentDirectoryShrinkRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *CreateAgentDirectoryShrinkRequest) Validate() error {
	return dara.Validate(s)
}
