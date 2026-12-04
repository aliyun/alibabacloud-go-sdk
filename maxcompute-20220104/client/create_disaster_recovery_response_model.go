// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDisasterRecoveryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateDisasterRecoveryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateDisasterRecoveryResponse
	GetStatusCode() *int32
	SetBody(v *CreateDisasterRecoveryResponseBody) *CreateDisasterRecoveryResponse
	GetBody() *CreateDisasterRecoveryResponseBody
}

type CreateDisasterRecoveryResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateDisasterRecoveryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateDisasterRecoveryResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateDisasterRecoveryResponse) GoString() string {
	return s.String()
}

func (s *CreateDisasterRecoveryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateDisasterRecoveryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateDisasterRecoveryResponse) GetBody() *CreateDisasterRecoveryResponseBody {
	return s.Body
}

func (s *CreateDisasterRecoveryResponse) SetHeaders(v map[string]*string) *CreateDisasterRecoveryResponse {
	s.Headers = v
	return s
}

func (s *CreateDisasterRecoveryResponse) SetStatusCode(v int32) *CreateDisasterRecoveryResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateDisasterRecoveryResponse) SetBody(v *CreateDisasterRecoveryResponseBody) *CreateDisasterRecoveryResponse {
	s.Body = v
	return s
}

func (s *CreateDisasterRecoveryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
