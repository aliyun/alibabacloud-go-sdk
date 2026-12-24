// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPutIncidentCommandResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *PutIncidentCommandResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *PutIncidentCommandResponse
	GetStatusCode() *int32
	SetBody(v *PutIncidentCommandResponseBody) *PutIncidentCommandResponse
	GetBody() *PutIncidentCommandResponseBody
}

type PutIncidentCommandResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PutIncidentCommandResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PutIncidentCommandResponse) String() string {
	return dara.Prettify(s)
}

func (s PutIncidentCommandResponse) GoString() string {
	return s.String()
}

func (s *PutIncidentCommandResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *PutIncidentCommandResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *PutIncidentCommandResponse) GetBody() *PutIncidentCommandResponseBody {
	return s.Body
}

func (s *PutIncidentCommandResponse) SetHeaders(v map[string]*string) *PutIncidentCommandResponse {
	s.Headers = v
	return s
}

func (s *PutIncidentCommandResponse) SetStatusCode(v int32) *PutIncidentCommandResponse {
	s.StatusCode = &v
	return s
}

func (s *PutIncidentCommandResponse) SetBody(v *PutIncidentCommandResponseBody) *PutIncidentCommandResponse {
	s.Body = v
	return s
}

func (s *PutIncidentCommandResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
