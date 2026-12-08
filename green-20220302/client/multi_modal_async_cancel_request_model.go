// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMultiModalAsyncCancelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetService(v string) *MultiModalAsyncCancelRequest
	GetService() *string
	SetServiceParameters(v string) *MultiModalAsyncCancelRequest
	GetServiceParameters() *string
}

type MultiModalAsyncCancelRequest struct {
	// The type of the moderation service. Valid values:
	//
	// audio_stream_security_check
	//
	// example:
	//
	// audio_stream_security_check
	Service *string `json:"Service,omitempty" xml:"Service,omitempty"`
	// The set of parameters required by the moderation service, in JSON string format.
	//
	// taskId: required. The task ID.
	//
	// example:
	//
	// {"taskId":"au_s_xxx"}
	ServiceParameters *string `json:"ServiceParameters,omitempty" xml:"ServiceParameters,omitempty"`
}

func (s MultiModalAsyncCancelRequest) String() string {
	return dara.Prettify(s)
}

func (s MultiModalAsyncCancelRequest) GoString() string {
	return s.String()
}

func (s *MultiModalAsyncCancelRequest) GetService() *string {
	return s.Service
}

func (s *MultiModalAsyncCancelRequest) GetServiceParameters() *string {
	return s.ServiceParameters
}

func (s *MultiModalAsyncCancelRequest) SetService(v string) *MultiModalAsyncCancelRequest {
	s.Service = &v
	return s
}

func (s *MultiModalAsyncCancelRequest) SetServiceParameters(v string) *MultiModalAsyncCancelRequest {
	s.ServiceParameters = &v
	return s
}

func (s *MultiModalAsyncCancelRequest) Validate() error {
	return dara.Validate(s)
}
