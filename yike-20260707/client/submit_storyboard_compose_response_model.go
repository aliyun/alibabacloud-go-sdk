// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitStoryboardComposeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitStoryboardComposeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitStoryboardComposeResponse
	GetStatusCode() *int32
	SetBody(v *SubmitStoryboardComposeResponseBody) *SubmitStoryboardComposeResponse
	GetBody() *SubmitStoryboardComposeResponseBody
}

type SubmitStoryboardComposeResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitStoryboardComposeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitStoryboardComposeResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardComposeResponse) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardComposeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitStoryboardComposeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitStoryboardComposeResponse) GetBody() *SubmitStoryboardComposeResponseBody {
	return s.Body
}

func (s *SubmitStoryboardComposeResponse) SetHeaders(v map[string]*string) *SubmitStoryboardComposeResponse {
	s.Headers = v
	return s
}

func (s *SubmitStoryboardComposeResponse) SetStatusCode(v int32) *SubmitStoryboardComposeResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitStoryboardComposeResponse) SetBody(v *SubmitStoryboardComposeResponseBody) *SubmitStoryboardComposeResponse {
	s.Body = v
	return s
}

func (s *SubmitStoryboardComposeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
