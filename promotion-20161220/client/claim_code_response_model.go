// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iClaimCodeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ClaimCodeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ClaimCodeResponse
	GetStatusCode() *int32
	SetBody(v *ClaimCodeResponseBody) *ClaimCodeResponse
	GetBody() *ClaimCodeResponseBody
}

type ClaimCodeResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ClaimCodeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ClaimCodeResponse) String() string {
	return dara.Prettify(s)
}

func (s ClaimCodeResponse) GoString() string {
	return s.String()
}

func (s *ClaimCodeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ClaimCodeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ClaimCodeResponse) GetBody() *ClaimCodeResponseBody {
	return s.Body
}

func (s *ClaimCodeResponse) SetHeaders(v map[string]*string) *ClaimCodeResponse {
	s.Headers = v
	return s
}

func (s *ClaimCodeResponse) SetStatusCode(v int32) *ClaimCodeResponse {
	s.StatusCode = &v
	return s
}

func (s *ClaimCodeResponse) SetBody(v *ClaimCodeResponseBody) *ClaimCodeResponse {
	s.Body = v
	return s
}

func (s *ClaimCodeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
