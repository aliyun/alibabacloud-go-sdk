// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVerifyResourceOwnershipUniqueResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *VerifyResourceOwnershipUniqueResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *VerifyResourceOwnershipUniqueResponse
	GetStatusCode() *int32
	SetBody(v *VerifyResourceOwnershipUniqueResponseBody) *VerifyResourceOwnershipUniqueResponse
	GetBody() *VerifyResourceOwnershipUniqueResponseBody
}

type VerifyResourceOwnershipUniqueResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *VerifyResourceOwnershipUniqueResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s VerifyResourceOwnershipUniqueResponse) String() string {
	return dara.Prettify(s)
}

func (s VerifyResourceOwnershipUniqueResponse) GoString() string {
	return s.String()
}

func (s *VerifyResourceOwnershipUniqueResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *VerifyResourceOwnershipUniqueResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *VerifyResourceOwnershipUniqueResponse) GetBody() *VerifyResourceOwnershipUniqueResponseBody {
	return s.Body
}

func (s *VerifyResourceOwnershipUniqueResponse) SetHeaders(v map[string]*string) *VerifyResourceOwnershipUniqueResponse {
	s.Headers = v
	return s
}

func (s *VerifyResourceOwnershipUniqueResponse) SetStatusCode(v int32) *VerifyResourceOwnershipUniqueResponse {
	s.StatusCode = &v
	return s
}

func (s *VerifyResourceOwnershipUniqueResponse) SetBody(v *VerifyResourceOwnershipUniqueResponseBody) *VerifyResourceOwnershipUniqueResponse {
	s.Body = v
	return s
}

func (s *VerifyResourceOwnershipUniqueResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
