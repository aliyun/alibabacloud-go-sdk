// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateModelOperatorServiceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateModelOperatorServiceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateModelOperatorServiceResponse
	GetStatusCode() *int32
	SetBody(v *CreateModelOperatorServiceResponseBody) *CreateModelOperatorServiceResponse
	GetBody() *CreateModelOperatorServiceResponseBody
}

type CreateModelOperatorServiceResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateModelOperatorServiceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateModelOperatorServiceResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateModelOperatorServiceResponse) GoString() string {
	return s.String()
}

func (s *CreateModelOperatorServiceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateModelOperatorServiceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateModelOperatorServiceResponse) GetBody() *CreateModelOperatorServiceResponseBody {
	return s.Body
}

func (s *CreateModelOperatorServiceResponse) SetHeaders(v map[string]*string) *CreateModelOperatorServiceResponse {
	s.Headers = v
	return s
}

func (s *CreateModelOperatorServiceResponse) SetStatusCode(v int32) *CreateModelOperatorServiceResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateModelOperatorServiceResponse) SetBody(v *CreateModelOperatorServiceResponseBody) *CreateModelOperatorServiceResponse {
	s.Body = v
	return s
}

func (s *CreateModelOperatorServiceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
