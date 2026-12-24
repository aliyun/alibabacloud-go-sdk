// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetObjectVersionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetObjectVersionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetObjectVersionsResponse
	GetStatusCode() *int32
	SetBody(v *GetObjectVersionsResponseBody) *GetObjectVersionsResponse
	GetBody() *GetObjectVersionsResponseBody
}

type GetObjectVersionsResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetObjectVersionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetObjectVersionsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetObjectVersionsResponse) GoString() string {
	return s.String()
}

func (s *GetObjectVersionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetObjectVersionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetObjectVersionsResponse) GetBody() *GetObjectVersionsResponseBody {
	return s.Body
}

func (s *GetObjectVersionsResponse) SetHeaders(v map[string]*string) *GetObjectVersionsResponse {
	s.Headers = v
	return s
}

func (s *GetObjectVersionsResponse) SetStatusCode(v int32) *GetObjectVersionsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetObjectVersionsResponse) SetBody(v *GetObjectVersionsResponseBody) *GetObjectVersionsResponse {
	s.Body = v
	return s
}

func (s *GetObjectVersionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
