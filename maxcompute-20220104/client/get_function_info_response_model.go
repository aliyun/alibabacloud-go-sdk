// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFunctionInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetFunctionInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetFunctionInfoResponse
	GetStatusCode() *int32
	SetBody(v *GetFunctionInfoResponseBody) *GetFunctionInfoResponse
	GetBody() *GetFunctionInfoResponseBody
}

type GetFunctionInfoResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetFunctionInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetFunctionInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s GetFunctionInfoResponse) GoString() string {
	return s.String()
}

func (s *GetFunctionInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetFunctionInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetFunctionInfoResponse) GetBody() *GetFunctionInfoResponseBody {
	return s.Body
}

func (s *GetFunctionInfoResponse) SetHeaders(v map[string]*string) *GetFunctionInfoResponse {
	s.Headers = v
	return s
}

func (s *GetFunctionInfoResponse) SetStatusCode(v int32) *GetFunctionInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetFunctionInfoResponse) SetBody(v *GetFunctionInfoResponseBody) *GetFunctionInfoResponse {
	s.Body = v
	return s
}

func (s *GetFunctionInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
