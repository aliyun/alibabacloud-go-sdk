// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFactTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateFactTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateFactTableResponse
	GetStatusCode() *int32
	SetBody(v *CreateFactTableResponseBody) *CreateFactTableResponse
	GetBody() *CreateFactTableResponseBody
}

type CreateFactTableResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateFactTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateFactTableResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateFactTableResponse) GoString() string {
	return s.String()
}

func (s *CreateFactTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateFactTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateFactTableResponse) GetBody() *CreateFactTableResponseBody {
	return s.Body
}

func (s *CreateFactTableResponse) SetHeaders(v map[string]*string) *CreateFactTableResponse {
	s.Headers = v
	return s
}

func (s *CreateFactTableResponse) SetStatusCode(v int32) *CreateFactTableResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateFactTableResponse) SetBody(v *CreateFactTableResponseBody) *CreateFactTableResponse {
	s.Body = v
	return s
}

func (s *CreateFactTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
