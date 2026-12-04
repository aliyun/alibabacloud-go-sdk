// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSatelliteMachinesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSatelliteMachinesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSatelliteMachinesResponse
	GetStatusCode() *int32
	SetBody(v *ListSatelliteMachinesResponseBody) *ListSatelliteMachinesResponse
	GetBody() *ListSatelliteMachinesResponseBody
}

type ListSatelliteMachinesResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSatelliteMachinesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSatelliteMachinesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteMachinesResponse) GoString() string {
	return s.String()
}

func (s *ListSatelliteMachinesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSatelliteMachinesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSatelliteMachinesResponse) GetBody() *ListSatelliteMachinesResponseBody {
	return s.Body
}

func (s *ListSatelliteMachinesResponse) SetHeaders(v map[string]*string) *ListSatelliteMachinesResponse {
	s.Headers = v
	return s
}

func (s *ListSatelliteMachinesResponse) SetStatusCode(v int32) *ListSatelliteMachinesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSatelliteMachinesResponse) SetBody(v *ListSatelliteMachinesResponseBody) *ListSatelliteMachinesResponse {
	s.Body = v
	return s
}

func (s *ListSatelliteMachinesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
