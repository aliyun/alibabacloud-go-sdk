// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLivyServerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListLivyServerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListLivyServerResponse
	GetStatusCode() *int32
	SetBody(v *ListLivyServerResponseBody) *ListLivyServerResponse
	GetBody() *ListLivyServerResponseBody
}

type ListLivyServerResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListLivyServerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListLivyServerResponse) String() string {
	return dara.Prettify(s)
}

func (s ListLivyServerResponse) GoString() string {
	return s.String()
}

func (s *ListLivyServerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListLivyServerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListLivyServerResponse) GetBody() *ListLivyServerResponseBody {
	return s.Body
}

func (s *ListLivyServerResponse) SetHeaders(v map[string]*string) *ListLivyServerResponse {
	s.Headers = v
	return s
}

func (s *ListLivyServerResponse) SetStatusCode(v int32) *ListLivyServerResponse {
	s.StatusCode = &v
	return s
}

func (s *ListLivyServerResponse) SetBody(v *ListLivyServerResponseBody) *ListLivyServerResponse {
	s.Body = v
	return s
}

func (s *ListLivyServerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
