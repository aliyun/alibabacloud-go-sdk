// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListServiceIncidentsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListServiceIncidentsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListServiceIncidentsResponse
	GetStatusCode() *int32
	SetBody(v *ListServiceIncidentsResponseBody) *ListServiceIncidentsResponse
	GetBody() *ListServiceIncidentsResponseBody
}

type ListServiceIncidentsResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListServiceIncidentsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListServiceIncidentsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListServiceIncidentsResponse) GoString() string {
	return s.String()
}

func (s *ListServiceIncidentsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListServiceIncidentsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListServiceIncidentsResponse) GetBody() *ListServiceIncidentsResponseBody {
	return s.Body
}

func (s *ListServiceIncidentsResponse) SetHeaders(v map[string]*string) *ListServiceIncidentsResponse {
	s.Headers = v
	return s
}

func (s *ListServiceIncidentsResponse) SetStatusCode(v int32) *ListServiceIncidentsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListServiceIncidentsResponse) SetBody(v *ListServiceIncidentsResponseBody) *ListServiceIncidentsResponse {
	s.Body = v
	return s
}

func (s *ListServiceIncidentsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
