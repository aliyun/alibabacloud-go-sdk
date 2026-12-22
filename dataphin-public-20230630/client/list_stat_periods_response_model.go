// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListStatPeriodsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListStatPeriodsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListStatPeriodsResponse
	GetStatusCode() *int32
	SetBody(v *ListStatPeriodsResponseBody) *ListStatPeriodsResponse
	GetBody() *ListStatPeriodsResponseBody
}

type ListStatPeriodsResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListStatPeriodsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListStatPeriodsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListStatPeriodsResponse) GoString() string {
	return s.String()
}

func (s *ListStatPeriodsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListStatPeriodsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListStatPeriodsResponse) GetBody() *ListStatPeriodsResponseBody {
	return s.Body
}

func (s *ListStatPeriodsResponse) SetHeaders(v map[string]*string) *ListStatPeriodsResponse {
	s.Headers = v
	return s
}

func (s *ListStatPeriodsResponse) SetStatusCode(v int32) *ListStatPeriodsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListStatPeriodsResponse) SetBody(v *ListStatPeriodsResponseBody) *ListStatPeriodsResponse {
	s.Body = v
	return s
}

func (s *ListStatPeriodsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
