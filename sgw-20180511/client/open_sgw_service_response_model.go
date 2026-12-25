// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenSgwServiceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OpenSgwServiceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OpenSgwServiceResponse
	GetStatusCode() *int32
	SetBody(v *OpenSgwServiceResponseBody) *OpenSgwServiceResponse
	GetBody() *OpenSgwServiceResponseBody
}

type OpenSgwServiceResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OpenSgwServiceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OpenSgwServiceResponse) String() string {
	return dara.Prettify(s)
}

func (s OpenSgwServiceResponse) GoString() string {
	return s.String()
}

func (s *OpenSgwServiceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OpenSgwServiceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OpenSgwServiceResponse) GetBody() *OpenSgwServiceResponseBody {
	return s.Body
}

func (s *OpenSgwServiceResponse) SetHeaders(v map[string]*string) *OpenSgwServiceResponse {
	s.Headers = v
	return s
}

func (s *OpenSgwServiceResponse) SetStatusCode(v int32) *OpenSgwServiceResponse {
	s.StatusCode = &v
	return s
}

func (s *OpenSgwServiceResponse) SetBody(v *OpenSgwServiceResponseBody) *OpenSgwServiceResponse {
	s.Body = v
	return s
}

func (s *OpenSgwServiceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
