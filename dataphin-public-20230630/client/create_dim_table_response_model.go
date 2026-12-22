// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDimTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateDimTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateDimTableResponse
	GetStatusCode() *int32
	SetBody(v *CreateDimTableResponseBody) *CreateDimTableResponse
	GetBody() *CreateDimTableResponseBody
}

type CreateDimTableResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateDimTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateDimTableResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateDimTableResponse) GoString() string {
	return s.String()
}

func (s *CreateDimTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateDimTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateDimTableResponse) GetBody() *CreateDimTableResponseBody {
	return s.Body
}

func (s *CreateDimTableResponse) SetHeaders(v map[string]*string) *CreateDimTableResponse {
	s.Headers = v
	return s
}

func (s *CreateDimTableResponse) SetStatusCode(v int32) *CreateDimTableResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateDimTableResponse) SetBody(v *CreateDimTableResponseBody) *CreateDimTableResponse {
	s.Body = v
	return s
}

func (s *CreateDimTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
