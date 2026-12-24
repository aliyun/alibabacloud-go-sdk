// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTagsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateTagsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateTagsResponse
	GetStatusCode() *int32
	SetBody(v *UpdateTagsResponseBody) *UpdateTagsResponse
	GetBody() *UpdateTagsResponseBody
}

type UpdateTagsResponse struct {
	Headers    map[string]*string      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateTagsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateTagsResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateTagsResponse) GoString() string {
	return s.String()
}

func (s *UpdateTagsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateTagsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateTagsResponse) GetBody() *UpdateTagsResponseBody {
	return s.Body
}

func (s *UpdateTagsResponse) SetHeaders(v map[string]*string) *UpdateTagsResponse {
	s.Headers = v
	return s
}

func (s *UpdateTagsResponse) SetStatusCode(v int32) *UpdateTagsResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateTagsResponse) SetBody(v *UpdateTagsResponseBody) *UpdateTagsResponse {
	s.Body = v
	return s
}

func (s *UpdateTagsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
