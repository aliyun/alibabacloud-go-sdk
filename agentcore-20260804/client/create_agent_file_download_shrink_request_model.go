// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentFileDownloadShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *CreateAgentFileDownloadShrinkRequest
	GetBodyShrink() *string
	SetServiceEndpointId(v string) *CreateAgentFileDownloadShrinkRequest
	GetServiceEndpointId() *string
}

type CreateAgentFileDownloadShrinkRequest struct {
	// The request parameters for requesting the download of agent files.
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

func (s CreateAgentFileDownloadShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileDownloadShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateAgentFileDownloadShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *CreateAgentFileDownloadShrinkRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *CreateAgentFileDownloadShrinkRequest) SetBodyShrink(v string) *CreateAgentFileDownloadShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *CreateAgentFileDownloadShrinkRequest) SetServiceEndpointId(v string) *CreateAgentFileDownloadShrinkRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *CreateAgentFileDownloadShrinkRequest) Validate() error {
	return dara.Validate(s)
}
