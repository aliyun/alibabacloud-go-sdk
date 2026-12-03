// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iForcedFailoverResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ForcedFailoverResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ForcedFailoverResponse
	GetStatusCode() *int32
	SetBody(v *ForcedFailoverResponseBody) *ForcedFailoverResponse
	GetBody() *ForcedFailoverResponseBody
}

type ForcedFailoverResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ForcedFailoverResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ForcedFailoverResponse) String() string {
	return dara.Prettify(s)
}

func (s ForcedFailoverResponse) GoString() string {
	return s.String()
}

func (s *ForcedFailoverResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ForcedFailoverResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ForcedFailoverResponse) GetBody() *ForcedFailoverResponseBody {
	return s.Body
}

func (s *ForcedFailoverResponse) SetHeaders(v map[string]*string) *ForcedFailoverResponse {
	s.Headers = v
	return s
}

func (s *ForcedFailoverResponse) SetStatusCode(v int32) *ForcedFailoverResponse {
	s.StatusCode = &v
	return s
}

func (s *ForcedFailoverResponse) SetBody(v *ForcedFailoverResponseBody) *ForcedFailoverResponse {
	s.Body = v
	return s
}

func (s *ForcedFailoverResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
