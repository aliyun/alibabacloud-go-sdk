// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetIfSupportMultiAzResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetIfSupportMultiAzResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetIfSupportMultiAzResponse
	GetStatusCode() *int32
	SetBody(v *GetIfSupportMultiAzResponseBody) *GetIfSupportMultiAzResponse
	GetBody() *GetIfSupportMultiAzResponseBody
}

type GetIfSupportMultiAzResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetIfSupportMultiAzResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetIfSupportMultiAzResponse) String() string {
	return dara.Prettify(s)
}

func (s GetIfSupportMultiAzResponse) GoString() string {
	return s.String()
}

func (s *GetIfSupportMultiAzResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetIfSupportMultiAzResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetIfSupportMultiAzResponse) GetBody() *GetIfSupportMultiAzResponseBody {
	return s.Body
}

func (s *GetIfSupportMultiAzResponse) SetHeaders(v map[string]*string) *GetIfSupportMultiAzResponse {
	s.Headers = v
	return s
}

func (s *GetIfSupportMultiAzResponse) SetStatusCode(v int32) *GetIfSupportMultiAzResponse {
	s.StatusCode = &v
	return s
}

func (s *GetIfSupportMultiAzResponse) SetBody(v *GetIfSupportMultiAzResponseBody) *GetIfSupportMultiAzResponse {
	s.Body = v
	return s
}

func (s *GetIfSupportMultiAzResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
