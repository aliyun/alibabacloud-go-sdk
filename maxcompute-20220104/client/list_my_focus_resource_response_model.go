// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMyFocusResourceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListMyFocusResourceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListMyFocusResourceResponse
	GetStatusCode() *int32
	SetBody(v *ListMyFocusResourceResponseBody) *ListMyFocusResourceResponse
	GetBody() *ListMyFocusResourceResponseBody
}

type ListMyFocusResourceResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListMyFocusResourceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListMyFocusResourceResponse) String() string {
	return dara.Prettify(s)
}

func (s ListMyFocusResourceResponse) GoString() string {
	return s.String()
}

func (s *ListMyFocusResourceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListMyFocusResourceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListMyFocusResourceResponse) GetBody() *ListMyFocusResourceResponseBody {
	return s.Body
}

func (s *ListMyFocusResourceResponse) SetHeaders(v map[string]*string) *ListMyFocusResourceResponse {
	s.Headers = v
	return s
}

func (s *ListMyFocusResourceResponse) SetStatusCode(v int32) *ListMyFocusResourceResponse {
	s.StatusCode = &v
	return s
}

func (s *ListMyFocusResourceResponse) SetBody(v *ListMyFocusResourceResponseBody) *ListMyFocusResourceResponse {
	s.Body = v
	return s
}

func (s *ListMyFocusResourceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
