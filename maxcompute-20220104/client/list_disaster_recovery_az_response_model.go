// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDisasterRecoveryAzResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListDisasterRecoveryAzResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListDisasterRecoveryAzResponse
	GetStatusCode() *int32
	SetBody(v *ListDisasterRecoveryAzResponseBody) *ListDisasterRecoveryAzResponse
	GetBody() *ListDisasterRecoveryAzResponseBody
}

type ListDisasterRecoveryAzResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDisasterRecoveryAzResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDisasterRecoveryAzResponse) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryAzResponse) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryAzResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListDisasterRecoveryAzResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListDisasterRecoveryAzResponse) GetBody() *ListDisasterRecoveryAzResponseBody {
	return s.Body
}

func (s *ListDisasterRecoveryAzResponse) SetHeaders(v map[string]*string) *ListDisasterRecoveryAzResponse {
	s.Headers = v
	return s
}

func (s *ListDisasterRecoveryAzResponse) SetStatusCode(v int32) *ListDisasterRecoveryAzResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDisasterRecoveryAzResponse) SetBody(v *ListDisasterRecoveryAzResponseBody) *ListDisasterRecoveryAzResponse {
	s.Body = v
	return s
}

func (s *ListDisasterRecoveryAzResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
