// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddMyFocusResourceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddMyFocusResourceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddMyFocusResourceResponse
	GetStatusCode() *int32
	SetBody(v *AddMyFocusResourceResponseBody) *AddMyFocusResourceResponse
	GetBody() *AddMyFocusResourceResponseBody
}

type AddMyFocusResourceResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddMyFocusResourceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddMyFocusResourceResponse) String() string {
	return dara.Prettify(s)
}

func (s AddMyFocusResourceResponse) GoString() string {
	return s.String()
}

func (s *AddMyFocusResourceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddMyFocusResourceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddMyFocusResourceResponse) GetBody() *AddMyFocusResourceResponseBody {
	return s.Body
}

func (s *AddMyFocusResourceResponse) SetHeaders(v map[string]*string) *AddMyFocusResourceResponse {
	s.Headers = v
	return s
}

func (s *AddMyFocusResourceResponse) SetStatusCode(v int32) *AddMyFocusResourceResponse {
	s.StatusCode = &v
	return s
}

func (s *AddMyFocusResourceResponse) SetBody(v *AddMyFocusResourceResponseBody) *AddMyFocusResourceResponse {
	s.Body = v
	return s
}

func (s *AddMyFocusResourceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
