// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReversedDisableReplicationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ReversedDisableReplicationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ReversedDisableReplicationResponse
	GetStatusCode() *int32
	SetBody(v *ReversedDisableReplicationResponseBody) *ReversedDisableReplicationResponse
	GetBody() *ReversedDisableReplicationResponseBody
}

type ReversedDisableReplicationResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ReversedDisableReplicationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ReversedDisableReplicationResponse) String() string {
	return dara.Prettify(s)
}

func (s ReversedDisableReplicationResponse) GoString() string {
	return s.String()
}

func (s *ReversedDisableReplicationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ReversedDisableReplicationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ReversedDisableReplicationResponse) GetBody() *ReversedDisableReplicationResponseBody {
	return s.Body
}

func (s *ReversedDisableReplicationResponse) SetHeaders(v map[string]*string) *ReversedDisableReplicationResponse {
	s.Headers = v
	return s
}

func (s *ReversedDisableReplicationResponse) SetStatusCode(v int32) *ReversedDisableReplicationResponse {
	s.StatusCode = &v
	return s
}

func (s *ReversedDisableReplicationResponse) SetBody(v *ReversedDisableReplicationResponseBody) *ReversedDisableReplicationResponse {
	s.Body = v
	return s
}

func (s *ReversedDisableReplicationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
