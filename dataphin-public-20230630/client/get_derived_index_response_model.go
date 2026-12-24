// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDerivedIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetDerivedIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetDerivedIndexResponse
	GetStatusCode() *int32
	SetBody(v *GetDerivedIndexResponseBody) *GetDerivedIndexResponse
	GetBody() *GetDerivedIndexResponseBody
}

type GetDerivedIndexResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetDerivedIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetDerivedIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexResponse) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetDerivedIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetDerivedIndexResponse) GetBody() *GetDerivedIndexResponseBody {
	return s.Body
}

func (s *GetDerivedIndexResponse) SetHeaders(v map[string]*string) *GetDerivedIndexResponse {
	s.Headers = v
	return s
}

func (s *GetDerivedIndexResponse) SetStatusCode(v int32) *GetDerivedIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *GetDerivedIndexResponse) SetBody(v *GetDerivedIndexResponseBody) *GetDerivedIndexResponse {
	s.Body = v
	return s
}

func (s *GetDerivedIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
