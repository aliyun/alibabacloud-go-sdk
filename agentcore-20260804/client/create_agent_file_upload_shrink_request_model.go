// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentFileUploadShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *CreateAgentFileUploadShrinkRequest
	GetBodyShrink() *string
	SetServiceEndpointId(v string) *CreateAgentFileUploadShrinkRequest
	GetServiceEndpointId() *string
}

type CreateAgentFileUploadShrinkRequest struct {
	// The request parameters for initiating an agent file upload.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If provided, the file space of the specified endpoint is selected.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s CreateAgentFileUploadShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileUploadShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateAgentFileUploadShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *CreateAgentFileUploadShrinkRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *CreateAgentFileUploadShrinkRequest) SetBodyShrink(v string) *CreateAgentFileUploadShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *CreateAgentFileUploadShrinkRequest) SetServiceEndpointId(v string) *CreateAgentFileUploadShrinkRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *CreateAgentFileUploadShrinkRequest) Validate() error {
	return dara.Validate(s)
}
