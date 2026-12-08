// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteModelOperatorServiceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteModelOperatorServiceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteModelOperatorServiceResponse
	GetStatusCode() *int32
	SetBody(v *DeleteModelOperatorServiceResponseBody) *DeleteModelOperatorServiceResponse
	GetBody() *DeleteModelOperatorServiceResponseBody
}

type DeleteModelOperatorServiceResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteModelOperatorServiceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteModelOperatorServiceResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteModelOperatorServiceResponse) GoString() string {
	return s.String()
}

func (s *DeleteModelOperatorServiceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteModelOperatorServiceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteModelOperatorServiceResponse) GetBody() *DeleteModelOperatorServiceResponseBody {
	return s.Body
}

func (s *DeleteModelOperatorServiceResponse) SetHeaders(v map[string]*string) *DeleteModelOperatorServiceResponse {
	s.Headers = v
	return s
}

func (s *DeleteModelOperatorServiceResponse) SetStatusCode(v int32) *DeleteModelOperatorServiceResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteModelOperatorServiceResponse) SetBody(v *DeleteModelOperatorServiceResponseBody) *DeleteModelOperatorServiceResponse {
	s.Body = v
	return s
}

func (s *DeleteModelOperatorServiceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
