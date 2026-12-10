// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelAgentFileUploadRequest interface {
	dara.Model
	String() string
	GoString() string
	SetServiceEndpointId(v string) *CancelAgentFileUploadRequest
	GetServiceEndpointId() *string
}

type CancelAgentFileUploadRequest struct {
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If provided, the file space of the specified endpoint is selected. When stopping the session, the space used during the creation of the upload session is retained.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s CancelAgentFileUploadRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelAgentFileUploadRequest) GoString() string {
	return s.String()
}

func (s *CancelAgentFileUploadRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *CancelAgentFileUploadRequest) SetServiceEndpointId(v string) *CancelAgentFileUploadRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *CancelAgentFileUploadRequest) Validate() error {
	return dara.Validate(s)
}
