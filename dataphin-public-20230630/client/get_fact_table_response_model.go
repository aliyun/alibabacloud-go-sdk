// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFactTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetFactTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetFactTableResponse
	GetStatusCode() *int32
	SetBody(v *GetFactTableResponseBody) *GetFactTableResponse
	GetBody() *GetFactTableResponseBody
}

type GetFactTableResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetFactTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetFactTableResponse) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableResponse) GoString() string {
	return s.String()
}

func (s *GetFactTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetFactTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetFactTableResponse) GetBody() *GetFactTableResponseBody {
	return s.Body
}

func (s *GetFactTableResponse) SetHeaders(v map[string]*string) *GetFactTableResponse {
	s.Headers = v
	return s
}

func (s *GetFactTableResponse) SetStatusCode(v int32) *GetFactTableResponse {
	s.StatusCode = &v
	return s
}

func (s *GetFactTableResponse) SetBody(v *GetFactTableResponseBody) *GetFactTableResponse {
	s.Body = v
	return s
}

func (s *GetFactTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
