// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnbindSatelliteMachineResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UnbindSatelliteMachineResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UnbindSatelliteMachineResponse
	GetStatusCode() *int32
	SetBody(v *UnbindSatelliteMachineResponseBody) *UnbindSatelliteMachineResponse
	GetBody() *UnbindSatelliteMachineResponseBody
}

type UnbindSatelliteMachineResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UnbindSatelliteMachineResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UnbindSatelliteMachineResponse) String() string {
	return dara.Prettify(s)
}

func (s UnbindSatelliteMachineResponse) GoString() string {
	return s.String()
}

func (s *UnbindSatelliteMachineResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UnbindSatelliteMachineResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UnbindSatelliteMachineResponse) GetBody() *UnbindSatelliteMachineResponseBody {
	return s.Body
}

func (s *UnbindSatelliteMachineResponse) SetHeaders(v map[string]*string) *UnbindSatelliteMachineResponse {
	s.Headers = v
	return s
}

func (s *UnbindSatelliteMachineResponse) SetStatusCode(v int32) *UnbindSatelliteMachineResponse {
	s.StatusCode = &v
	return s
}

func (s *UnbindSatelliteMachineResponse) SetBody(v *UnbindSatelliteMachineResponseBody) *UnbindSatelliteMachineResponse {
	s.Body = v
	return s
}

func (s *UnbindSatelliteMachineResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
