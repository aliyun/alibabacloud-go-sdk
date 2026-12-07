// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDisasterRecoveriesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListDisasterRecoveriesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListDisasterRecoveriesResponse
	GetStatusCode() *int32
	SetBody(v *ListDisasterRecoveriesResponseBody) *ListDisasterRecoveriesResponse
	GetBody() *ListDisasterRecoveriesResponseBody
}

type ListDisasterRecoveriesResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDisasterRecoveriesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDisasterRecoveriesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveriesResponse) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveriesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListDisasterRecoveriesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListDisasterRecoveriesResponse) GetBody() *ListDisasterRecoveriesResponseBody {
	return s.Body
}

func (s *ListDisasterRecoveriesResponse) SetHeaders(v map[string]*string) *ListDisasterRecoveriesResponse {
	s.Headers = v
	return s
}

func (s *ListDisasterRecoveriesResponse) SetStatusCode(v int32) *ListDisasterRecoveriesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDisasterRecoveriesResponse) SetBody(v *ListDisasterRecoveriesResponseBody) *ListDisasterRecoveriesResponse {
	s.Body = v
	return s
}

func (s *ListDisasterRecoveriesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
