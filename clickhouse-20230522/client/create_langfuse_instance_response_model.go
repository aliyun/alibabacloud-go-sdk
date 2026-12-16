// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLangfuseInstanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateLangfuseInstanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateLangfuseInstanceResponse
	GetStatusCode() *int32
	SetBody(v *CreateLangfuseInstanceResponseBody) *CreateLangfuseInstanceResponse
	GetBody() *CreateLangfuseInstanceResponseBody
}

type CreateLangfuseInstanceResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateLangfuseInstanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateLangfuseInstanceResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateLangfuseInstanceResponse) GoString() string {
	return s.String()
}

func (s *CreateLangfuseInstanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateLangfuseInstanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateLangfuseInstanceResponse) GetBody() *CreateLangfuseInstanceResponseBody {
	return s.Body
}

func (s *CreateLangfuseInstanceResponse) SetHeaders(v map[string]*string) *CreateLangfuseInstanceResponse {
	s.Headers = v
	return s
}

func (s *CreateLangfuseInstanceResponse) SetStatusCode(v int32) *CreateLangfuseInstanceResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateLangfuseInstanceResponse) SetBody(v *CreateLangfuseInstanceResponseBody) *CreateLangfuseInstanceResponse {
	s.Body = v
	return s
}

func (s *CreateLangfuseInstanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
