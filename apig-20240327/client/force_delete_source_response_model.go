// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iForceDeleteSourceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ForceDeleteSourceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ForceDeleteSourceResponse
	GetStatusCode() *int32
	SetBody(v *ForceDeleteSourceResponseBody) *ForceDeleteSourceResponse
	GetBody() *ForceDeleteSourceResponseBody
}

type ForceDeleteSourceResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ForceDeleteSourceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ForceDeleteSourceResponse) String() string {
	return dara.Prettify(s)
}

func (s ForceDeleteSourceResponse) GoString() string {
	return s.String()
}

func (s *ForceDeleteSourceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ForceDeleteSourceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ForceDeleteSourceResponse) GetBody() *ForceDeleteSourceResponseBody {
	return s.Body
}

func (s *ForceDeleteSourceResponse) SetHeaders(v map[string]*string) *ForceDeleteSourceResponse {
	s.Headers = v
	return s
}

func (s *ForceDeleteSourceResponse) SetStatusCode(v int32) *ForceDeleteSourceResponse {
	s.StatusCode = &v
	return s
}

func (s *ForceDeleteSourceResponse) SetBody(v *ForceDeleteSourceResponseBody) *ForceDeleteSourceResponse {
	s.Body = v
	return s
}

func (s *ForceDeleteSourceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
