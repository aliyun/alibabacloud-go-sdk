// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMediaConnectFlowInputRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFlowId(v string) *GetMediaConnectFlowInputRequest
	GetFlowId() *string
	SetWithInternalVip(v string) *GetMediaConnectFlowInputRequest
	GetWithInternalVip() *string
}

type GetMediaConnectFlowInputRequest struct {
	// The instance ID of the flow.
	//
	// This parameter is required.
	//
	// example:
	//
	// 34900dc6-90ec-4968-af3c-fcd87f231a5f
	FlowId *string `json:"FlowId,omitempty" xml:"FlowId,omitempty"`
	// Specifies whether to return the internal IP address for stream pushing. This parameter is valid only when cloud access is established through an Express Connect circuit.
	//
	// example:
	//
	// on
	WithInternalVip *string `json:"WithInternalVip,omitempty" xml:"WithInternalVip,omitempty"`
}

func (s GetMediaConnectFlowInputRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMediaConnectFlowInputRequest) GoString() string {
	return s.String()
}

func (s *GetMediaConnectFlowInputRequest) GetFlowId() *string {
	return s.FlowId
}

func (s *GetMediaConnectFlowInputRequest) GetWithInternalVip() *string {
	return s.WithInternalVip
}

func (s *GetMediaConnectFlowInputRequest) SetFlowId(v string) *GetMediaConnectFlowInputRequest {
	s.FlowId = &v
	return s
}

func (s *GetMediaConnectFlowInputRequest) SetWithInternalVip(v string) *GetMediaConnectFlowInputRequest {
	s.WithInternalVip = &v
	return s
}

func (s *GetMediaConnectFlowInputRequest) Validate() error {
	return dara.Validate(s)
}
