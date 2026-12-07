// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentFileUsageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetServiceEndpointId(v string) *GetAgentFileUsageRequest
	GetServiceEndpointId() *string
}

type GetAgentFileUsageRequest struct {
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If specified, the file space of the endpoint is selected.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s GetAgentFileUsageRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFileUsageRequest) GoString() string {
	return s.String()
}

func (s *GetAgentFileUsageRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *GetAgentFileUsageRequest) SetServiceEndpointId(v string) *GetAgentFileUsageRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *GetAgentFileUsageRequest) Validate() error {
	return dara.Validate(s)
}
