// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserResourceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListUserResourceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListUserResourceResponse
	GetStatusCode() *int32
	SetBody(v *ListUserResourceResponseBody) *ListUserResourceResponse
	GetBody() *ListUserResourceResponseBody
}

type ListUserResourceResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListUserResourceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListUserResourceResponse) String() string {
	return dara.Prettify(s)
}

func (s ListUserResourceResponse) GoString() string {
	return s.String()
}

func (s *ListUserResourceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListUserResourceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListUserResourceResponse) GetBody() *ListUserResourceResponseBody {
	return s.Body
}

func (s *ListUserResourceResponse) SetHeaders(v map[string]*string) *ListUserResourceResponse {
	s.Headers = v
	return s
}

func (s *ListUserResourceResponse) SetStatusCode(v int32) *ListUserResourceResponse {
	s.StatusCode = &v
	return s
}

func (s *ListUserResourceResponse) SetBody(v *ListUserResourceResponseBody) *ListUserResourceResponse {
	s.Body = v
	return s
}

func (s *ListUserResourceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
