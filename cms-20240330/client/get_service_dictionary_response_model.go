// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetServiceDictionaryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetServiceDictionaryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetServiceDictionaryResponse
	GetStatusCode() *int32
	SetBody(v *GetServiceDictionaryResponseBody) *GetServiceDictionaryResponse
	GetBody() *GetServiceDictionaryResponseBody
}

type GetServiceDictionaryResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetServiceDictionaryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetServiceDictionaryResponse) String() string {
	return dara.Prettify(s)
}

func (s GetServiceDictionaryResponse) GoString() string {
	return s.String()
}

func (s *GetServiceDictionaryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetServiceDictionaryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetServiceDictionaryResponse) GetBody() *GetServiceDictionaryResponseBody {
	return s.Body
}

func (s *GetServiceDictionaryResponse) SetHeaders(v map[string]*string) *GetServiceDictionaryResponse {
	s.Headers = v
	return s
}

func (s *GetServiceDictionaryResponse) SetStatusCode(v int32) *GetServiceDictionaryResponse {
	s.StatusCode = &v
	return s
}

func (s *GetServiceDictionaryResponse) SetBody(v *GetServiceDictionaryResponseBody) *GetServiceDictionaryResponse {
	s.Body = v
	return s
}

func (s *GetServiceDictionaryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
