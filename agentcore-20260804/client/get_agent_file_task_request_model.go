// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentFileTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetServiceEndpointId(v string) *GetAgentFileTaskRequest
	GetServiceEndpointId() *string
}

type GetAgentFileTaskRequest struct {
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If specified, the file space of the endpoint is selected. The space used during task creation is retained for queries.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s GetAgentFileTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFileTaskRequest) GoString() string {
	return s.String()
}

func (s *GetAgentFileTaskRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *GetAgentFileTaskRequest) SetServiceEndpointId(v string) *GetAgentFileTaskRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *GetAgentFileTaskRequest) Validate() error {
	return dara.Validate(s)
}
