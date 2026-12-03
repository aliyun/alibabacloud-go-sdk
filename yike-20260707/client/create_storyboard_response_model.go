// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateStoryboardResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateStoryboardResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateStoryboardResponse
	GetStatusCode() *int32
	SetBody(v *CreateStoryboardResponseBody) *CreateStoryboardResponse
	GetBody() *CreateStoryboardResponseBody
}

type CreateStoryboardResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateStoryboardResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateStoryboardResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateStoryboardResponse) GoString() string {
	return s.String()
}

func (s *CreateStoryboardResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateStoryboardResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateStoryboardResponse) GetBody() *CreateStoryboardResponseBody {
	return s.Body
}

func (s *CreateStoryboardResponse) SetHeaders(v map[string]*string) *CreateStoryboardResponse {
	s.Headers = v
	return s
}

func (s *CreateStoryboardResponse) SetStatusCode(v int32) *CreateStoryboardResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateStoryboardResponse) SetBody(v *CreateStoryboardResponseBody) *CreateStoryboardResponse {
	s.Body = v
	return s
}

func (s *CreateStoryboardResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
