// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTestObjectCaseResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetTestObjectCaseResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetTestObjectCaseResponse
	GetStatusCode() *int32
	SetBody(v *GetTestObjectCaseResponseBody) *GetTestObjectCaseResponse
	GetBody() *GetTestObjectCaseResponseBody
}

type GetTestObjectCaseResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTestObjectCaseResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTestObjectCaseResponse) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectCaseResponse) GoString() string {
	return s.String()
}

func (s *GetTestObjectCaseResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetTestObjectCaseResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetTestObjectCaseResponse) GetBody() *GetTestObjectCaseResponseBody {
	return s.Body
}

func (s *GetTestObjectCaseResponse) SetHeaders(v map[string]*string) *GetTestObjectCaseResponse {
	s.Headers = v
	return s
}

func (s *GetTestObjectCaseResponse) SetStatusCode(v int32) *GetTestObjectCaseResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTestObjectCaseResponse) SetBody(v *GetTestObjectCaseResponseBody) *GetTestObjectCaseResponse {
	s.Body = v
	return s
}

func (s *GetTestObjectCaseResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
