// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDisasterRecoveryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteDisasterRecoveryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteDisasterRecoveryResponse
	GetStatusCode() *int32
	SetBody(v *DeleteDisasterRecoveryResponseBody) *DeleteDisasterRecoveryResponse
	GetBody() *DeleteDisasterRecoveryResponseBody
}

type DeleteDisasterRecoveryResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteDisasterRecoveryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteDisasterRecoveryResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteDisasterRecoveryResponse) GoString() string {
	return s.String()
}

func (s *DeleteDisasterRecoveryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteDisasterRecoveryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteDisasterRecoveryResponse) GetBody() *DeleteDisasterRecoveryResponseBody {
	return s.Body
}

func (s *DeleteDisasterRecoveryResponse) SetHeaders(v map[string]*string) *DeleteDisasterRecoveryResponse {
	s.Headers = v
	return s
}

func (s *DeleteDisasterRecoveryResponse) SetStatusCode(v int32) *DeleteDisasterRecoveryResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteDisasterRecoveryResponse) SetBody(v *DeleteDisasterRecoveryResponseBody) *DeleteDisasterRecoveryResponse {
	s.Body = v
	return s
}

func (s *DeleteDisasterRecoveryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
