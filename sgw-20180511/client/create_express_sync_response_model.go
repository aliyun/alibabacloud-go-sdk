// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateExpressSyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateExpressSyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateExpressSyncResponse
	GetStatusCode() *int32
	SetBody(v *CreateExpressSyncResponseBody) *CreateExpressSyncResponse
	GetBody() *CreateExpressSyncResponseBody
}

type CreateExpressSyncResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateExpressSyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateExpressSyncResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateExpressSyncResponse) GoString() string {
	return s.String()
}

func (s *CreateExpressSyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateExpressSyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateExpressSyncResponse) GetBody() *CreateExpressSyncResponseBody {
	return s.Body
}

func (s *CreateExpressSyncResponse) SetHeaders(v map[string]*string) *CreateExpressSyncResponse {
	s.Headers = v
	return s
}

func (s *CreateExpressSyncResponse) SetStatusCode(v int32) *CreateExpressSyncResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateExpressSyncResponse) SetBody(v *CreateExpressSyncResponseBody) *CreateExpressSyncResponse {
	s.Body = v
	return s
}

func (s *CreateExpressSyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
