// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAgentFilesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *DeleteAgentFilesShrinkRequest
	GetBodyShrink() *string
	SetServiceEndpointId(v string) *DeleteAgentFilesShrinkRequest
	GetServiceEndpointId() *string
}

type DeleteAgentFilesShrinkRequest struct {
	// The request parameters for deleting an agent file or directory.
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

func (s DeleteAgentFilesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentFilesShrinkRequest) GoString() string {
	return s.String()
}

func (s *DeleteAgentFilesShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *DeleteAgentFilesShrinkRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *DeleteAgentFilesShrinkRequest) SetBodyShrink(v string) *DeleteAgentFilesShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *DeleteAgentFilesShrinkRequest) SetServiceEndpointId(v string) *DeleteAgentFilesShrinkRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *DeleteAgentFilesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
