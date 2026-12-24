// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDerivedIndexVersionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetDerivedIndexVersionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetDerivedIndexVersionResponse
	GetStatusCode() *int32
	SetBody(v *GetDerivedIndexVersionResponseBody) *GetDerivedIndexVersionResponse
	GetBody() *GetDerivedIndexVersionResponseBody
}

type GetDerivedIndexVersionResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetDerivedIndexVersionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetDerivedIndexVersionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionResponse) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetDerivedIndexVersionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetDerivedIndexVersionResponse) GetBody() *GetDerivedIndexVersionResponseBody {
	return s.Body
}

func (s *GetDerivedIndexVersionResponse) SetHeaders(v map[string]*string) *GetDerivedIndexVersionResponse {
	s.Headers = v
	return s
}

func (s *GetDerivedIndexVersionResponse) SetStatusCode(v int32) *GetDerivedIndexVersionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetDerivedIndexVersionResponse) SetBody(v *GetDerivedIndexVersionResponseBody) *GetDerivedIndexVersionResponse {
	s.Body = v
	return s
}

func (s *GetDerivedIndexVersionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
