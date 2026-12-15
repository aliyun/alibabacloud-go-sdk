// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iResolveIncidentResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ResolveIncidentResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ResolveIncidentResponse
	GetStatusCode() *int32
	SetBody(v *ResolveIncidentResponseBody) *ResolveIncidentResponse
	GetBody() *ResolveIncidentResponseBody
}

type ResolveIncidentResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ResolveIncidentResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ResolveIncidentResponse) String() string {
	return dara.Prettify(s)
}

func (s ResolveIncidentResponse) GoString() string {
	return s.String()
}

func (s *ResolveIncidentResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ResolveIncidentResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ResolveIncidentResponse) GetBody() *ResolveIncidentResponseBody {
	return s.Body
}

func (s *ResolveIncidentResponse) SetHeaders(v map[string]*string) *ResolveIncidentResponse {
	s.Headers = v
	return s
}

func (s *ResolveIncidentResponse) SetStatusCode(v int32) *ResolveIncidentResponse {
	s.StatusCode = &v
	return s
}

func (s *ResolveIncidentResponse) SetBody(v *ResolveIncidentResponseBody) *ResolveIncidentResponse {
	s.Body = v
	return s
}

func (s *ResolveIncidentResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
