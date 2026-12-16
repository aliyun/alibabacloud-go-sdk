// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAccountLabelResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAccountLabelResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAccountLabelResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAccountLabelResponseBody) *UpdateAccountLabelResponse
	GetBody() *UpdateAccountLabelResponseBody
}

type UpdateAccountLabelResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAccountLabelResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAccountLabelResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAccountLabelResponse) GoString() string {
	return s.String()
}

func (s *UpdateAccountLabelResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAccountLabelResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAccountLabelResponse) GetBody() *UpdateAccountLabelResponseBody {
	return s.Body
}

func (s *UpdateAccountLabelResponse) SetHeaders(v map[string]*string) *UpdateAccountLabelResponse {
	s.Headers = v
	return s
}

func (s *UpdateAccountLabelResponse) SetStatusCode(v int32) *UpdateAccountLabelResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAccountLabelResponse) SetBody(v *UpdateAccountLabelResponseBody) *UpdateAccountLabelResponse {
	s.Body = v
	return s
}

func (s *UpdateAccountLabelResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
