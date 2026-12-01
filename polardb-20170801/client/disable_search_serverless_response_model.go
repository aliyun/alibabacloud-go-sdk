// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableSearchServerlessResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableSearchServerlessResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableSearchServerlessResponse
	GetStatusCode() *int32
	SetBody(v *DisableSearchServerlessResponseBody) *DisableSearchServerlessResponse
	GetBody() *DisableSearchServerlessResponseBody
}

type DisableSearchServerlessResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableSearchServerlessResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableSearchServerlessResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableSearchServerlessResponse) GoString() string {
	return s.String()
}

func (s *DisableSearchServerlessResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableSearchServerlessResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableSearchServerlessResponse) GetBody() *DisableSearchServerlessResponseBody {
	return s.Body
}

func (s *DisableSearchServerlessResponse) SetHeaders(v map[string]*string) *DisableSearchServerlessResponse {
	s.Headers = v
	return s
}

func (s *DisableSearchServerlessResponse) SetStatusCode(v int32) *DisableSearchServerlessResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableSearchServerlessResponse) SetBody(v *DisableSearchServerlessResponseBody) *DisableSearchServerlessResponse {
	s.Body = v
	return s
}

func (s *DisableSearchServerlessResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
