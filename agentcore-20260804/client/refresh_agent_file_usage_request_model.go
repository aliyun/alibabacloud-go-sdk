// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshAgentFileUsageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetServiceEndpointId(v string) *RefreshAgentFileUsageRequest
	GetServiceEndpointId() *string
}

type RefreshAgentFileUsageRequest struct {
	// The optional service endpoint ID. If you omit this parameter, the workspace of the current agent is selected. If you specify this parameter, the file space of the endpoint is selected. The refresh results are queried in the same space.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s RefreshAgentFileUsageRequest) String() string {
	return dara.Prettify(s)
}

func (s RefreshAgentFileUsageRequest) GoString() string {
	return s.String()
}

func (s *RefreshAgentFileUsageRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *RefreshAgentFileUsageRequest) SetServiceEndpointId(v string) *RefreshAgentFileUsageRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *RefreshAgentFileUsageRequest) Validate() error {
	return dara.Validate(s)
}
