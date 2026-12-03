// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModuleVersionCodeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetModuleVersionCodeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetModuleVersionCodeResponse
	GetStatusCode() *int32
	SetBody(v *GetModuleVersionCodeResponseBody) *GetModuleVersionCodeResponse
	GetBody() *GetModuleVersionCodeResponseBody
}

type GetModuleVersionCodeResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetModuleVersionCodeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetModuleVersionCodeResponse) String() string {
	return dara.Prettify(s)
}

func (s GetModuleVersionCodeResponse) GoString() string {
	return s.String()
}

func (s *GetModuleVersionCodeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetModuleVersionCodeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetModuleVersionCodeResponse) GetBody() *GetModuleVersionCodeResponseBody {
	return s.Body
}

func (s *GetModuleVersionCodeResponse) SetHeaders(v map[string]*string) *GetModuleVersionCodeResponse {
	s.Headers = v
	return s
}

func (s *GetModuleVersionCodeResponse) SetStatusCode(v int32) *GetModuleVersionCodeResponse {
	s.StatusCode = &v
	return s
}

func (s *GetModuleVersionCodeResponse) SetBody(v *GetModuleVersionCodeResponseBody) *GetModuleVersionCodeResponse {
	s.Body = v
	return s
}

func (s *GetModuleVersionCodeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
