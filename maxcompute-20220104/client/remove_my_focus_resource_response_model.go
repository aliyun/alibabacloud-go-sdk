// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveMyFocusResourceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveMyFocusResourceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveMyFocusResourceResponse
	GetStatusCode() *int32
	SetBody(v *RemoveMyFocusResourceResponseBody) *RemoveMyFocusResourceResponse
	GetBody() *RemoveMyFocusResourceResponseBody
}

type RemoveMyFocusResourceResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveMyFocusResourceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveMyFocusResourceResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveMyFocusResourceResponse) GoString() string {
	return s.String()
}

func (s *RemoveMyFocusResourceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveMyFocusResourceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveMyFocusResourceResponse) GetBody() *RemoveMyFocusResourceResponseBody {
	return s.Body
}

func (s *RemoveMyFocusResourceResponse) SetHeaders(v map[string]*string) *RemoveMyFocusResourceResponse {
	s.Headers = v
	return s
}

func (s *RemoveMyFocusResourceResponse) SetStatusCode(v int32) *RemoveMyFocusResourceResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveMyFocusResourceResponse) SetBody(v *RemoveMyFocusResourceResponseBody) *RemoveMyFocusResourceResponse {
	s.Body = v
	return s
}

func (s *RemoveMyFocusResourceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
