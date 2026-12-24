// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDimTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetDimTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetDimTableResponse
	GetStatusCode() *int32
	SetBody(v *GetDimTableResponseBody) *GetDimTableResponse
	GetBody() *GetDimTableResponseBody
}

type GetDimTableResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetDimTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetDimTableResponse) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableResponse) GoString() string {
	return s.String()
}

func (s *GetDimTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetDimTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetDimTableResponse) GetBody() *GetDimTableResponseBody {
	return s.Body
}

func (s *GetDimTableResponse) SetHeaders(v map[string]*string) *GetDimTableResponse {
	s.Headers = v
	return s
}

func (s *GetDimTableResponse) SetStatusCode(v int32) *GetDimTableResponse {
	s.StatusCode = &v
	return s
}

func (s *GetDimTableResponse) SetBody(v *GetDimTableResponseBody) *GetDimTableResponse {
	s.Body = v
	return s
}

func (s *GetDimTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
