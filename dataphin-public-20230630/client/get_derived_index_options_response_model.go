// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDerivedIndexOptionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetDerivedIndexOptionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetDerivedIndexOptionsResponse
	GetStatusCode() *int32
	SetBody(v *GetDerivedIndexOptionsResponseBody) *GetDerivedIndexOptionsResponse
	GetBody() *GetDerivedIndexOptionsResponseBody
}

type GetDerivedIndexOptionsResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetDerivedIndexOptionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetDerivedIndexOptionsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexOptionsResponse) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexOptionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetDerivedIndexOptionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetDerivedIndexOptionsResponse) GetBody() *GetDerivedIndexOptionsResponseBody {
	return s.Body
}

func (s *GetDerivedIndexOptionsResponse) SetHeaders(v map[string]*string) *GetDerivedIndexOptionsResponse {
	s.Headers = v
	return s
}

func (s *GetDerivedIndexOptionsResponse) SetStatusCode(v int32) *GetDerivedIndexOptionsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetDerivedIndexOptionsResponse) SetBody(v *GetDerivedIndexOptionsResponseBody) *GetDerivedIndexOptionsResponse {
	s.Body = v
	return s
}

func (s *GetDerivedIndexOptionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
