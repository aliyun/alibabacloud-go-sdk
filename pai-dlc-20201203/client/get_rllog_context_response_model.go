// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLLogContextResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetRLLogContextResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetRLLogContextResponse
	GetStatusCode() *int32
	SetBody(v *GetRLLogContextResponseBody) *GetRLLogContextResponse
	GetBody() *GetRLLogContextResponseBody
}

type GetRLLogContextResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetRLLogContextResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetRLLogContextResponse) String() string {
	return dara.Prettify(s)
}

func (s GetRLLogContextResponse) GoString() string {
	return s.String()
}

func (s *GetRLLogContextResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetRLLogContextResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetRLLogContextResponse) GetBody() *GetRLLogContextResponseBody {
	return s.Body
}

func (s *GetRLLogContextResponse) SetHeaders(v map[string]*string) *GetRLLogContextResponse {
	s.Headers = v
	return s
}

func (s *GetRLLogContextResponse) SetStatusCode(v int32) *GetRLLogContextResponse {
	s.StatusCode = &v
	return s
}

func (s *GetRLLogContextResponse) SetBody(v *GetRLLogContextResponseBody) *GetRLLogContextResponse {
	s.Body = v
	return s
}

func (s *GetRLLogContextResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
